Vendored from https://github.com/savedra1/clipse at 284d50f47ce708a0eb80247de9d84ec88d4c7a61 (MIT, see ../../third_party/clipse-LICENSE).

Kept: config/, handlers/ (wayland, x11, uinput), shell/, utils/. Dropped: app/, display/ (TUI), darwin/robotgo.

Stashd changes, kept minimal so upstream fixes can be merged:
- import paths rewritten to github.com/d7omdev/stashd/internal/clipse/...
- config/backend.go (new): HistoryBackend interface, ReadJSONHistory, IsDuplicate, SetAppDir.
- config/history.go: each history function first delegates to config.Backend when set.
- config/constants.go: defaultClipseDir and defaultLogFile moved to variables in backend.go.
