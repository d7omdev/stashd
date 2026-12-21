// Command stashd-ui is the Stashd window and cursor popup (Qt Quick via miqt).
//
// Normally it runs resident and hidden (`stashd-ui --resident`, started by
// `stashd popup` / `stashd show` or a systemd unit), so showing it only maps an
// already-loaded window. Run without --resident it opens the main window once.
package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/mappu/miqt/qt6/qml"

	"github.com/d7omdev/stashd/internal/cursor"
	"github.com/d7omdev/stashd/internal/ipc"
	"github.com/d7omdev/stashd/internal/paste"
	"github.com/d7omdev/stashd/internal/preview"
	"github.com/d7omdev/stashd/internal/settings"
	"github.com/d7omdev/stashd/internal/state"
	"github.com/d7omdev/stashd/internal/store"
	"github.com/d7omdev/stashd/internal/view"
)

//go:embed qml
var qmlFS embed.FS

const commandRole = 0x0100

// Roles exposed to QML (Qt.UserRole = 0x0100; start above it).
const (
	roleValue = 0x0101 + iota
	roleTitle
	roleMeta
	roleKind
	roleGroup
	rolePinned
	roleRTL
	roleNumber
	roleImageURL
	roleRecorded
)

var roleNames = map[int][]byte{
	roleValue: []byte("value"), roleTitle: []byte("title"), roleMeta: []byte("meta"), roleKind: []byte("kind"),
	roleGroup: []byte("group"), rolePinned: []byte("pinned"), roleRTL: []byte("rtl"), roleNumber: []byte("number"),
	roleImageURL: []byte("imageUrl"), roleRecorded: []byte("recorded"),
}

type app struct {
	st         *store.Store
	model      *qt.QAbstractListModel
	ctx        *qml.QQmlContext
	rows       []view.Row
	filter     view.Filter
	cmds       paste.Commands
	resident   bool
	window     *qt.QWindow
	popup      *qt.QWindow
	popupFull  bool
	prefs      settings.Settings
	preview    view.Row // clip shown in the preview page
	previewRow int
	openSerial int

	mu      sync.Mutex
	waiters []chan string // UI-socket clients waiting for the first frame
}

