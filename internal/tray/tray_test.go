package tray

import (
	"bytes"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/d7omdev/stashd/internal/store"
)

func TestTitle(t *testing.T) {
	cases := []struct {
		c    store.Clip
		want string
	}{
		{store.Clip{Value: "hello\n  world", FilePath: "null"}, "hello world"},
		{store.Clip{Value: "a_b", FilePath: "null"}, "a__b"},
		{store.Clip{Value: "📷 1-2.png", FilePath: "/tmp/i.png", SourceApp: "Grim"}, "Image from Grim"},
		{store.Clip{Value: "Pull requests", FilePath: "/tmp/i.png", SourceApp: "Zen"}, "Pull requests"},
		{store.Clip{Value: "   ", FilePath: "null"}, "(blank)"},
		{store.Clip{Value: "keep", FilePath: "null", Pinned: true}, "📌 keep"},
	}
	for _, tc := range cases {
		if got := Title(tc.c); got != tc.want {
			t.Errorf("Title(%q) = %q, want %q", tc.c.Value, got, tc.want)
		}
	}
	long := Title(store.Clip{Value: strings.Repeat("اختبار ", 20), FilePath: "null"})
	if r := []rune(long); len(r) > 48 || !strings.HasSuffix(long, "…") {
		t.Fatalf("long Arabic title not cut on a rune boundary: %q (%d runes)", long, len(r))
	}
}

func TestIconIsValidPNGInAccent(t *testing.T) {
	acc := ParseHex("#fb923c")
	if acc != (color.RGBA{0xfb, 0x92, 0x3c, 255}) {
		t.Fatalf("%v", acc)
	}
	img, err := png.Decode(bytes.NewReader(Icon(acc)))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 64 {
		t.Fatal(img.Bounds())
	}
	r, g, b, _ := img.At(8, 32).RGBA()
	if uint8(r>>8) != 0xfb || uint8(g>>8) != 0x92 || uint8(b>>8) != 0x3c {
		t.Fatalf("edge pixel not accent: %d %d %d", r>>8, g>>8, b>>8)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatal("corner should be transparent")
	}
	if ParseHex("nope") != (color.RGBA{0x7c, 0x9c, 0xff, 255}) {
		t.Fatal("fallback")
	}
}
