package preview

import (
	"strings"
	"testing"
)

func TestFormat(t *testing.T) {
	got, ok := Format(`{"a":1,"b":[1,2]}`)
	if !ok || !strings.Contains(got, "\n  \"a\": 1,") {
		t.Fatalf("%v %q", ok, got)
	}
	if again, ok := Format(got); ok || again != got {
		t.Fatal("already formatted should report no change")
	}
	for _, s := range []string{"hello", "{not json", "", "  "} {
		if out, ok := Format(s); ok || out != s {
			t.Fatalf("%q changed", s)
		}
	}
}

func TestStats(t *testing.T) {
	cases := map[string]string{
		"hi":                 "1 word · 2 characters",
		"one two\nthree":     "2 lines · 3 words · 13 characters",
		"اتفقنا نتقابل بكرة": "3 words · 18 characters",
		"":                   "empty",
	}
	for in, want := range cases {
		if got := Stats(in); got != want {
			t.Errorf("Stats(%q) = %q, want %q", in, got, want)
		}
	}
	if !strings.Contains(Stats(strings.Repeat("a ", 6000)), "kB") {
		t.Fatal("big clip should show its size")
	}
}
