<p align="center">
  <img src="docs/icon.png" width="112" alt="Stashd icon">
</p>

<h1 align="center">Stashd</h1>

<p align="center">
  A fast, native clipboard manager for Linux, with a popup right at your cursor.<br>
  <sub>Formerly <b>clipse-gui</b>.</sub>
</p>

<p align="center">
  <a href="https://github.com/d7omdev/stashd/actions/workflows/ci.yml"><img src="https://github.com/d7omdev/stashd/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <a href="https://github.com/d7omdev/stashd/releases"><img src="https://img.shields.io/github/v/release/d7omdev/stashd?include_prereleases&label=release" alt="Latest release"></a>
  <a href="https://aur.archlinux.org/packages/stashd"><img src="https://img.shields.io/aur/version/stashd?label=AUR" alt="AUR version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/d7omdev/stashd" alt="MIT licence"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/d7omdev/stashd" alt="Go version">
  <img src="https://img.shields.io/badge/platform-Linux-informational" alt="Linux">
</p>

![Stashd in motion: the popup opening at the cursor, filtering as you type and pasting, then search, bulk delete, image preview, themes and accent colours, and the password-manager setting](docs/demo.webp)

## Features

- **Opens at the cursor in milliseconds.** Type to filter, press `1`–`9` to paste, `Esc` or a click outside to close.
- **Everything you copy.** Text, links, code, colours, paths and images, each with its own icon. Pinned clips are kept forever.
- **Private by default.** Password-manager copies are never saved, you can ignore whole apps, and one switch pauses history.
- **Made for keyboards.** Search with highlighting, a pinned-only filter, bulk select and delete, `Space` to open a copied link, file or folder, and a full preview with find, JSON formatting and image zoom.
- **Looks native.** Graphite surfaces with depth, dark, light or system theme, or your desktop's own Qt colours, a compact mode, and one accent colour you choose.
- **Right-to-left text** such as Arabic reads right-to-left in a proper font. Code and paths use a monospace font.
- **Tray icon** with your latest clips for quick paste.

Stashd is a Go background service with a Qt 6 Quick (QML) interface. It does not need the clipse CLI or Python.

## Install

**Arch Linux (AUR)**

```sh
yay -S stashd
```

It replaces `clipse-gui`, so updating swaps one for the other.

**Debian, Ubuntu and Fedora**

Download the `.deb` or `.rpm` from the [releases page](../../releases). The `.deb` is built on Debian 13 and the `.rpm` on current Fedora, so older releases with Qt before 6.5 (such as Ubuntu 24.04) are not supported. Then:

```sh
sudo apt install ./stashd_*.deb      # Debian, Ubuntu
sudo dnf install ./stashd-*.rpm      # Fedora
```

**Nix and NixOS**

Stashd ships a Nix flake with the package and a NixOS module. See [docs/nix.md](docs/nix.md) for adding the flake, available packages, and module options.

**Start it**

```sh
systemctl --user enable --now stashd
```

This runs the clipboard service and the tray icon. The window and popup start on demand.

