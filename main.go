// pos-whatsapp: Personal OS's WhatsApp linked device. JSON-RPC, one object per line, on stdin and stdout: no port,
// no socket, no server of ours. It links with the contract in POSKernel's WhatsAppBridge. Nothing is logged.
// It links go.mau.fi/libsignal (GPL-3.0), so this program is GPL-3.0: ship it with this source.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

type request struct {
	ID     string          `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type params struct {
	Chat        string   `json:"chat"`
	ID          string   `json:"id"`
	Sender      string   `json:"sender"`
	Text        string   `json:"text"`
	Emoji       string   `json:"emoji"`
	Files       []string `json:"files"`
	QuoteID     string   `json:"quoteID"`
	QuoteSender string   `json:"quoteSender"`
}

var (
	out    = json.NewEncoder(os.Stdout)
	outMu  sync.Mutex
	client *whatsmeow.Client
	paired = make(chan error, 1)
)

func write(v any) {
	outMu.Lock()
	defer outMu.Unlock()
	_ = out.Encode(v)
}

// A phone number's jid where WhatsApp gives both it and a hidden id.
func number(jid, alt types.JID) string {
	if jid.Server == types.HiddenUserServer && alt.Server == types.DefaultUserServer {
		jid = alt
	}
	return jid.ToNonAD().String()
}

func emit(evt *events.Message) {
	info := evt.Info
	if info.Chat.Server == types.BroadcastServer {
		return
	}
	chatAlt := info.SenderAlt
	if info.IsFromMe {
		chatAlt = info.RecipientAlt
	}
	m := evt.Message
	p := map[string]any{
		"type": "message", "chat": number(info.Chat, chatAlt), "id": info.ID, "sender": number(info.Sender, info.SenderAlt),
		"senderName": info.PushName, "fromMe": info.IsFromMe, "group": info.IsGroup, "ts": info.Timestamp.UnixMilli(),
	}
	if control := m.GetProtocolMessage(); control != nil {
		if control.GetType() != waE2E.ProtocolMessage_REVOKE {
			return
		}
		p["type"], p["id"] = "deleted", control.GetKey().GetID()
	} else {
		text := m.GetConversation()
		if text == "" {
			text = m.GetExtendedTextMessage().GetText()
		}
		var files []map[string]any
		add := func(name, kind string, size uint64) {
			files = append(files, map[string]any{"id": info.ID, "name": name, "mime": kind, "size": size})
		}
		if i := m.GetImageMessage(); i != nil {
			text = i.GetCaption()
			add("Photo", i.GetMimetype(), i.GetFileLength())
		}
		if v := m.GetVideoMessage(); v != nil {
			text = v.GetCaption()
			add("Video", v.GetMimetype(), v.GetFileLength())
		}
		if a := m.GetAudioMessage(); a != nil {
			add("Audio", a.GetMimetype(), a.GetFileLength())
		}
		if d := m.GetDocumentMessage(); d != nil {
			text = d.GetCaption()
			add(d.GetFileName(), d.GetMimetype(), d.GetFileLength())
		}
		if text == "" && files == nil {
			return
		}
		p["text"], p["attachments"] = text, files
	}
	if client.Store.ID != nil {
		p["account"] = "+" + client.Store.ID.User
	}
	write(map[string]any{"jsonrpc": "2.0", "method": "receive", "params": p})
}

func handle(raw any) {
	switch evt := raw.(type) {
	case *events.Message:
		emit(evt)
	case *events.HistorySync:
		// The history the phone hands a new device.
		for _, conversation := range evt.Data.GetConversations() {
			chat, err := types.ParseJID(conversation.GetID())
			if err != nil {
				continue
			}
			for _, item := range conversation.GetMessages() {
				if parsed, err := client.ParseWebMessage(chat, item.GetMessage()); err == nil {
					emit(parsed)
				}
			}
		}
	case *events.PairSuccess:
		select {
		case paired <- nil:
		default:
		}
	}
}

func media(ctx context.Context, path, caption string, quote *waE2E.ContextInfo) (*waE2E.Message, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	kind := mime.TypeByExtension(filepath.Ext(path))
	if kind == "" {
		kind = http.DetectContentType(data)
	}
	image := kind == "image/jpeg" || kind == "image/png"
	class := whatsmeow.MediaDocument
	if image {
		class = whatsmeow.MediaImage
	}
	up, err := client.Upload(ctx, data, class)
	if err != nil {
		return nil, err
	}
	if image {
		return &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			Caption: proto.String(caption), Mimetype: proto.String(kind), URL: &up.URL, DirectPath: &up.DirectPath, MediaKey: up.MediaKey,
			FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256, FileLength: &up.FileLength, ContextInfo: quote}}, nil
	}
	return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
		Caption: proto.String(caption), Mimetype: proto.String(kind), FileName: proto.String(filepath.Base(path)), URL: &up.URL,
		DirectPath: &up.DirectPath, MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256,
		FileLength: &up.FileLength, ContextInfo: quote}}, nil
}

func send(ctx context.Context, p params) (string, error) {
	chat, err := types.ParseJID(p.Chat)
	if err != nil {
		return "", err
	}
	var quote *waE2E.ContextInfo
	if p.QuoteID != "" {
		quote = &waE2E.ContextInfo{StanzaID: proto.String(p.QuoteID), Participant: proto.String(p.QuoteSender),
			QuotedMessage: &waE2E.Message{Conversation: proto.String("")}}
	}
	var messages []*waE2E.Message
	for i, file := range p.Files {
		caption := ""
		if i == 0 {
			caption = p.Text
		}
		m, err := media(ctx, file, caption, quote)
		if err != nil {
			return "", err
		}
		messages = append(messages, m)
	}
	if len(messages) == 0 {
		if quote == nil {
			messages = []*waE2E.Message{{Conversation: proto.String(p.Text)}}
		} else {
			messages = []*waE2E.Message{{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String(p.Text), ContextInfo: quote}}}
		}
	}
	first := ""
	for _, m := range messages {
		response, err := client.SendMessage(ctx, chat, m)
		if err != nil {
			return "", err
		}
		if first == "" {
			first = response.ID
		}
	}
	return first, nil
}

func call(method string, p params) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	switch method {
	case "listAccounts":
		if client.Store.ID == nil {
			return []any{}, nil
		}
		return []any{map[string]string{"number": "+" + client.Store.ID.User}}, nil
	case "startLink":
		if client.Store.ID != nil {
			return nil, errors.New("already linked")
		}
		client.Disconnect()
		// The channel outlives this call: the phone has a few minutes to scan.
		codes, err := client.GetQRChannel(context.Background())
		if err != nil {
			return nil, err
		}
		if err := client.Connect(); err != nil {
			return nil, err
		}
		select {
		case item := <-codes:
			if item.Event != "code" {
				return nil, errors.New("no code")
			}
			go func() {
				for range codes {
				}
			}()
			return map[string]string{"deviceLinkUri": item.Code}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	case "finishLink":
		select {
		case err := <-paired:
			return map[string]bool{"linked": true}, err
		case <-ctx.Done():
			return nil, errors.New("not scanned in time")
		}
	}
	chat, err := types.ParseJID(p.Chat)
	if err != nil {
		return nil, err
	}
	sender, _ := types.ParseJID(p.Sender)
	var message *waE2E.Message
	switch method {
	case "send":
		id, err := send(ctx, p)
		return map[string]string{"id": id}, err
	case "react":
		message = client.BuildReaction(chat, sender, p.ID, p.Emoji)
	case "edit":
		message = client.BuildEdit(chat, p.ID, &waE2E.Message{Conversation: proto.String(p.Text)})
	case "revoke":
		message = client.BuildRevoke(chat, types.EmptyJID, p.ID)
	default:
		return nil, errors.New("unknown method")
	}
	_, err = client.SendMessage(ctx, chat, message)
	return map[string]bool{"done": true}, err
}

func run(directory string) error {
	syscall.Umask(0o077)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	ctx := context.Background()
	address := "file:" + filepath.ToSlash(filepath.Join(directory, "session.db")) + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	store, err := sqlstore.New(ctx, "sqlite", strings.ReplaceAll(address, " ", "%20"), waLog.Noop)
	if err != nil {
		return err
	}
	device, err := store.GetFirstDevice(ctx)
	if err != nil {
		return err
	}
	client = whatsmeow.NewClient(device, waLog.Noop)
	client.AddEventHandler(handle)
	if client.Store.ID != nil {
		go func() { _ = client.Connect() }()
	}
	defer client.Disconnect()

	lines := bufio.NewScanner(os.Stdin)
	lines.Buffer(make([]byte, 1<<20), 1<<20)
	for lines.Scan() {
		var r request
		if json.Unmarshal(lines.Bytes(), &r) != nil {
			continue
		}
		var p params
		_ = json.Unmarshal(r.Params, &p)
		answer := func() {
			result, err := call(r.Method, p)
			if err != nil {
				write(map[string]any{"jsonrpc": "2.0", "id": r.ID, "error": map[string]any{"code": -1, "message": err.Error()}})
				return
			}
			write(map[string]any{"jsonrpc": "2.0", "id": r.ID, "result": result})
		}
		if r.Method == "listAccounts" {
			answer()
		} else {
			go answer()
		}
	}
	return lines.Err()
}

func main() {
	directory := flag.String("d", "", "folder for the linked device's keys")
	flag.Parse()
	if *directory == "" {
		os.Exit(2)
	}
	if err := run(*directory); err != nil {
		os.Stderr.WriteString("pos-whatsapp: " + err.Error() + "\n")
		os.Exit(1)
	}
}
