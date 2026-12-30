package view

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/d7omdev/stashd/internal/kind"
	"github.com/d7omdev/stashd/internal/store"
)

func TestBuildGroupsFiltersNumbers(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	clips := []store.Clip{
		{Value: "today text", Kind: kind.Text, SourceApp: "Kitty", CreatedAt: now.Add(-2 * time.Minute)},
		{Value: "https://x.dev", Kind: kind.URL, CreatedAt: now.Add(-3 * time.Hour)},
		{Value: "line1\nline2\n", Kind: kind.Text, CreatedAt: now.Add(-25 * time.Hour)},
		{Value: "📷 a.png", FilePath: "/i/a.png", Kind: kind.Image, CreatedAt: now.Add(-50 * time.Hour)},
		{Value: "pinned ssh", Kind: kind.Code, Pinned: true, CreatedAt: now.Add(-30 * 24 * time.Hour)},
	}
	rows := Build(clips, Filter{}, now)
	groups := []string{}
	for _, r := range rows {
		groups = append(groups, r.Group)
	}
	want := []string{"Today", "Today", "Yesterday", "Earlier", "Earlier"}
	for i := range want {
		if groups[i] != want[i] {
			t.Fatalf("groups %v", groups)
		}
	}
	if rows[0].Number != 1 || rows[4].Number != 5 {
		t.Fatal("numbers")
	}
	if rows[0].Meta != "Kitty · 2m" || rows[2].Meta != "Sun · 2 lines" && rows[2].Meta != "Sat · 2 lines" {
		t.Fatalf("meta %q / %q", rows[0].Meta, rows[2].Meta)
	}
	if rows[3].ImageURL != "file:///i/a.png" || rows[3].Title != "Image" {
		t.Fatalf("image row %+v", rows[3])
	}
	if got := Build(clips, Filter{Kind: "url"}, now); len(got) != 1 {
		t.Fatalf("kind filter: %d", len(got))
	}
	if got := Build(clips, Filter{Query: "KITTY"}, now); len(got) != 1 {
		t.Fatalf("query matches app name: %d", len(got))
	}
}

func TestRTLAndTitle(t *testing.T) {
	if !IsRTL("  «اتفقنا» نتقابل") || IsRTL("ok تمام") || IsRTL("123") {
		t.Fatal("rtl")
	}
	if Title("\n\n   hello    world \nnext") != "hello world" || Title("  \n") != "(blank)" {
		t.Fatal("title")
	}
}

func TestAgo(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	cases := map[time.Duration]string{10 * time.Second: "now", 5 * time.Minute: "5m", 3 * time.Hour: "3h"}
	for d, w := range cases {
		if g := Ago(now.Add(-d), now); g != w {
			t.Errorf("%s: %s", d, g)
		}
	}
	if g := Ago(now.AddDate(0, 0, -20), now); g != "1 Dec" {
		t.Error(g)
	}
}

func TestPinnedOnlyFilter(t *testing.T) {
	now := time.Now()
	clips := []store.Clip{
		{ID: 1, Value: "a", Kind: kind.Text, Pinned: true, Recorded: now.Format(time.RFC3339Nano)},
		{ID: 2, Value: "b", Kind: kind.Text, Recorded: now.Format(time.RFC3339Nano)},
		{ID: 3, Value: "https://x.dev", Kind: kind.URL, Pinned: true, Recorded: now.Format(time.RFC3339Nano)},
	}
	rows := Build(clips, Filter{Kind: "pinned"}, now)
	if len(rows) != 2 || !rows[0].Clip.Pinned || !rows[1].Clip.Pinned {
		t.Fatalf("want 2 pinned rows, got %+v", rows)
	}
	if rows := Build(clips, Filter{Kind: "pinned", Query: "x.dev"}, now); len(rows) != 1 || rows[0].Clip.ID != 3 {
		t.Fatalf("pinned + query: %+v", rows)
	}
	if rows := Build(clips, Filter{}, now); len(rows) != 3 {
		t.Fatalf("all: %d", len(rows))
	}
}

func TestImageURLIsEscaped(t *testing.T) {
	now := time.Now()
	rows := Build([]store.Clip{{Kind: kind.Image, FilePath: "/tmp/my pics/a#1.png", CreatedAt: now}}, Filter{}, now)
	if got := rows[0].ImageURL; got != "file:///tmp/my%20pics/a%231.png" {
		t.Fatalf("image url %q", got)
	}
}

func TestImageTitles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	f.Close()
	now := time.Now()
	clip := func(v string) store.Clip {
		return store.Clip{Value: v, FilePath: path, Kind: kind.Image, SourceApp: "Zen", CreatedAt: now}
	}
	rows := Build([]store.Clip{clip("📷 84-1.png"), clip("Pull requests")}, Filter{}, now)
	if rows[0].Title != "Image 40 × 30" || rows[0].Meta != "Zen · now" {
		t.Errorf("unnamed: %q, %q", rows[0].Title, rows[0].Meta)
	}
	if rows[1].Title != "Pull requests" || rows[1].Meta != "Zen · now · 40 × 30" {
		t.Errorf("named: %q, %q", rows[1].Title, rows[1].Meta)
	}
	if got := Build([]store.Clip{clip("Pull requests")}, Filter{Query: "pull"}, now); len(got) != 1 {
		t.Error("search should find an image by name")
	}
}
