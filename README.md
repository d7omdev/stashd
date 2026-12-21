# Stashd

A fast, native clipboard manager for Linux, with a popup right at your cursor. **Formerly clipse-gui.**

![Stashd: popup at the cursor with search highlighting, then the window: bulk select, pinned filter, image preview, theme and accent, settings](design/demo.gif)

- **Opens at the cursor in milliseconds.** Press a number key to paste, type to filter, Esc or click outside to close.
- **Private by default.** Password-manager copies are never saved, you can ignore whole apps, and one switch pauses history.
- **Bulk delete.** Mark clips with Shift+↑/↓, Insert or Alt+Space, then Delete once. Space opens a copied link, file or folder, and Shift+Space previews it.
- **Everything you copy**: text, links, code, colours, paths and images, with pins that are kept forever.
- **Looks native**: graphite surfaces with depth, dark, light or system theme, and one accent colour you choose.
- **Arabic and other right-to-left text** reads right-to-left in a proper font. Code and paths use a monospace font.
- **Tray icon** with your latest clips for quick paste.

Stashd is a Go background service with a Qt 6 Quick (QML) interface. It no longer needs the clipse CLI or Python.

## Coming from clipse-gui

```sh
stashd import-clipse
```

This copies your clipse history, pins and images, and your clipse-gui settings (theme, selection colour, paste commands and behaviour switches). It's safe to run twice and never overwrites Stashd settings you already have.

## Install

- **Arch (AUR):** `stashd`. The `clipse-gui` package now installs Stashd.
- **Debian/Ubuntu and Fedora:** `.deb` and `.rpm` from the releases page.
- **Flatpak:** `dev.d7om.Stashd`.

From source (needs Go 1.26, [just](https://github.com/casey/just) and Qt 6 with QtQuick and layer-shell-qt; the first build compiles the Qt bindings and takes a while):

```sh
just build
sudo just install            # or: just install "" ~/.local
systemctl --user enable --now stashd
```

## Use it

Bind the popup in your compositor. On Hyprland:

```
bind = SUPER, V, exec, stashd popup
bind = SUPER SHIFT, V, exec, stashd toggle
```

Where the popup opens:

- **Hyprland, X11:** exactly at the cursor.
- **Sway, Niri:** next to the focused window.
- **GNOME:** centred.

KDE currently falls back to centring; exact cursor placement there is planned.

Keys in the window and popup: `1`–`9` paste, `Enter` pastes the selection, `Shift+Enter` pastes as plain text, `Ctrl+P` pins, `Del` deletes.

Other commands: `stashd list`, `stashd pause`, `stashd resume`, `stashd settings`, `stashd set KEY VALUE`.

Settings live in `~/.config/stashd/settings.json`. History limits and ignored apps use clipse's own `~/.config/stashd/config.json` keys (`maxHistory`, `deleteAfter`, `excludedApps`, `allowDuplicates`). History is in `~/.local/share/stashd/stashd.db`, with images stored as files beside it.

## Credits

Stashd's clipboard watching, config and history rules come from [clipse](https://github.com/savedra1/clipse) by **savedra1**, under the MIT licence. The code is vendored under `internal/clipse/` (upstream commit recorded in `third_party/clipse-COMMIT`). Its TUI is removed and history storage sits behind an interface so Stashd can use SQLite. clipse's licence is kept in `third_party/clipse-LICENSE`.

The interface is built with [miqt](https://github.com/mappu/miqt) and the tray with [fyne.io/systray](https://github.com/fyne-io/systray).

## Licence

MIT