func main() {
	prefs, err := settings.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: settings:", err, "(using defaults)")
	}
	theme := flag.String("theme", envOr("STASHD_THEME", prefs.Theme), "system | dark | light")
	accent := flag.String("accent", envOr("STASHD_ACCENT", prefs.AccentColor), "accent colour")
	demo := flag.Bool("demo-backdrop", os.Getenv("STASHD_DEMO_BACKDROP") != "", "paint a backdrop (for screenshots without a compositor)")
	shot := flag.String("screenshot", "", "save a PNG after it renders, then exit")
	openSettings := flag.Bool("settings", false, "open on the Settings page")
	resident := flag.Bool("resident", false, "stay running hidden; show on requests over the UI socket")
	popupAt := flag.String("popup-at", "", "show the popup at X,Y (global) on start, for testing")
	flag.Parse()

	qt.QGuiApplication_SetDesktopFileName("stashd")
	preferWayland()
	qt.NewQGuiApplication(os.Args)
	qt.QGuiApplication_SetQuitOnLastWindowClosed(!*resident)

	st, err := store.Open(dbPath())
	if err != nil {
		fatal(err)
	}
	a := &app{st: st, cmds: commandsFrom(prefs), resident: *resident}

	a.model = qt.NewQAbstractListModel()
	a.model.OnRowCount(func(parent *qt.QModelIndex) int { return len(a.rows) })
	a.model.OnRoleNames(func(super func() map[int][]byte) map[int][]byte { return roleNames })
	a.model.OnData(a.data)

	control := qt.NewQAbstractListModel()
	control.OnRowCount(func(parent *qt.QModelIndex) int { return 1 })
	control.OnData(func(idx *qt.QModelIndex, role int) *qt.QVariant { return qt.NewQVariant() })
	control.OnSetData(func(super func(*qt.QModelIndex, *qt.QVariant, int) bool, idx *qt.QModelIndex, v *qt.QVariant, role int) bool {
		if role == commandRole {
			a.command(v.ToString())
		}
		return true
	})

	engine := qml.NewQQmlApplicationEngine()
	a.ctx = engine.RootContext()
	a.ctx.SetContextProperty("clips", a.model.QObject)
	a.ctx.SetContextProperty("control", control.QObject)
	a.setProp("appTheme", *theme)
	a.setProp("appAccent", *accent)
	a.setProp("appDemoBackdrop", *demo)
	a.setProp("appHoverSelect", prefs.HoverToSelect)
	a.setProp("appOpenSettings", *openSettings)
	a.setProp("appKind", "")
	a.setProp("appPreviewJson", "")
	a.setProp("appSettingsScroll", os.Getenv("STASHD_SETTINGS_SCROLL") != "")
	a.prefs = prefs
	a.publishSettings()
	a.setProp("appScreenshot", *shot)
	a.setProp("appShowWindow", !*resident && *popupAt == "")
	a.setPlacement(cursor.Placement{NotchX: -1, Below: true})
	a.reload()

	dir, err := qmlDir()
	if err != nil {
		fatal(err)
	}
	engine.Load(qt.QUrl_FromLocalFile(filepath.Join(dir, "Main.qml")))
	popupFile := "PopupPlain.qml"
	if layerShellAvailable() {
		popupFile = "PopupLayer.qml"
		a.popupFull = true
	}
	engine.Load(qt.QUrl_FromLocalFile(filepath.Join(dir, popupFile)))
	roots := engine.RootObjects()
	if len(roots) < 2 {
		fatal(fmt.Errorf("QML failed to load"))
	}
	a.window = qt.UnsafeNewQWindow(roots[0].UnsafePointer())
	a.popup = qt.UnsafeNewQWindow(roots[1].UnsafePointer())

	go a.watch()
	if *resident {
		if err := a.serveUI(); err != nil {
			fatal(err)
		}
	}
	if *popupAt != "" {
		var x, y int
		fmt.Sscanf(*popupAt, "%d,%d", &x, &y)
		a.showPopup(cursor.Point{X: x, Y: y, Source: cursor.Exact})
	}
	qt.QGuiApplication_Exec()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "stashd-ui:", err)
	os.Exit(1)
}

func (a *app) setProp(name string, v any) {
	switch t := v.(type) {
	case string:
		a.ctx.SetContextProperty2(name, qt.NewQVariant14(t))
	case bool:
		a.ctx.SetContextProperty2(name, qt.NewQVariant8(t))
	case int:
		a.ctx.SetContextProperty2(name, qt.NewQVariant4(t))
	}
}

func (a *app) setPlacement(p cursor.Placement) {
	a.setProp("popX", p.X)
	a.setProp("popY", p.Y)
	a.setProp("popNotchX", p.NotchX)
	a.setProp("popBelow", p.Below)
}

// layerShellAvailable: Wayland, not GNOME (no layer-shell), and the QML module is installed.
func layerShellAvailable() bool {
	if os.Getenv("STASHD_NO_LAYER_SHELL") != "" || os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	// Layer-shell only exists on Qt's wayland platform. Under XWayland (xcb) the
	// full-output popup host turns into a screen-sized ordinary window.
	if qt.QGuiApplication_PlatformName() != "wayland" {
		return false
	}
	if strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), "gnome") {
		return false
	}
	dirs := []string{"/usr/lib/qt6/qml", "/usr/lib64/qt6/qml", "/usr/lib/x86_64-linux-gnu/qt6/qml", "/usr/lib/aarch64-linux-gnu/qt6/qml"}
	if extra := os.Getenv("QML_IMPORT_PATH"); extra != "" {
		dirs = append(strings.Split(extra, ":"), dirs...)
	}
	for _, d := range dirs {
		if _, err := os.Stat(filepath.Join(d, "org", "kde", "layershell", "qmldir")); err == nil {
			return true
		}
	}
	return false
}

