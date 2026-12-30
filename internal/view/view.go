// Package view turns stored clips into the rows the window shows: grouping,
// filtering, relative times and text direction. Pure Go so it is unit-tested
// without Qt.
package view

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/d7omdev/stashd/internal/kind"
	"github.com/d7omdev/stashd/internal/store"
)

type Row struct {
	Clip     store.Clip
	Title    string // first meaningful line, trimmed for one-line display
	Meta     string // "Kitty · 2m" (+ " · 3 lines")
	Group    string // Today | Yesterday | Earlier
	RTL      bool
	Number   int // 1..9 shortcut, 0 = none
	ImageURL string
}

// Filter narrows rows. Kind "" or "all" means every kind; "pinned" shows only pins.
type Filter struct {
	Query string
	Kind  string
}

// Build produces display rows: by recency in day groups (pins stay in place).
func Build(clips []store.Clip, f Filter, now time.Time) []Row {
	q := strings.ToLower(strings.TrimSpace(f.Query))
	var rows []Row
	for _, c := range clips {
		switch f.Kind {
		case "", "all":
		case "pinned":
			if !c.Pinned {
				continue
			}
		default:
			if string(c.Kind) != f.Kind {
				continue
			}
		}
		if q != "" && !matches(c, q) {
			continue
		}
		r := Row{Clip: c, Title: Title(c.Value), RTL: IsRTL(c.Value)}
		lines := strings.Count(strings.TrimRight(c.Value, "\n"), "\n") + 1
		parts := []string{}
		if c.SourceApp != "" {
			parts = append(parts, c.SourceApp)
		}
		parts = append(parts, Ago(c.CreatedAt, now))
		if c.Kind == kind.Image {
			r.ImageURL = (&url.URL{Scheme: "file", Path: c.FilePath}).String()
			size := imageSize(c.FilePath)
			if name := c.ImageName(); name != "" {
				r.Title, r.RTL = Title(name), IsRTL(name)
				if size != "" {
					parts = append(parts, size)
				}
			} else {
				r.Title, r.RTL = strings.TrimSpace("Image "+size), false
			}
		} else if lines > 1 {
			parts = append(parts, fmt.Sprintf("%d lines", lines))
		}
		r.Meta = strings.Join(parts, " · ")
		r.Group = dayGroup(c.CreatedAt, now)
		rows = append(rows, r)
	}
	for i := range rows {
		if i < 9 {
			rows[i].Number = i + 1
		}
	}
	return rows
}

var imageSizes sync.Map // path -> "1280 × 720"; image files never change once stored

// imageSize reads the dimensions from the file's header, "" when it can't.
func imageSize(path string) string {
	if v, ok := imageSizes.Load(path); ok {
		return v.(string)
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	c, _, err := image.DecodeConfig(f)
	if err != nil {
		return ""
	}
	size := fmt.Sprintf("%d × %d", c.Width, c.Height)
	imageSizes.Store(path, size)
	return size
}

func matches(c store.Clip, q string) bool {
	return strings.Contains(strings.ToLower(c.Value), q) || strings.Contains(strings.ToLower(c.SourceApp), q)
}

func dayGroup(t, now time.Time) string {
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	if y1 == y2 && m1 == m2 && d1 == d2 {
		return "Today"
	}
	yd := now.AddDate(0, 0, -1)
	if y, m, d := yd.Date(); y1 == y && m1 == m && d1 == d {
		return "Yesterday"
	}
	return "Earlier"
}

// Title is the first non-blank line with whitespace collapsed, capped at 200 runes.
func Title(v string) string {
	for _, line := range strings.Split(v, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			if r := []rune(line); len(r) > 200 {
				return string(r[:200]) + "…"
			}
			return line
		}
	}
	return "(blank)"
}

// IsRTL reports whether the first strong character is right-to-left (Arabic, Hebrew...).
func IsRTL(v string) bool {
	for _, r := range v {
		switch {
		case unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Syriac, unicode.Thaana):
			return true
		case unicode.IsLetter(r):
			return false
		}
	}
	return false
}

// Ago renders a short relative time: now, 5m, 3h, Mon, 12 Dec.
func Ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 7*24*time.Hour:
		return t.Format("Mon")
	case t.Year() == now.Year():
		return t.Format("2 Jan")
	}
	return t.Format("2 Jan 2006")
}
