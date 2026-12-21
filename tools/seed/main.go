// Command seed fills a Stashd database with the design-draft clips, for
// screenshots and UI work: STASHD_DB=/tmp/demo.db go run ./tools/seed
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/d7omdev/stashd/internal/store"
)

func main() {
	db := os.Getenv("STASHD_DB")
	if db == "" {
		fmt.Fprintln(os.Stderr, "set STASHD_DB")
		os.Exit(2)
	}
	os.Remove(db)
	s, err := store.Open(db)
	if err != nil {
		panic(err)
	}
	defer s.Close()
	now := time.Now()
	img := filepath.Join(filepath.Dir(db), "screenshot-2026-12-20-1832.png")
	writeShot(img)
	items := []struct {
		v, app string
		ago    time.Duration
		pin    bool
		file   string
	}{
		{"ssh d7om@ssh.d7om.dev -o ProxyCommand='cloudflared access ssh --hostname %h'", "Kitty", 5 * time.Hour, false, ""},
		{"open.spotify.com/playlist/1H56B9MsX96TgnlVNHpjTE", "Zen", 3 * time.Hour, false, ""},
		{"SELECT id, title, created_at FROM clips WHERE pinned = 1 ORDER BY created_at DESC;", "Zed", 2 * time.Hour, false, ""},
		{"Thanks for the quick reply. I can start on the 4th of January, happy to do a call this week.", "Thunderbird", time.Hour, true, ""},
		{"~/workspace/apps/clipse-gui/clipse_gui/ui/list_row.py", "Nautilus", 40 * time.Minute, false, ""},
		{"#8B5CF6", "Figma", 24 * time.Minute, false, ""},
		{"~/Documents/atum-changes-2026-12-20.pdf", "Nautilus", 30 * time.Minute, false, ""},
		{"~/workspace/apps/stashd", "Nautilus", 28 * time.Minute, false, ""},
		{"📷 screenshot-2026-12-20-1832.png", "Grim", 11 * time.Minute, false, img},
		{"hyprctl dispatch exec '[float; size 420 520] clipse-gui'", "Kitty", 6 * time.Minute, true, ""},
		{"https://github.com/d7omdev/clipse-gui/releases/tag/v0.10.0", "Zen", 2 * time.Minute, false, ""},
		{"اتفقنا نتقابل بكرة الساعة ٨ عند المكتب، هات اللابتوب معاك", "WhatsApp", 10 * time.Second, false, ""},
	}
	var clips []store.Clip
	for i, it := range items {
		t := now.Add(-it.ago)
		fp := "null"
		if it.file != "" {
			fp = it.file
		}
		clips = append(clips, store.Clip{Value: it.v, Recorded: t.Format("2006-01-02 15:04:05.000000000") + fmt.Sprint(i),
			FilePath: fp, Pinned: it.pin, SourceApp: it.app, CreatedAt: t})
	}
	if _, err := s.Import(clips); err != nil {
		panic(err)
	}
	fmt.Println("seeded", len(clips), "clips into", db)
}

func writeShot(path string) {
	w, h := 320, 200
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			f := float64(x+y) / float64(w+h)
			im.Set(x, y, color.RGBA{uint8(43 - 24*f), uint8(33 - 7*f), uint8(64 - 18*f), 255})
		}
	}
	box := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				im.Set(x, y, c)
			}
		}
	}
	box(24, 28, 164, 44, color.RGBA{139, 92, 246, 255})
	box(24, 60, 264, 72, color.RGBA{90, 90, 110, 255})
	box(24, 84, 216, 96, color.RGBA{70, 70, 90, 255})
	box(24, 124, 132, 172, color.RGBA{34, 211, 238, 140})
	box(144, 124, 252, 172, color.RGBA{60, 60, 80, 255})
	f, _ := os.Create(path)
	defer f.Close()
	png.Encode(f, im)
}
