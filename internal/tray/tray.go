// Package tray is Stashd's tray icon (StatusNotifierItem over D-Bus, via
// fyne.io/systray, so no Qt widgets are loaded). The menu lists the latest
// clips for quick paste, plus Open, Pause history, Settings and Quit.
package tray

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
	"unicode/utf8"

	"fyne.io/systray"

	"github.com/d7omdev/stashd/internal/store"
)

// Actions are what the menu does; the daemon wires them up.
type Actions struct {
	Clips        func(n int) ([]store.Clip, error)
	PasteClip    func(c store.Clip) // copy, and paste when the setting says so
	OpenWindow   func()
	OpenSettings func()
	Paused       func() bool
	SetPaused    func(bool)
	Quit         func()
	Count        func() int // how many clips to list (tray_items_count)
}

// MaxItems caps the quick-paste list.
const MaxItems = 50

// Title is how a clip reads in the menu: one line, at most 48 characters.
func Title(c store.Clip) string {
	s := c.Value
	if c.FilePath != "" && c.FilePath != "null" {
		s = c.ImageName()
	}
	if s == "" && c.FilePath != "" && c.FilePath != "null" {
		if c.SourceApp != "" {
			return "Image from " + c.SourceApp
		}
		return "Image"
	}
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		s = "(blank)"
	}
	const max = 48
	if utf8.RuneCountInString(s) > max {
		r := []rune(s)
		s = strings.TrimSpace(string(r[:max-1])) + "…"
	}
	// D-Bus menus treat "_" as a mnemonic marker; double it to show it literally.
	s = strings.ReplaceAll(s, "_", "__")
	if c.Pinned {
		s = "📌 " + s
	}
	return s
}

type Tray struct {
	act   Actions
	mu    sync.Mutex
	slots []*systray.MenuItem
	shown []store.Clip
	empty *systray.MenuItem
	pause *systray.MenuItem
	end   func()
}

// Start shows the icon and returns once it is registered. Stop removes it.
func Start(act Actions, accent color.RGBA) *Tray {
	t := &Tray{act: act}
	start, end := systray.RunWithExternalLoop(func() { t.build(accent) }, func() {})
	t.end = end
	start()
	return t
}

func (t *Tray) Stop() {
	if t.end != nil {
		t.end()
	}
}