// screenFor picks the QScreen for a point: by monitor name, then by geometry, then primary.
func screenFor(p cursor.Point) (*qt.QScreen, cursor.Rect) {
	screens := qt.QGuiApplication_Screens()
	rect := func(s *qt.QScreen) cursor.Rect {
		g := s.Geometry()
		return cursor.Rect{X: g.X(), Y: g.Y(), W: g.Width(), H: g.Height()}
	}
	if p.Monitor != "" {
		for _, s := range screens {
			if s.Name() == p.Monitor {
				return s, rect(s)
			}
		}
	}
	if p.Source != cursor.Center {
		for _, s := range screens {
			r := rect(s)
			if p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H {
				return s, r
			}
		}
	}
	s := qt.QGuiApplication_PrimaryScreen()
	return s, rect(s)
}

func (a *app) popupHeight() int {
	n := len(a.rows)
	if n < 1 {
		n = 1
	}
	if n > 7 {
		n = 7
	}
	return 6 + 34 + 5 + n*38 + 6
}

// showPopup places and maps the popup. Must run on the Qt thread.
func (a *app) showPopup(p cursor.Point) {
	if a.window.IsVisible() {
		a.window.Hide()
	}
	a.filter = view.Filter{}
	a.reload()
	scr, r := screenFor(p)
	pl := cursor.Place(p, r, 316, a.popupHeight())
	a.setPlacement(pl)
	a.popup.SetScreen(scr)
	if !a.popupFull {
		// Plain window: it is the card plus shadow padding; move it so the card lands on pl.
		const pad = 26
		gx, gy := r.X+pl.X-pad, r.Y+pl.Y-pad
		if pl.Below {
			gy -= 8
		}
		a.popup.SetPosition(qt.NewQPoint2(gx, gy))
		defer hyprMove(gx, gy)
	}
	if a.popupFull {
		a.popup.QObject.SetProperty("wantKeyboard", qt.NewQVariant8(true))
	}
	if a.popup.IsVisible() { // pressed the shortcut again: reset filter and selection
		a.openSerial++
		a.popup.QObject.SetProperty("openSerial", qt.NewQVariant4(a.openSerial))
	}
	a.popup.QObject.SetProperty("reportFrame", qt.NewQVariant8(true))
	a.popup.Show()
	a.popup.RequestActivate()
}

func (a *app) showWindow() {
	a.hidePopup(nil)
	a.filter = view.Filter{}
	a.reload()
	a.window.QObject.SetProperty("reportFrame", qt.NewQVariant8(true))
	a.window.Show()
	a.window.RequestActivate()
}

// hyprMove places the plain popup on Hyprland, where clients can't position themselves.
func hyprMove(x, y int) {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return
	}
	go func() {
		time.Sleep(30 * time.Millisecond)
		sel := fmt.Sprintf("pid:%d", os.Getpid())
		_ = exec.Command("hyprctl", "--batch",
			fmt.Sprintf("dispatch setfloating %s ; dispatch pin %s ; dispatch movewindowpixel exact %d %d,%s", sel, sel, x, y, sel)).Run()
	}()
}

// dismiss hides everything (resident) or quits.
func (a *app) dismiss() {
	if !a.resident {
		qt.QCoreApplication_Exit()
		return
	}
	a.hidePopup(nil)
	a.window.Hide()
}

// hidePopup releases the keyboard, waits until the compositor has that commit,
// then unmaps and calls done (on the Qt thread). Unmapping a layer surface that
// still asks for exclusive keyboard leaves focus stuck on it (seen on sway), so the
// app underneath never gets keys back and the paste is lost.
func (a *app) hidePopup(done func()) {
	if !a.popup.IsVisible() {
		if done != nil {
			done()
		}
		return
	}
	if !a.popupFull {
		a.popup.Hide()
		if done != nil {
			done()
		}
		return
	}
	a.popup.QObject.SetProperty("wantKeyboard", qt.NewQVariant8(false))
	a.popup.RequestUpdate() // the interactivity change rides on the next surface commit
	go func() {
		time.Sleep(50 * time.Millisecond)
		mainthread.Wait(func() {
			a.popup.Hide()
			if done != nil {
				done()
			}
		})
	}()
}

