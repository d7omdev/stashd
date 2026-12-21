package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/d7omdev/stashd/internal/cursor"
	"github.com/d7omdev/stashd/internal/view"
)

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
	finish := func() {
		if done != nil {
			done()
		}
	}
	if !a.popup.IsVisible() {
		finish()
		return
	}
	if !a.popupFull {
		a.popup.Hide()
		finish()
		return
	}
	a.popup.QObject.SetProperty("wantKeyboard", qt.NewQVariant8(false))
	a.popup.RequestUpdate() // the interactivity change rides on the next surface commit
	serial := a.openSerial
	go func() {
		time.Sleep(50 * time.Millisecond)
		mainthread.Wait(func() {
			if a.openSerial == serial { // else the popup was re-shown meanwhile: keep it
				a.popup.Hide()
			}
			finish()
		})
	}()
}
