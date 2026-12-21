// Package cursor finds where the pointer is and where to put the popup.
//
// Exact on Hyprland (hyprctl) and X11 (xdotool). On Sway the popup goes next
// to the focused window. Everywhere else (GNOME, Niri, KDE Wayland for now)
// it is centred on the screen the compositor picks.
package cursor

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Source tells how precise a Point is.
type Source string

const (
	Exact   Source = "cursor"
	Focused Source = "focused-window"
	Center  Source = "center"
)

// Point is a position in global logical coordinates, plus the monitor it is
// on when the compositor tells us.
type Point struct {
	X, Y    int
	Monitor string
	Source  Source
}

// Runner runs a command and returns stdout; swapped in tests.
var Runner = func(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).Output()
}

// Locate returns the best position available on this desktop.
func Locate() Point {
	// STASHD_CURSOR="X,Y" forces a position (testing, or compositors we can't query).
	if v := os.Getenv("STASHD_CURSOR"); v != "" {
		var p Point
		if xs, ys, ok := strings.Cut(v, ","); ok {
			x, e1 := strconv.Atoi(strings.TrimSpace(xs))
			y, e2 := strconv.Atoi(strings.TrimSpace(ys))
			if e1 == nil && e2 == nil {
				p = Point{X: x, Y: y, Source: Exact}
				return p
			}
		}
	}
	switch {
	case os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "":
		if p, err := hyprland(); err == nil {
			return p
		}
	case os.Getenv("SWAYSOCK") != "":
		if p, err := sway(); err == nil {
			return p
		}
	case os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DISPLAY") != "":
		if p, err := x11(); err == nil {
			return p
		}
	}
	return Point{Source: Center}
}

type hyprMonitor struct {
	Name      string  `json:"name"`
	X         int     `json:"x"`
	Y         int     `json:"y"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Scale     float64 `json:"scale"`
	Transform int     `json:"transform"`
}

func hyprland() (Point, error) {
	out, err := Runner("hyprctl", "cursorpos", "-j")
	if err != nil {
		return Point{}, err
	}
	var c struct{ X, Y float64 }
	if err := json.Unmarshal(out, &c); err != nil {
		return Point{}, err
	}
	p := Point{X: int(c.X), Y: int(c.Y), Source: Exact}
	if mout, err := Runner("hyprctl", "monitors", "-j"); err == nil {
		var mons []hyprMonitor
		if json.Unmarshal(mout, &mons) == nil {
			for _, m := range mons {
				w, h := logicalSize(m)
				if p.X >= m.X && p.X < m.X+w && p.Y >= m.Y && p.Y < m.Y+h {
					p.Monitor = m.Name
					break
				}
			}
		}
	}
	return p, nil
}

// logicalSize is the monitor size in layout coordinates (scale and rotation applied).
func logicalSize(m hyprMonitor) (int, int) {
	s := m.Scale
	if s <= 0 {
		s = 1
	}
	w, h := int(float64(m.Width)/s+0.5), int(float64(m.Height)/s+0.5)
	if m.Transform%2 == 1 {
		w, h = h, w
	}
	return w, h
}

func sway() (Point, error) {
	out, err := Runner("swaymsg", "-t", "get_tree", "-r")
	if err != nil {
		return Point{}, err
	}
	var root swayNode
	if err := json.Unmarshal(out, &root); err != nil {
		return Point{}, err
	}
	n, output := findFocused(&root, "")
	if n == nil {
		return Point{}, errors.New("no focused window")
	}
	// Top-left area of the focused window, slightly inset, like a context menu.
	return Point{X: n.Rect.X + 48, Y: n.Rect.Y + 48, Monitor: output, Source: Focused}, nil
}

type swayNode struct {
	Type          string                            `json:"type"`
	Name          string                            `json:"name"`
	Focused       bool                              `json:"focused"`
	Rect          struct{ X, Y, Width, Height int } `json:"rect"`
	Nodes         []swayNode                        `json:"nodes"`
	FloatingNodes []swayNode                        `json:"floating_nodes"`
}

func findFocused(n *swayNode, output string) (*swayNode, string) {
	if n.Type == "output" {
		output = n.Name
	}
	if n.Focused && (n.Type == "con" || n.Type == "floating_con") {
		return n, output
	}
	for i := range n.Nodes {
		if f, o := findFocused(&n.Nodes[i], output); f != nil {
			return f, o
		}
	}
	for i := range n.FloatingNodes {
		if f, o := findFocused(&n.FloatingNodes[i], output); f != nil {
			return f, o
		}
	}
	return nil, ""
}

func x11() (Point, error) {
	out, err := Runner("xdotool", "getmouselocation", "--shell")
	if err != nil {
		return Point{}, err
	}
	p := Point{Source: Exact}
	got := 0
	for _, line := range strings.Split(string(out), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			continue
		}
		switch k {
		case "X":
			p.X, got = n, got+1
		case "Y":
			p.Y, got = n, got+1
		}
	}
	if got != 2 {
		return Point{}, errors.New("xdotool: no position")
	}
	return p, nil
}