func (t *Tray) build(accent color.RGBA) {
	systray.SetIcon(Icon(accent))
	systray.SetTitle("Stashd")
	systray.SetTooltip("Stashd clipboard history")
	systray.SetOnTapped(func() { t.act.OpenWindow() })

	t.empty = systray.AddMenuItem("Nothing copied yet", "")
	t.empty.Disable()
	for i := 0; i < MaxItems; i++ {
		it := systray.AddMenuItem("", "Paste this clip")
		it.Hide()
		t.slots = append(t.slots, it)
		go func(i int, it *systray.MenuItem) {
			for range it.ClickedCh {
				t.mu.Lock()
				var c *store.Clip
				if i < len(t.shown) {
					cc := t.shown[i]
					c = &cc
				}
				t.mu.Unlock()
				if c != nil {
					t.act.PasteClip(*c)
				}
			}
		}(i, it)
	}
	systray.AddSeparator()
	open := systray.AddMenuItem("Open Stashd", "")
	t.pause = systray.AddMenuItemCheckbox("Pause history", "New copies aren't saved while paused", t.act.Paused())
	settings := systray.AddMenuItem("Settings…", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit Stashd", "")
	go func() {
		for {
			select {
			case <-open.ClickedCh:
				t.act.OpenWindow()
			case <-settings.ClickedCh:
				t.act.OpenSettings()
			case <-t.pause.ClickedCh:
				next := !t.act.Paused()
				t.act.SetPaused(next)
				t.syncPause(next)
			case <-quit.ClickedCh:
				t.act.Quit()
				return
			}
		}
	}()
	t.Refresh()
}

func (t *Tray) syncPause(p bool) {
	if p {
		t.pause.Check()
		systray.SetTooltip("Stashd (history paused)")
	} else {
		t.pause.Uncheck()
		systray.SetTooltip("Stashd clipboard history")
	}
}

// Refresh reloads the quick-paste list; call it whenever clips change.
func (t *Tray) Refresh() {
	n := t.act.Count()
	if n < 0 {
		n = 0
	}
	if n > MaxItems {
		n = MaxItems
	}
	clips, err := t.act.Clips(n)
	if err != nil {
		return
	}
	if len(clips) > n {
		clips = clips[:n]
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.shown = clips
	for i, it := range t.slots {
		if i < len(clips) {
			it.SetTitle(Title(clips[i]))
			it.Show()
		} else {
			it.Hide()
		}
	}
	if len(clips) == 0 {
		t.empty.Show()
	} else {
		t.empty.Hide()
	}
	t.syncPause(t.act.Paused())
}

// Icon draws the tray icon: a rounded square in the accent holding a white
// clipboard with a silver clip. 64 px PNG, supersampled and generated so it
// follows the accent.
func Icon(accent color.RGBA) []byte {
	const n, ss = 64, 4
	white := color.RGBA{255, 255, 255, 255}
	silver := color.RGBA{214, 220, 240, 255}
	shapes := []struct {
		x0, y0, x1, y1, r int
		c                 color.RGBA
	}{ // front to back
		{23, 9, 41, 19, 4, silver},
		{21, 7, 43, 21, 6, accent}, // gap that separates the clip from the board
		{15, 14, 49, 56, 5, white},
		{4, 4, 60, 60, 14, accent},
	}
	inRounded := func(x, y, x0, y0, x1, y1, r int) bool {
		if x < x0 || x >= x1 || y < y0 || y >= y1 {
			return false
		}
		cx, cy := x, y
		if x < x0+r {
			cx = x0 + r
		} else if x >= x1-r {
			cx = x1 - r - 1
		}
		if y < y0+r {
			cy = y0 + r
		} else if y >= y1-r {
			cy = y1 - r - 1
		}
		dx, dy := x-cx, y-cy
		return dx*dx+dy*dy <= r*r
	}
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var r, g, b, covered int
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px, py := x*ss+sx, y*ss+sy
					for _, sh := range shapes {
						if inRounded(px, py, sh.x0*ss, sh.y0*ss, sh.x1*ss, sh.y1*ss, sh.r*ss) {
							r, g, b, covered = r+int(sh.c.R), g+int(sh.c.G), b+int(sh.c.B), covered+1
							break
						}
					}
				}
			}
			if covered > 0 {
				img.SetRGBA(x, y, color.RGBA{uint8(r / covered), uint8(g / covered), uint8(b / covered), uint8(covered * 255 / (ss * ss))})
			}
		}
	}
	dark := func(v uint8) uint8 { return uint8(int(v) * 3 / 4) }
	drawS(img, color.RGBA{dark(accent.R), dark(accent.G), dark(accent.B), 255})
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

//go:embed smask.png
var sMaskPNG []byte

// drawS paints the bold S (a 256 px alpha mask of the app icon's S, averaged
// down 4x4) onto the board, in a darker shade of the accent.
func drawS(img *image.RGBA, col color.RGBA) {
	mask, err := png.Decode(bytes.NewReader(sMaskPNG))
	if err != nil {
		return
	}
	const ss = 4
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			sum := 0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					_, _, _, a := mask.At(x*ss+sx, y*ss+sy).RGBA()
					sum += int(a >> 8)
				}
			}
			cov := sum / (ss * ss)
			if cov == 0 {
				continue
			}
			base := img.RGBAAt(x, y)
			mix := func(from, to uint8) uint8 { return uint8((int(from)*(255-cov) + int(to)*cov) / 255) }
			img.SetRGBA(x, y, color.RGBA{mix(base.R, col.R), mix(base.G, col.G), mix(base.B, col.B), base.A})
		}
	}
}

// ParseHex turns "#7c9cff" into a colour (falls back to Stashd blue).
func ParseHex(s string) color.RGBA {
	c := color.RGBA{0x7c, 0x9c, 0xff, 255}
	if len(s) != 7 || s[0] != '#' {
		return c
	}
	v := func(h string) uint8 {
		var n uint8
		for _, ch := range h {
			n <<= 4
			switch {
			case ch >= '0' && ch <= '9':
				n |= uint8(ch - '0')
			case ch >= 'a' && ch <= 'f':
				n |= uint8(ch-'a') + 10
			case ch >= 'A' && ch <= 'F':
				n |= uint8(ch-'A') + 10
			}
		}
		return n
	}
	return color.RGBA{v(s[1:3]), v(s[3:5]), v(s[5:7]), 255}
}
