# Stashd tasks. Packagers: just build && just install "$pkgdir" /usr
version := `git describe --tags --always --dirty 2>/dev/null || echo 0.1.1-dev`
goflags := env("GOFLAGS", "-trimpath -buildmode=pie -mod=readonly -modcacherw")

default: build

# Build the service and the window (the UI needs Qt 6 Quick dev files; the first build compiles miqt and is slow)
build ver=version:
    mkdir -p build
    go build {{goflags}} -ldflags '-s -w -X main.version={{ver}}' -o build/stashd ./cmd/stashd
    go build {{goflags}} -ldflags '-s -w -X main.version={{ver}}' -o build/stashd-ui ./cmd/stashd-ui

# Fast local build that reuses the cached Qt bindings
fast:
    GOFLAGS= just build

# Watch mode: rebuild on every Go/QML edit, restart the daemon (tray + history) and UI, and show the window
dev:
    #!/usr/bin/env bash
    trap 'build/stashd quit-ui 2>/dev/null; pkill -x -f "build/stashd daemon" 2>/dev/null; exit' INT TERM
    while true; do
        build/stashd quit-ui 2>/dev/null
        pkill -x stashd-ui 2>/dev/null
        pkill -x -f "build/stashd daemon" 2>/dev/null
        while pgrep -x stashd-ui >/dev/null; do sleep 0.1; done
        if GOFLAGS= just build; then
            (setsid build/stashd daemon >/dev/null 2>&1 &)
            build/stashd show
        fi
        inotifywait -qr -e modify,create,move,delete --include '\.(go|qml)$' cmd internal
        sleep 0.2
    done

test:
    go test ./...

# Install into destdir/prefix, e.g. `just install "" ~/.local`
install destdir="" prefix="/usr/local":
    install -Dm755 build/stashd               {{destdir}}{{prefix}}/bin/stashd
    install -Dm755 build/stashd-ui            {{destdir}}{{prefix}}/bin/stashd-ui
    install -Dm644 packaging/stashd.service   {{destdir}}{{prefix}}/lib/systemd/user/stashd.service
    install -Dm644 packaging/stashd.desktop   {{destdir}}{{prefix}}/share/applications/dev.d7om.Stashd.desktop
    install -Dm644 packaging/stashd.svg       {{destdir}}{{prefix}}/share/icons/hicolor/scalable/apps/stashd.svg
    install -Dm644 packaging/dev.d7om.Stashd.metainfo.xml {{destdir}}{{prefix}}/share/metainfo/dev.d7om.Stashd.metainfo.xml
    install -Dm644 LICENSE                    {{destdir}}{{prefix}}/share/licenses/stashd/LICENSE
    install -Dm644 third_party/clipse-LICENSE {{destdir}}{{prefix}}/share/licenses/stashd/clipse-LICENSE
    install -Dm644 third_party/hugeicons-LICENSE {{destdir}}{{prefix}}/share/licenses/stashd/hugeicons-LICENSE

uninstall destdir="" prefix="/usr/local":
    #!/usr/bin/env bash
    set -eu
    root="{{destdir}}{{prefix}}"
    if [ -e "$root/bin/stashd" ] && [ ! -w "$root/bin" ]; then
        echo "$root is not writable by you: run  sudo just uninstall" >&2
        exit 1
    fi
    rm -f "$root/bin/stashd" "$root/bin/stashd-ui" \
      "$root/lib/systemd/user/stashd.service" \
      "$root/share/applications/dev.d7om.Stashd.desktop" \
      "$root/share/icons/hicolor/scalable/apps/stashd.svg" \
      "$root/share/metainfo/dev.d7om.Stashd.metainfo.xml"
    rm -rf "$root/share/licenses/stashd"


# .deb and .rpm into dist/ (needs nfpm)
package ver="0.1.1":
    mkdir -p dist
    VERSION={{ver}} GOARCH=`go env GOARCH` nfpm package -p deb -f packaging/nfpm.yaml -t dist/
    VERSION={{ver}} GOARCH=`go env GOARCH` nfpm package -p rpm -f packaging/nfpm.yaml -t dist/

clean:
    rm -rf build dist