func (a *app) data(idx *qt.QModelIndex, role int) *qt.QVariant {
	r := idx.Row()
	if !idx.IsValid() || r < 0 || r >= len(a.rows) {
		return qt.NewQVariant()
	}
	row := a.rows[r]
	switch role {
	case roleValue:
		return qt.NewQVariant14(row.Clip.Value)
	case roleTitle:
		return qt.NewQVariant14(row.Title)
	case roleMeta:
		return qt.NewQVariant14(row.Meta)
	case roleKind:
		return qt.NewQVariant14(string(row.Clip.Kind))
	case roleGroup:
		return qt.NewQVariant14(row.Group)
	case rolePinned:
		return qt.NewQVariant8(row.Clip.Pinned)
	case roleRTL:
		return qt.NewQVariant8(row.RTL)
	case roleNumber:
		return qt.NewQVariant4(row.Number)
	case roleImageURL:
		return qt.NewQVariant14(row.ImageURL)
	case roleRecorded:
		return qt.NewQVariant14(row.Clip.Recorded)
	}
	return qt.NewQVariant()
}

// reload re-reads clips and resets the model. Must run on the Qt thread.
func (a *app) reload() {
	clips, err := a.st.List(0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: list:", err)
		return
	}
	a.model.BeginResetModel()
	a.rows = view.Build(clips, a.filter, time.Now())
	a.setProp("appKind", a.filter.Kind)
	a.model.EndResetModel()
	counts := map[string]qt.QVariant{}
	n := map[string]int{}
	for _, r := range a.rows {
		n[r.Group]++
	}
	for g, c := range n {
		counts[g] = *qt.NewQVariant4(c)
	}
	a.ctx.SetContextProperty2("groupCounts", qt.NewQVariant20(counts))
	a.ctx.SetContextProperty2("clipCount", qt.NewQVariant4(len(clips)))
}

type command struct {
	Op    string `json:"op"`
	Row   int    `json:"row"`
	Query string `json:"query"`
	Kind  string `json:"kind"`
	Key   string `json:"key"`
	Value string `json:"value"` // JSON text
}

