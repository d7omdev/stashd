# Stashd

A fast, native clipboard manager for Linux. Formerly **clipse-gui**.

> Status: early development. Milestone 1 (the background service) is done; the Qt Quick window and the at-cursor popup come next.

## What works now

- `stashd daemon`: a systemd user service that records your clipboard history (text and images) on Wayland and X11.
- SQLite storage with images kept as files. Duplicates move to the top, pins are kept forever, and history limits (count or age) only drop unpinned clips.
- Privacy filter: password-manager copies (`x-kde-passwordManagerHint`, or wl-clipboard's `sensitive` state) are never stored. Apps on the ignore list are skipped, and `stashd pause` stops recording.
- Each clip records its type (text, link, code, image, path, colour) and the app it came from.
- `stashd import-clipse` copies your clipse history, pins and images in one go. Safe to run twice.
- A local socket (`$XDG_RUNTIME_DIR/stashd.sock`) pushes a change event to the UI the moment something is copied. No file polling.

## Usage

```sh
go build -tags wayland -o stashd ./cmd/stashd   # Wayland (drop the tag for X11)
install -Dm755 stashd ~/.local/bin/stashd
install -Dm644 packaging/stashd.service ~/.config/systemd/user/stashd.service
systemctl --user enable --now stashd
stashd import-clipse   # optional, once
stashd list
```

Settings live in `~/.config/stashd/config.json` (same keys as clipse: `maxHistory`, `deleteAfter`, `allowDuplicates`, `excludedApps`, ...). History is in `~/.local/share/stashd/stashd.db`.

## Credits

Stashd's clipboard capture, config and history rules come from [clipse](https://github.com/savedra1/clipse) by savedra1 (MIT). The code is vendored under `internal/clipse/` (upstream commit `284d50f47ce7`), with its TUI removed and history storage moved behind an interface so Stashd can use SQLite. See `third_party/clipse-LICENSE`.

## License

MIT
