# Stashd tasks. Packagers: just build && just install "$pkgdir" /usr
version := `git describe --tags --always --dirty 2>/dev/null || echo 0.1.0-dev`
goflags := env("GOFLAGS", "-trimpath -buildmode=pie -mod=readonly -modcacherw")

default: build

# Build the service and the window (the UI needs Qt 6 Quick dev files; the first build compiles miqt and is slow)
build ver=version:
    mkdir -p build
    go build {{goflags}} -ldflags '-s -w -X main.version={{ver}}' -o build/stashd ./cmd/stashd
    go build {{goflags}} -ldflags '-s -w' -o build/stashd-ui ./cmd/stashd-ui

# Fast local build that reuses the cached Qt bindings
dev:
    GOFLAGS= just build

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

uninstall destdir="" prefix="/usr/local":
    rm -f {{destdir}}{{prefix}}/bin/stashd {{destdir}}{{prefix}}/bin/stashd-ui \
      {{destdir}}{{prefix}}/lib/systemd/user/stashd.service \
      {{destdir}}{{prefix}}/share/applications/dev.d7om.Stashd.desktop \
      {{destdir}}{{prefix}}/share/icons/hicolor/scalable/apps/stashd.svg \
      {{destdir}}{{prefix}}/share/metainfo/dev.d7om.Stashd.metainfo.xml
    rm -rf {{destdir}}{{prefix}}/share/licenses/stashd

# .deb and .rpm into dist/ (needs nfpm)
package ver="0.1.0":
    mkdir -p dist
    VERSION={{ver}} GOARCH=`go env GOARCH` nfpm package -p deb -f packaging/nfpm.yaml -t dist/
    VERSION={{ver}} GOARCH=`go env GOARCH` nfpm package -p rpm -f packaging/nfpm.yaml -t dist/

clean:
    rm -rf build dist
