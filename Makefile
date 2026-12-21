# Stashd build and install. Packagers: make && make install DESTDIR=$pkgdir PREFIX=/usr
PREFIX  ?= /usr/local
DESTDIR ?=
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 0.1.0-dev)
GOFLAGS ?= -trimpath -buildmode=pie -mod=readonly -modcacherw
LDFLAGS := -s -w -X main.version=$(VERSION)

BIN := build/stashd build/stashd-ui

.PHONY: all test install uninstall clean

all: $(BIN)

build/stashd: $(shell find cmd/stashd internal -name '*.go')
	go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $@ ./cmd/stashd

# The UI needs Qt 6 (Quick, QML) development files; the first build compiles miqt and is slow.
build/stashd-ui: $(shell find cmd/stashd-ui internal -name '*.go' -o -name '*.qml')
	go build $(GOFLAGS) -ldflags '-s -w' -o $@ ./cmd/stashd-ui

test:
	go test ./...

install: all
	install -Dm755 build/stashd            $(DESTDIR)$(PREFIX)/bin/stashd
	install -Dm755 build/stashd-ui         $(DESTDIR)$(PREFIX)/bin/stashd-ui
	install -Dm644 packaging/stashd.service $(DESTDIR)$(PREFIX)/lib/systemd/user/stashd.service
	install -Dm644 packaging/stashd.desktop $(DESTDIR)$(PREFIX)/share/applications/dev.d7om.Stashd.desktop
	install -Dm644 packaging/stashd.svg     $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/stashd.svg
	install -Dm644 packaging/dev.d7om.Stashd.metainfo.xml $(DESTDIR)$(PREFIX)/share/metainfo/dev.d7om.Stashd.metainfo.xml
	install -Dm644 LICENSE                  $(DESTDIR)$(PREFIX)/share/licenses/stashd/LICENSE
	install -Dm644 third_party/clipse-LICENSE $(DESTDIR)$(PREFIX)/share/licenses/stashd/clipse-LICENSE

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/stashd $(DESTDIR)$(PREFIX)/bin/stashd-ui \
	  $(DESTDIR)$(PREFIX)/lib/systemd/user/stashd.service \
	  $(DESTDIR)$(PREFIX)/share/applications/dev.d7om.Stashd.desktop \
	  $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/stashd.svg \
	  $(DESTDIR)$(PREFIX)/share/metainfo/dev.d7om.Stashd.metainfo.xml
	rm -rf $(DESTDIR)$(PREFIX)/share/licenses/stashd

clean:
	rm -rf build dist
