// Command stashd-ui is the Stashd window and cursor popup (Qt Quick via miqt).
//
// Normally it runs resident and hidden (`stashd-ui --resident`, started by
// `stashd popup` / `stashd show` or a systemd unit), so showing it only maps an
// already-loaded window. Run without --resident it opens the main window once.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/qml"

	"github.com/d7omdev/stashd/internal/cursor"
	"github.com/d7omdev/stashd/internal/paste"
	"github.com/d7omdev/stashd/internal/settings"
	"github.com/d7omdev/stashd/internal/store"
	"github.com/d7omdev/stashd/internal/view"
)

type app struct {
	st         *store.Store
	model      *qt.QAbstractListModel
	ctx        *qml.QQmlContext
	clips      []store.Clip // last DB read; filtering rebuilds rows from this, not from disk
	rows       []view.Row
	filter     view.Filter
	cmds       paste.Commands
	resident   bool
	window     *qt.QWindow
	popup      *qt.QWindow
	popupFull  bool
	prefs      settings.Settings
	preview    view.Row // clip shown in the preview page
	openSerial int
	undo       []store.Deleted // clips Ctrl+Z puts back
	undoTimer  *time.Timer     // forgets them

	mu      sync.Mutex
	waiters []chan string // UI-socket clients waiting for the first frame
}

func main() {
	prefs, err := settings.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: settings:", err, "(using defaults)")
	}
	theme := flag.String("theme", envOr("STASHD_THEME", prefs.Theme), "system | dark | light | palette")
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

	st, err := store.Open(store.DefaultPath())
	if err != nil {
		fatal(err)
	}
	a := &app{st: st, cmds: prefs.PasteCommands(), resident: *resident}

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
	a.setUIPrefs(prefs)
	a.setProp("appOpenSettings", *openSettings)
	a.setProp("appKind", "")
	a.setProp("appUndoCount", 0)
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

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
