# Third-party code in the downloadable chat helpers

Neither helper is part of the app. Personal OS downloads them when you first connect Signal or WhatsApp.

## signal-cli 0.14.11
GPL-3.0-or-later. Source: https://github.com/AsamK/signal-cli/tree/v0.14.11. Text: LICENSES/GPL-3.0.txt.
Its package also carries a Java runtime (GPL-2.0 with the Classpath Exception) and signal-cli's own libraries.

## pos-telegram (tools/telegram-bridge)
TDLib 1.8.71 (Boost Software Licence 1.0, LICENSES/BSL-1.0.txt; https://github.com/tdlib/td/tree/v1.8.71) with
OpenSSL 3.5.10 (Apache-2.0, LICENSES/Apache-2.0.txt) linked in.

## pos-whatsapp (tools/whatsapp-bridge)
GPL-3.0, because it links go.mau.fi/libsignal. Text: LICENSES/GPL-3.0.txt. Source: published beside each download.
Licences of what it links: LICENSES/whatsapp-helper-notices.txt.

- filippo.io/edwards25519 v1.2.0
- github.com/beeper/argo-go v1.1.2
- github.com/coder/websocket v1.8.15
- github.com/dustin/go-humanize v1.1.0
- github.com/elliotchance/orderedmap/v3 v3.1.0
- github.com/google/uuid v1.6.0
- github.com/mattn/go-colorable v0.1.14
- github.com/mattn/go-isatty v0.0.24
- github.com/ncruces/go-strftime v1.1.0
- github.com/petermattis/goid v0.0.0-20261109124353-7cfa343ad0ab
- github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec
- github.com/rs/zerolog v1.35.1
- github.com/vektah/gqlparser/v2 v2.5.27
- go.mau.fi/libsignal v0.2.3
- go.mau.fi/util v0.11.1
- go.mau.fi/whatsmeow v0.0.0-20261202155347-f9f3b1a41006
- golang.org/x/crypto v0.59.0
- golang.org/x/exp v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0
- golang.org/x/sync v0.25.0
- golang.org/x/sys v0.50.0
- golang.org/x/text v0.44.0
- google.golang.org/protobuf v1.36.12
- modernc.org/libc v1.80.1
- modernc.org/mathutil v1.7.1
- modernc.org/memory v1.12.1
- modernc.org/sqlite v1.64.0
