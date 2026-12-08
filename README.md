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

## pos-telegram (telegram/)
A pipe between Personal OS and [TDLib](https://github.com/tdlib/td/tree/v1.8.71) (commit b04fce43, Boost Software
Licence 1.0), with [OpenSSL 3.5.10](https://github.com/openssl/openssl/releases/tag/openssl-3.5.10) (Apache-2.0) linked
in. Both unmodified; licence texts in telegram/. Not affiliated with Telegram.

For each processor (arm64, x86_64), in folders of your choosing:

    ./Configure darwin64-<arch>-cc no-shared no-tests no-docs no-module -mmacosx-version-min=15.0 --prefix=<openssl>
    make build_libs && make install_dev
    cmake -S td -B build-td -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX=<tdlib> -DCMAKE_OSX_ARCHITECTURES=<arch> \
      -DCMAKE_OSX_DEPLOYMENT_TARGET=15.0 -DOPENSSL_ROOT_DIR=<openssl> -DOPENSSL_USE_STATIC_LIBS=ON
    cmake --build build-td --target install
    cmake -S telegram -B build -DCMAKE_BUILD_TYPE=Release -DCMAKE_OSX_ARCHITECTURES=<arch> -DCMAKE_OSX_DEPLOYMENT_TARGET=15.0 \
      -DCMAKE_PREFIX_PATH=<tdlib> -DOPENSSL_ROOT_DIR=<openssl> -DOPENSSL_USE_STATIC_LIBS=ON
    cmake --build build