**What it needs:** Qt 6.5 or newer, [wl-clipboard](https://github.com/bugaevc/wl-clipboard) on Wayland (or `xclip` on X11), and [layer-shell-qt](https://invent.kde.org/plasma/layer-shell-qt) for the popup on wlroots-style compositors. To paste into the app you were using, install `wtype` on Wayland or `xdotool` on X11. Packages list these for you.

## Set up your shortcut

Your desktop owns global shortcuts, so bind the popup there. The command is `stashd popup`. A second one, `stashd toggle`, shows or hides the main window.

**Hyprland**

```
bind = SUPER, V, exec, stashd popup
bind = SUPER SHIFT, V, exec, stashd toggle
```

With the newer Lua config:

```lua
hl.bind("SUPER + V", hl.dsp.exec_cmd("stashd popup"))
hl.bind("SUPER + SHIFT + V", hl.dsp.exec_cmd("stashd toggle"))
```

**Sway and i3**

```
bindsym $mod+v exec stashd popup
bindsym $mod+Shift+v exec stashd toggle
```

**Niri**

```kdl
binds {
    Mod+V { spawn "stashd" "popup"; }
    Mod+Shift+V { spawn "stashd" "toggle"; }
}
```

**GNOME and KDE Plasma**

Add a custom shortcut in the system keyboard settings and set its command to `stashd popup`.

**Where the popup opens**

| Desktop | Placement |
| --- | --- |
| Hyprland, X11 | exactly at the cursor |
| Sway, Niri | next to the focused window |
| GNOME, KDE | centred |

## Using it

| Key | Popup | Window |
| --- | :---: | :---: |
| Type to search, `Ctrl+F` to focus search | yes | yes |
| `↑` `↓` or `Ctrl+J` `Ctrl+K` to move | yes | yes |
| `Enter` paste, `Shift+Enter` paste as plain text | yes | yes |
| `1`–`9` paste that clip | yes | yes |
| `Tab` show pinned clips only | yes | yes |
| `Esc` clear the search, then close | yes | yes |
| `Ctrl+click` open a link in the browser | yes | yes |
| `Space` open a link, file or folder, `Ctrl+O` open the folder | | yes |
| `Shift+Space` preview (find, format JSON, zoom images) | | yes |
| `Ctrl+P` pin or unpin | | yes |
| `Shift+↑` `Shift+↓`, `Insert` or `Alt+Space` to select several, `Ctrl+A` for all | | yes |
| `Del` delete the clip, or the selection (asks first) | | yes |
| `Ctrl+Z` undo a delete, for 8 seconds | | yes |

Open the Settings page with `stashd settings` or the gear in the window.

## Coming from clipse-gui

```sh
stashd import-clipse
```

This copies your clipse history, pins and images, and your clipse-gui settings (theme, selection colour, paste commands and behaviour switches). It is safe to run twice and never overwrites Stashd settings you already have.

## Privacy

- Copies from password managers are skipped. Stashd honours the `x-kde-passwordManagerHint` that KeePassXC, Bitwarden, 1Password and others set.
- Add apps to the ignore list in Settings. Matching is by window class or title, ignoring case.
- Pause history with one switch, or `stashd pause` and `stashd resume`.
- If `config.json` can't be read, for example after a typo, nothing is recorded until you fix it, and a notification tells you.
- Everything stays on your machine, in a local SQLite database. Nothing is sent anywhere.

## Command line

| Command | What it does |
| --- | --- |
| `stashd daemon` | run the clipboard service (the systemd unit does this) |
| `stashd popup` | show the popup at the cursor |
| `stashd show`, `toggle`, `hide` | control the main window |
| `stashd settings` | open the window on Settings |
| `stashd list [-n N] [--json]` | print your history |
| `stashd pin ID`, `stashd delete ID` | pin or delete one clip |
| `stashd clear [all\|images\|text\|unpinned]` | clear history |
| `stashd pause`, `stashd resume` | stop or start recording |
| `stashd set KEY VALUE` | change a setting, for example `stashd set accent_color '"#4ade80"'` |
| `stashd import-clipse` | import from clipse and clipse-gui |

## Configuration

| What | Where |
| --- | --- |
| Settings | `~/.config/stashd/settings.json` |
| History limits and ignored apps | `~/.config/stashd/config.json` (`maxHistory`, `deleteAfter`, `excludedApps`, `allowDuplicates`) |
| History | `~/.local/share/stashd/stashd.db`, with images in `~/.config/stashd/tmp_files` |

### Colours

`theme` can be `system`, `dark`, `light` or `palette`. `palette` uses your desktop's Qt colours, from qt6ct or a KDE colour scheme for example, with its highlight colour as the accent.

To pick colours yourself, set any of these. They apply on top of whichever theme is on, and an empty value goes back to the theme's own colour. If you change the background to a much lighter or darker one, set `surface` and `text` to match:

```sh
stashd set theme '"palette"'
stashd set colors '{"background": "#002b36", "surface": "#073642", "text": "#eee8d5", "muted": "#93a1a1", "accent": "#268bd2"}'
```

## Build from source

You need Go 1.26, [just](https://github.com/casey/just) and the Qt 6 development files (QtQuick and QtQml). The first build compiles the Qt bindings and takes a few minutes.

```sh
just build
sudo just install            # or: just install "" ~/.local
```

For development, `just dev` watches the source, rebuilds and restarts the service and window on every change. `just test` runs the tests.

## Credits

Stashd's clipboard watching, config and history rules come from [clipse](https://github.com/savedra1/clipse) by **savedra1**, under the MIT licence. The code is vendored under `internal/clipse/`, with the upstream commit recorded in `third_party/clipse-COMMIT`. Its TUI is removed and history storage sits behind an interface so Stashd can use SQLite.

The interface is built with [miqt](https://github.com/mappu/miqt), the tray with [fyne.io/systray](https://github.com/fyne-io/systray), and the icons are from [Hugeicons](https://hugeicons.com) (free set). Their licences are in `third_party/`.

## Licence

[MIT](LICENSE)
