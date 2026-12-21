// Command stashd-ui is the Stashd window (Qt Quick via miqt).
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
	"path/filepath"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/mappu/miqt/qt6/qml"

	"github.com/d7omdev/stashd/internal/ipc"
	"github.com/d7omdev/stashd/internal/paste"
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
	st     *store.Store
	model  *qt.QAbstractListModel
	ctx    *qml.QQmlContext
	rows   []view.Row
	filter view.Filter
	cmds   paste.Commands
	quit   func()
}

func main() {
	theme := flag.String("theme", envOr("STASHD_THEME", "dark"), "dark | light")
	accent := flag.String("accent", envOr("STASHD_ACCENT", "#7c9cff"), "accent colour")
	demo := flag.Bool("demo-backdrop", os.Getenv("STASHD_DEMO_BACKDROP") != "", "paint a backdrop (for screenshots without a compositor)")
	shot := flag.String("screenshot", "", "save a PNG of the window after it renders, then exit")
	flag.Parse()

	qt.QGuiApplication_SetDesktopFileName("stashd")
	qt.NewQGuiApplication(os.Args)

	st, err := store.Open(dbPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui:", err)
		os.Exit(1)
	}
	a := &app{st: st, cmds: paste.Defaults(), quit: func() { qt.QCoreApplication_Exit() }}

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
	a.ctx.SetContextProperty2("appTheme", qt.NewQVariant14(*theme))
	a.ctx.SetContextProperty2("appAccent", qt.NewQVariant14(*accent))
	a.ctx.SetContextProperty2("appDemoBackdrop", qt.NewQVariant8(*demo))
	a.ctx.SetContextProperty2("appHoverSelect", qt.NewQVariant8(true))
	a.ctx.SetContextProperty2("appScreenshot", qt.NewQVariant14(*shot))
	a.reload()

	dir, err := qmlDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui:", err)
		os.Exit(1)
	}
	engine.Load(qt.QUrl_FromLocalFile(filepath.Join(dir, "Main.qml")))
	if len(engine.RootObjects()) == 0 {
		fmt.Fprintln(os.Stderr, "stashd-ui: QML failed to load")
		os.Exit(1)
	}

	go a.watch()
	qt.QGuiApplication_Exec()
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
		if r, ok := row(); ok {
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
			// Hide first so focus returns to the previous app, then type Ctrl+V off the
			// Qt thread and quit once it has been delivered.
			for _, w := range qt.QGuiApplication_TopLevelWindows() {
				w.Hide()
			}
			go func() {
				_ = a.cmds.SimulatePaste()
				time.Sleep(100 * time.Millisecond)
				mainthread.Wait(a.quit)
			}()
		}
	case "close", "shotDone":
		a.quit()
	}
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
		stamp = fmt.Sprintf("%x", fi.ModTime().UnixNano())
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
