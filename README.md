# Personal OS chat helpers: source and licences

Personal OS downloads two helpers when you connect Signal or WhatsApp. Neither is part of the app.

## pos-whatsapp
The source here. An unofficial linked device built on [whatsmeow](https://github.com/tulir/whatsmeow); not affiliated
with WhatsApp. GPL-3.0 (LICENSE), because it links go.mau.fi/libsignal. Licences of everything it links:
whatsapp-helper-notices.txt. Each published version has a release here with its exact source.

    CGO_ENABLED=0 go build -mod=readonly -trimpath -o pos-whatsapp .

## signal-cli
Unmodified [signal-cli 0.14.11](https://github.com/AsamK/signal-cli/tree/v0.14.11) (GPL-3.0-or-later); the bundled
libraries are re-signed for Apple notarization. It ships with a trimmed Eclipse Temurin 25.0.5.1+2 Java runtime
(GPL-2.0 with the Classpath Exception; source: https://github.com/adoptium/jdk25u). Not affiliated with Signal.
