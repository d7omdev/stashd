// Command seed fills a Stashd database with demo clips, for
// screenshots and UI work: STASHD_DB=/tmp/demo.db go run ./tools/seed
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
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
	img := filepath.Join(filepath.Dir(db), "aurora-wallpaper.png")
	writeShot(img)
	items := []struct {
		v, app string
		ago    time.Duration
		pin    bool
		file   string
	}{
		{"docker compose up -d --build && docker compose logs -f web", "Kitty", 5 * time.Hour, false, ""},
		{"SELECT id, title, created_at FROM posts WHERE draft = 0 ORDER BY created_at DESC;", "Zed", 4 * time.Hour, false, ""},
		{"https://en.wikipedia.org/wiki/Clipboard_(computing)", "Firefox", 3 * time.Hour, false, ""},
		{"Hi Sam, thanks for the quick reply. Tuesday at 3 works for me, talk then!", "Thunderbird", 2 * time.Hour, true, ""},
		{`{"name":"aurora","version":"2.1.0","private":true,"theme":{"accent":"#FF5C8A","mode":"dark"},"tags":["demo","launch"]}`, "Zed", time.Hour, false, ""},
		{"~/Documents/invoice-0042.pdf", "Nautilus", 48 * time.Minute, false, ""},
		{"~/Projects/aurora", "Nautilus", 35 * time.Minute, false, ""},
		{"#FF5C8A", "Figma", 21 * time.Minute, false, ""},
		{"📷 " + filepath.Base(img), "Grim", 14 * time.Minute, false, img},
		{"git rebase -i HEAD~3 && git push --force-with-lease", "Kitty", 8 * time.Minute, true, ""},
		{"https://github.com/d7omdev/stashd", "Firefox", 3 * time.Minute, false, ""},
		{"Standup moved to 10:30, bring the launch checklist", "Slack", 20 * time.Second, false, ""},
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

// writeShot draws a layered dusk landscape, so previews have something to show.
func writeShot(path string) {
	const w, h = 1280, 800
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	mix := func(a, b color.RGBA, f float64) color.RGBA {
		f = min(max(f, 0), 1)
		l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*f) }
		return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
	}
	top, mid, low := color.RGBA{44, 38, 110, 255}, color.RGBA{226, 82, 140, 255}, color.RGBA{255, 190, 120, 255}
	sun := color.RGBA{255, 240, 200, 255}
	ridges := []struct {
		base, amp, freq, phase float64
		c                      color.RGBA
	}{
		{500, 60, 0.006, 0.4, color.RGBA{150, 62, 132, 255}},
		{580, 70, 0.0085, 2.1, color.RGBA{92, 44, 116, 255}},
		{670, 55, 0.011, 4.0, color.RGBA{44, 28, 82, 255}},
	}
	for x := range w {
		fx := float64(x)
		for y := range h {
			fy := float64(y)
			c := mix(top, mid, fy/330)
			if fy > 330 {
				c = mix(mid, low, (fy-330)/200)
			}
			c = mix(c, sun, 95-math.Hypot(fx-840, fy-350))
			for _, r := range ridges {
				edge := r.base - r.amp*(math.Sin(fx*r.freq+r.phase)+0.4*math.Sin(fx*r.freq*2.7+r.phase*2))
				c = mix(c, r.c, fy-edge)
			}
			im.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		panic(err)
	}
}