func (a *app) command(raw string) {
	var c command
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return
	}
	row := func() (view.Row, bool) {
		if c.Row < 0 || c.Row >= len(a.rows) {
			return view.Row{}, false
		}
		return a.rows[c.Row], true
	}
	switch c.Op {
	case "filter":
		a.filter.Query = c.Query
		a.reload()
	case "kind":
		a.filter.Kind = c.Kind
		a.reload()
	case "preview":
		if r, ok := row(); ok {
			a.preview = r
			a.publishPreview(c.Row, "")
		}
	case "previewFormat":
		if out, changed := preview.Format(a.preview.Clip.Value); changed {
			a.preview.Clip.Value = out
			a.publishPreview(-1, "Text formatted")
		} else {
			a.publishPreview(-1, "No formatting applied")
		}
	case "copyText":
		if err := a.cmds.Copy(c.Query, ""); err != nil {
			fmt.Fprintln(os.Stderr, "stashd-ui: copy:", err)
		}
	case "pin":
		if r, ok := row(); ok {
			a.st.TogglePin(r.Clip.Recorded)
			ipc.Notify(ipc.SocketPath())
			a.reload()
		}
	case "delete":
		if r, ok := row(); ok {
			a.st.Delete([]string{r.Clip.Recorded})
			ipc.Notify(ipc.SocketPath())
			a.reload()
		}
	case "paste", "pastePlain":
		r, ok := row()
		if !ok {
			return
		}
		img := ""
		if r.Clip.FilePath != "null" && c.Op == "paste" {
			img = r.Clip.FilePath
		}
		text := r.Clip.Value
		if c.Op == "pastePlain" {
			text = paste.Transform("trim", text)
		}
		if err := a.cmds.Copy(text, img); err != nil {
			fmt.Fprintln(os.Stderr, "stashd-ui: copy:", err)
			return
		}
		// Unmap first so focus returns to the previous app, then type Ctrl+V off
		// the Qt thread. Non-resident runs quit once it has been delivered.
		a.window.Hide()
		a.hidePopup(func() {
			go func() {
				if err := a.cmds.SimulatePaste(); err != nil {
					fmt.Fprintln(os.Stderr, "stashd-ui: paste:", err)
				}
				if !a.resident {
					time.Sleep(100 * time.Millisecond)
					mainthread.Wait(func() { qt.QCoreApplication_Exit() })
				}
			}()
		})
	case "shown":
		a.mu.Lock()
		for _, w := range a.waiters {
			w <- "shown"
		}
		a.waiters = nil
		a.mu.Unlock()
	case "set":
		_ = a.setSetting(c.Key, c.Value)
	case "setService":
		a.setService(c.Value)
	case "pause":
		var v bool
		if json.Unmarshal([]byte(c.Value), &v) == nil {
			if err := state.SetPaused(v); err != nil {
				fmt.Fprintln(os.Stderr, "stashd-ui: pause:", err)
			}
			a.publishSettings()
		}
	case "close":
		a.dismiss()
	case "shotDone":
		qt.QCoreApplication_Exit()
	}
}

// UISocketPath is where `stashd popup` / `stashd show` reach the resident UI.
func UISocketPath() string {
	return strings.TrimSuffix(ipc.SocketPath(), ".sock") + "-ui.sock"
}

// serveUI answers one-line requests: popup | show | toggle | hide | quit.
// The reply ("shown") is sent after the first frame is on screen.
func (a *app) serveUI() error {
	path := UISocketPath()
	if c, err := net.DialTimeout("unix", path, 200*time.Millisecond); err == nil {
		c.Close()
		return fmt.Errorf("stashd-ui is already running (%s)", path)
	}
	os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	os.Chmod(path, 0o600)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go a.handleUI(c)
		}
	}()
	return nil
}

func (a *app) handleUI(c net.Conn) {
	defer c.Close()
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil && line == "" {
		return
	}
	req := strings.TrimSpace(line)
	if strings.HasPrefix(req, "set ") { // set <key> <json value>
		parts := strings.SplitN(req, " ", 3)
		if len(parts) != 3 {
			fmt.Fprintln(c, "error: usage: set KEY JSON")
			return
		}
		var serr error
		mainthread.Wait(func() { serr = a.setSetting(parts[1], parts[2]) })
		if serr != nil {
			fmt.Fprintln(c, "error:", serr)
			return
		}
		got := mainthread.Wait2(func() settings.Settings { return a.prefs })
		m := map[string]json.RawMessage{}
		b, _ := json.Marshal(got)
		_ = json.Unmarshal(b, &m)
		fmt.Fprintln(c, string(m[parts[1]]))
		return
	}
	wait := make(chan string, 1)
	needFrame := false
	switch req {
	case "popup":
		p := cursor.Locate() // off the Qt thread: may run hyprctl
		needFrame = true
		a.mu.Lock()
		a.waiters = append(a.waiters, wait)
		a.mu.Unlock()
		mainthread.Wait(func() { a.showPopup(p) })
	case "settings":
		needFrame = true
		a.mu.Lock()
		a.waiters = append(a.waiters, wait)
		a.mu.Unlock()
		mainthread.Wait(func() {
			a.showWindow()
			a.window.QObject.SetProperty("settingsOpen", qt.NewQVariant8(true))
		})
	case "show", "toggle":
		visible := mainthread.Wait2(func() bool { return a.window.IsVisible() })
		if req == "toggle" && visible {
			mainthread.Wait(a.dismiss)
			break
		}
		needFrame = true
		a.mu.Lock()
		a.waiters = append(a.waiters, wait)
		a.mu.Unlock()
		mainthread.Wait(a.showWindow)
	case "hide":
		mainthread.Wait(a.dismiss)
	case "get":
		b, _ := json.Marshal(mainthread.Wait2(func() settings.Settings { return a.prefs }))
		fmt.Fprintln(c, string(b))
		return
	case "quit":
		fmt.Fprintln(c, "bye")
		mainthread.Wait(func() { qt.QCoreApplication_Exit() })
		return
	default:
		fmt.Fprintln(c, "error: unknown request")
		return
	}
	if needFrame {
		select {
		case r := <-wait:
			fmt.Fprintln(c, r)
		case <-time.After(3 * time.Second):
			fmt.Fprintln(c, "timeout")
		}
		return
	}
	fmt.Fprintln(c, "ok")
}

