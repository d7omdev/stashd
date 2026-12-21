package cursor

import (
	"errors"
	"strings"
	"testing"
)

func fake(t *testing.T, outputs map[string]string) {
	t.Helper()
	old := Runner
	t.Cleanup(func() { Runner = old })
	Runner = func(name string, args ...string) ([]byte, error) {
		key := name + " " + strings.Join(args, " ")
		if v, ok := outputs[key]; ok {
			return []byte(v), nil
		}
		return nil, errors.New("not faked: " + key)
	}
}

func TestHyprlandPicksMonitorWithScaleAndRotation(t *testing.T) {
	fake(t, map[string]string{
		"hyprctl cursorpos -j": `{"x": 2100.5, "y": 300}`,
		"hyprctl monitors -j": `[
		 {"name":"eDP-1","x":0,"y":0,"width":2880,"height":1800,"scale":2,"transform":0},
		 {"name":"DP-2","x":1440,"y":0,"width":2560,"height":1440,"scale":1,"transform":1}]`,
	})
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "x")
	p := Locate()
	if p.X != 2100 || p.Y != 300 || p.Monitor != "DP-2" || p.Source != Exact {
		t.Fatalf("%+v", p)
	}
}

func TestHyprlandFallsBackToCenter(t *testing.T) {
	fake(t, map[string]string{})
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "x")
	if p := Locate(); p.Source != Center {
		t.Fatalf("%+v", p)
	}
}

func TestSwayFocusedWindow(t *testing.T) {
	fake(t, map[string]string{"swaymsg -t get_tree -r": `{"type":"root","nodes":[{"type":"output","name":"HDMI-A-1","nodes":[
	 {"type":"workspace","nodes":[{"type":"con","focused":false,"rect":{"x":0,"y":0}},{"type":"con","focused":true,"rect":{"x":960,"y":30,"width":960,"height":1050}}]}]}]}`})
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	t.Setenv("SWAYSOCK", "/run/sway")
	p := Locate()
	if p.X != 1008 || p.Y != 78 || p.Monitor != "HDMI-A-1" || p.Source != Focused {
		t.Fatalf("%+v", p)
	}
}

func TestX11(t *testing.T) {
	fake(t, map[string]string{"xdotool getmouselocation --shell": "X=812\nY=455\nSCREEN=0\nWINDOW=1234\n"})
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	t.Setenv("SWAYSOCK", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", ":0")
	if p := Locate(); p.X != 812 || p.Y != 455 || p.Source != Exact {
		t.Fatalf("%+v", p)
	}
}

func TestPlace(t *testing.T) {
	scr := Rect{X: 1920, Y: 0, W: 1920, H: 1080}
	w, h := 316, 300
	// Middle of the screen: below-right, notch under the pointer.
	pl := Place(Point{X: 1920 + 500, Y: 200, Source: Exact}, scr, w, h)
	if !pl.Below || pl.Y != 214 || pl.X+pl.NotchX != 500+0 && pl.X+pl.NotchX != 500 {
		t.Fatalf("middle %+v", pl)
	}
	if pl.X+pl.NotchX != 500 {
		t.Fatalf("notch should point at pointer: %+v", pl)
	}
	// Near the bottom: flips above.
	pl = Place(Point{X: 1920 + 500, Y: 1000, Source: Exact}, scr, w, h)
	if pl.Below || pl.Y+h+notchGap != 1000 {
		t.Fatalf("bottom %+v", pl)
	}
	// Near the right edge: card clamps, notch slides right but stays off the corner.
	pl = Place(Point{X: 1920 + 1915, Y: 200, Source: Exact}, scr, w, h)
	if pl.X != 1920-w-edge || pl.NotchX != w-notchSide {
		t.Fatalf("right %+v", pl)
	}
	// Centre fallback.
	pl = Place(Point{Source: Center}, scr, w, h)
	if pl.X != (1920-w)/2 || pl.NotchX != -1 {
		t.Fatalf("center %+v", pl)
	}
	// Focused-window source: positioned, but no notch.
	pl = Place(Point{X: 1920 + 100, Y: 100, Source: Focused}, scr, w, h)
	if pl.NotchX != -1 || pl.Y != 114 {
		t.Fatalf("focused %+v", pl)
	}
}

func TestEnvOverride(t *testing.T) {
	t.Setenv("STASHD_CURSOR", "640, 360")
	if p := Locate(); p.X != 640 || p.Y != 360 || p.Source != Exact {
		t.Fatalf("%+v", p)
	}
}