// watch subscribes to the daemon and reloads on every change.
func (a *app) watch() {
	for {
		c, err := net.Dial("unix", ipc.SocketPath())
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		fmt.Fprintln(c, `{"op":"subscribe"}`)
		sc := bufio.NewScanner(c)
		for sc.Scan() {
			var ev ipc.Event
			if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Event == "changed" {
				mainthread.Wait(a.reload)
			}
		}
		c.Close()
		time.Sleep(time.Second)
	}
}

// qmlDir returns STASHD_QML_DIR (dev) or extracts the embedded QML once per build.
func qmlDir() (string, error) {
	if d := os.Getenv("STASHD_QML_DIR"); d != "" {
		return d, nil
	}
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = os.TempDir()
	}
	exe, _ := os.Executable()
	stamp := "x"
	if fi, err := os.Stat(exe); err == nil {
		stamp = fmt.Sprintf("%x-%x", fi.ModTime().UnixNano(), fi.Size())
	}
	dir := filepath.Join(base, "stashd-qml-"+stamp)
	if _, err := os.Stat(filepath.Join(dir, "Main.qml")); err == nil {
		return dir, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	err := fs.WalkDir(qmlFS, "qml", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := qmlFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, filepath.Base(p)), b, 0o600)
	})
	return dir, err
}

func dbPath() string {
	if p := os.Getenv("STASHD_DB"); p != "" {
		return p
	}
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "stashd", "stashd.db")
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func commandsFrom(p settings.Settings) paste.Commands {
	return paste.Commands{
		CopyToolCmd:               p.CopyToolCmd,
		X11CopyToolCmd:            p.X11CopyToolCmd,
		PasteSimulationCmdWayland: p.PasteSimulationCmdWayland,
		PasteSimulationCmdX11:     p.PasteSimulationCmdX11,
		PasteSimulationDelayMs:    p.PasteSimulationDelayMs,
	}
}

const version = "0.1.0-dev"

// publishSettings sends everything the Settings page shows to QML as one JSON string.
func (a *app) publishSettings() {
	svc, err := settings.LoadService(settings.ServiceConfigPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: service config:", err)
	}
	if svc.ExcludedApps == nil {
		svc.ExcludedApps = []string{}
	}
	st, _ := state.Load()
	b, _ := json.Marshal(map[string]any{
		"settings": a.prefs,
		"service": map[string]any{
			"maxHistory": svc.MaxHistory, "keepDays": svc.KeepDays,
			"excludedApps": svc.ExcludedApps, "allowDuplicates": svc.AllowDuplicates,
		},
		"paused":  st.Paused,
		"accents": settings.Accents,
		"version": version,
	})
	a.setProp("appSettingsJson", string(b))
}

func (a *app) setSetting(key, value string) error {
	next := a.prefs
	if err := next.Set(key, json.RawMessage(value)); err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui:", err)
		a.publishSettings() // snap the page back to the saved value
		return err
	}
	if err := settings.Save(next); err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: save settings:", err)
		a.publishSettings()
		return err
	}
	a.prefs = next
	a.cmds = commandsFrom(next)
	a.setProp("appTheme", next.Theme)
	a.setProp("appAccent", next.AccentColor)
	a.setProp("appHoverSelect", next.HoverToSelect)
	if key == "start_on_login" {
		if err := setAutostart(next.StartOnLogin); err != nil {
			fmt.Fprintln(os.Stderr, "stashd-ui: autostart:", err)
		}
	}
	a.publishSettings()
	return nil
}

func (a *app) setService(value string) {
	var v struct {
		MaxHistory      int      `json:"maxHistory"`
		KeepDays        int      `json:"keepDays"`
		ExcludedApps    []string `json:"excludedApps"`
		AllowDuplicates bool     `json:"allowDuplicates"`
	}
	if err := json.Unmarshal([]byte(value), &v); err == nil {
		err = settings.SaveService(settings.ServiceConfigPath(), settings.ServiceConfig{
			MaxHistory: v.MaxHistory, KeepDays: v.KeepDays, ExcludedApps: v.ExcludedApps, AllowDuplicates: v.AllowDuplicates,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "stashd-ui: save service config:", err)
		}
	}
	a.publishSettings()
}

// setAutostart writes or removes ~/.config/autostart/stashd.desktop.
func setAutostart(on bool) error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	p := filepath.Join(base, "autostart", "stashd.desktop")
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte("[Desktop Entry]\nType=Application\nName=Stashd\nComment=Clipboard history\nExec=stashd-ui --resident\nIcon=stashd\nX-GNOME-Autostart-enabled=true\nNoDisplay=true\n"), 0o644)
}

// publishPreview sends the preview page its clip. row -1 keeps the last row.
func (a *app) publishPreview(row int, flash string) {
	if row >= 0 {
		a.previewRow = row
	}
	r := a.preview
	heading := map[string]string{"text": "Text", "url": "Link", "code": "Code", "image": "Image", "path": "Path", "color": "Colour"}[string(r.Clip.Kind)]
	if heading == "" {
		heading = "Text"
	}
	meta := []string{}
	for _, part := range strings.Split(r.Meta, " · ") { // "Kitty · 2m · 3 lines": keep app and age
		if part != "" && !strings.Contains(part, "line") {
			meta = append(meta, part)
		}
	}
	if r.Clip.Kind != "image" {
		meta = append(meta, preview.Stats(r.Clip.Value))
	}
	b, _ := json.Marshal(map[string]any{
		"row": a.previewRow, "kind": r.Clip.Kind, "value": r.Clip.Value, "imageUrl": r.ImageURL,
		"rtl": view.IsRTL(r.Clip.Value), "heading": heading, "meta": strings.Join(meta, " · "),
		"flash": flash, "nonce": time.Now().UnixNano(), // re-publish even when nothing else changed
	})
	a.setProp("appPreviewJson", string(b))
}

// preferWayland runs the UI natively on Wayland even when the session exports
// QT_QPA_PLATFORM=xcb (common on Hyprland for older Qt apps): the cursor popup
// needs layer-shell, which XWayland cannot provide. xcb stays as the fallback.
// STASHD_QT_PLATFORM forces a platform; STASHD_NO_LAYER_SHELL keeps the session's.
func preferWayland() {
	if p := os.Getenv("STASHD_QT_PLATFORM"); p != "" {
		os.Setenv("QT_QPA_PLATFORM", p)
		return
	}
	if os.Getenv("WAYLAND_DISPLAY") == "" || os.Getenv("STASHD_NO_LAYER_SHELL") != "" {
		return
	}
	if p := strings.ToLower(os.Getenv("QT_QPA_PLATFORM")); p == "" || strings.HasPrefix(p, "xcb") {
		os.Setenv("QT_QPA_PLATFORM", "wayland;xcb")
	}
}
