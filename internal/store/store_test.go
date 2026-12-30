package store

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/d7omdev/stashd/internal/clipse/config"
	"github.com/d7omdev/stashd/internal/kind"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	clock := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	s.now = func() time.Time { clock = clock.Add(time.Second); return clock }
	return s
}

func add(t *testing.T, s *Store, v, fp string) {
	t.Helper()
	if fp == "" {
		fp = "null"
	}
	if err := s.Add(config.ClipboardItem{Value: v, FilePath: fp}); err != nil {
		t.Fatal(err)
	}
}

func values(t *testing.T, s *Store) []string {
	t.Helper()
	c, err := s.List(0)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(c))
	for i, x := range c {
		out[i] = x.Value
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAddNewestFirstAndKind(t *testing.T) {
	s := open(t)
	s.SourceApp = func() string { return "Kitty" }
	add(t, s, "hello", "")
	add(t, s, "https://github.com/d7omdev/stashd", "")
	add(t, s, "اتفقنا نتقابل بكرة الساعة ٨", "")
	if got := values(t, s); !eq(got, []string{"اتفقنا نتقابل بكرة الساعة ٨", "https://github.com/d7omdev/stashd", "hello"}) {
		t.Fatalf("order: %q", got)
	}
	c, _ := s.List(0)
	if c[1].Kind != kind.URL || c[0].Kind != kind.Text || c[0].SourceApp != "Kitty" {
		t.Fatalf("metadata: %+v", c[:2])
	}
}

func TestDuplicateTextMovesToTopAndKeepsPin(t *testing.T) {
	s := open(t)
	add(t, s, "a", "")
	add(t, s, "b", "")
	c, _ := s.List(0)
	if _, err := s.TogglePin(c[1].Recorded); err != nil { // pin "a"
		t.Fatal(err)
	}
	add(t, s, "a", "")
	c, _ = s.List(0)
	if len(c) != 2 || c[0].Value != "a" || !c[0].Pinned {
		t.Fatalf("dup handling: %+v", c)
	}
}

func TestDuplicateImageDeletesOldFile(t *testing.T) {
	s := open(t)
	dir := t.TempDir()
	old := filepath.Join(dir, "1234-20261220.png")
	newer := filepath.Join(dir, "1234-20261221.png")
	for _, f := range []string{old, newer} {
		os.WriteFile(f, []byte("png"), 0o600)
	}
	add(t, s, "📷 1234-20261220.png", old)
	add(t, s, "📷 1234-20261221.png", newer)
	c, _ := s.List(0)
	if len(c) != 1 || c[0].FilePath != newer || c[0].Kind != kind.Image {
		t.Fatalf("image dup: %+v", c)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("old image file should be deleted, err=%v", err)
	}
}

func TestAllowDuplicates(t *testing.T) {
	s := open(t)
	s.Rules.AllowDuplicates = true
	add(t, s, "x", "")
	add(t, s, "x", "")
	if n := len(values(t, s)); n != 2 {
		t.Fatalf("want 2, got %d", n)
	}
}

func TestMaxItemsKeepsPinned(t *testing.T) {
	s := open(t)
	s.Rules.MaxItems = 2
	add(t, s, "pinned", "")
	c, _ := s.List(0)
	s.TogglePin(c[0].Recorded)
	for _, v := range []string{"1", "2", "3", "4"} {
		add(t, s, v, "")
	}
	if got := values(t, s); !eq(got, []string{"4", "3", "pinned"}) {
		t.Fatalf("got %q", got)
	}
}

func TestMaxAgePrunesUnpinnedOnly(t *testing.T) {
	s := open(t)
	add(t, s, "old", "")
	add(t, s, "keep", "")
	c, _ := s.List(0)
	s.TogglePin(c[0].Recorded) // pin "keep"
	base := s.now()
	s.now = func() time.Time { return base.Add(48 * time.Hour) }
	s.Rules.MaxAge = 24 * time.Hour
	if err := s.Prune(); err != nil {
		t.Fatal(err)
	}
	if got := values(t, s); !eq(got, []string{"keep"}) {
		t.Fatalf("got %q", got)
	}
}

func TestTogglePinReturnsPreviousState(t *testing.T) {
	s := open(t)
	add(t, s, "x", "")
	c, _ := s.List(0)
	was, err := s.TogglePin(c[0].Recorded)
	if err != nil || was {
		t.Fatalf("first toggle: was=%v err=%v", was, err)
	}
	was, _ = s.TogglePin(c[0].Recorded)
	if !was {
		t.Fatal("second toggle should report it was pinned")
	}
	if _, err := s.TogglePin("nope"); err == nil {
		t.Fatal("unknown timestamp should error")
	}
}

func TestDeleteAndClearTypes(t *testing.T) {
	s := open(t)
	img := filepath.Join(t.TempDir(), "99-1.png")
	os.WriteFile(img, []byte("png"), 0o600)
	add(t, s, "text1", "")
	add(t, s, "📷 99-1.png", img)
	add(t, s, "text2", "")
	c, _ := s.List(0)
	s.TogglePin(c[0].Recorded) // pin text2
	if err := s.Clear("unpinned"); err != nil {
		t.Fatal(err)
	}
	if got := values(t, s); !eq(got, []string{"text2"}) {
		t.Fatalf("after clear unpinned: %q", got)
	}
	if _, err := os.Stat(img); !os.IsNotExist(err) {
		t.Fatal("cleared image file should be removed")
	}
	if err := s.Delete([]string{c[0].Recorded}); err != nil {
		t.Fatal(err)
	}
	if n := len(values(t, s)); n != 0 {
		t.Fatalf("want empty, got %d", n)
	}
}

func TestBackendHookRoutesClipseAPI(t *testing.T) {
	s := open(t)
	config.Backend = s
	defer func() { config.Backend = nil }()
	if err := config.AddClipboardItem("via clipse", "null"); err != nil {
		t.Fatal(err)
	}
	h := config.GetHistory()
	if len(h) != 1 || h[0].Value != "via clipse" {
		t.Fatalf("clipse API did not reach SQLite: %+v", h)
	}
}

func TestImportKeepsTimestampsAndIsIdempotent(t *testing.T) {
	s := open(t)
	clips := []Clip{{Value: "old", Recorded: "2026-01-01 10:00:00.1", Pinned: true, CreatedAt: time.Date(2026, 1, 1, 10, 0, 0, 0, time.Local)}}
	n, err := s.Import(clips)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	n, _ = s.Import(clips)
	if n != 0 {
		t.Fatalf("second import should skip, got %d", n)
	}
	c, _ := s.List(0)
	if !c[0].Pinned || c[0].Recorded != "2026-01-01 10:00:00.1" {
		t.Fatalf("%+v", c[0])
	}
}

func TestAddSkipsEmptyItems(t *testing.T) {
	s := open(t)
	if err := s.Add(config.ClipboardItem{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.List(0); len(got) != 0 {
		t.Fatalf("blank clip stored: %+v", got)
	}
}

func TestDeleteManyRemovesAllGivenClips(t *testing.T) {
	s := open(t)
	for _, v := range []string{"a", "b", "c"} {
		if err := s.Add(config.ClipboardItem{Value: v}); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := s.List(0)
	if err := s.Delete([]string{all[0].Recorded, all[2].Recorded}); err != nil {
		t.Fatal(err)
	}
	left, _ := s.List(0)
	if len(left) != 1 || left[0].Value != all[1].Value {
		t.Fatalf("left %+v", left)
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("STASHD_DB", "")
	t.Setenv("XDG_DATA_HOME", "/data")
	if got := DefaultPath(); got != "/data/stashd/stashd.db" {
		t.Errorf("xdg: %s", got)
	}
	t.Setenv("STASHD_DB", "/x/y.db")
	if got := DefaultPath(); got != "/x/y.db" {
		t.Errorf("override: %s", got)
	}
}

func TestDifferentImagesOfEqualSizeAreKept(t *testing.T) {
	s := open(t)
	dir := t.TempDir()
	for i, body := range []string{"abc", "xyz"} {
		name := fmt.Sprintf("3-%d.png", i)
		os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600)
		add(t, s, "📷 "+name, filepath.Join(dir, name))
	}
	if got := values(t, s); len(got) != 2 {
		t.Fatalf("a different image was dropped as a duplicate: %q", got)
	}
}

func TestConcurrentWritersLoseNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")
	const writers, each = 4, 50
	var wg sync.WaitGroup
	for w := range writers {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range each {
				v := fmt.Sprintf("%d-%d", w, i)
				if err := s.Add(config.ClipboardItem{Value: v, Recorded: v}); err != nil {
					t.Errorf("add %s: %v", v, err)
				}
			}
		}()
	}
	wg.Wait()
}

func onDisk(t *testing.T, path, text string) bool {
	t.Helper()
	for _, p := range []string{path, path + "-wal"} {
		b, err := os.ReadFile(p)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte(text)) {
			return true
		}
	}
	return false
}

func TestDeletedTextLeavesTheDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for name, remove := range map[string]func() error{
		"delete": func() error { return s.Delete([]string{"r"}) },
		"clear":  func() error { return s.Clear("all") },
		"prune": func() error {
			s.Rules.MaxAge = time.Nanosecond
			defer func() { s.Rules.MaxAge = 0 }()
			return s.Prune()
		},
	} {
		if err := s.Add(config.ClipboardItem{Value: "hunter2-secret", Recorded: "r"}); err != nil {
			t.Fatal(err)
		}
		if !onDisk(t, path, "hunter2-secret") {
			t.Fatal("test is broken: the clip never reached the disk")
		}
		if err := remove(); err != nil {
			t.Fatal(err)
		}
		if onDisk(t, path, "hunter2-secret") {
			t.Errorf("%s left the text on disk", name)
		}
	}
}

func TestPurgeOldDeleted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	add(t, s, "keep me", "")
	add(t, s, "hunter2-secret", "")
	s.db.SetMaxOpenConns(1) // the pragma below is per connection
	if _, err := s.db.Exec(`PRAGMA secure_delete = 0; DELETE FROM clips WHERE value = 'hunter2-secret'`); err != nil {
		t.Fatal(err)
	}
	if !onDisk(t, path, "hunter2-secret") {
		t.Fatal("test is broken: the old version should leave the text behind")
	}
	if err := s.PurgeOldDeleted(); err != nil {
		t.Fatal(err)
	}
	if onDisk(t, path, "hunter2-secret") || !eq(values(t, s), []string{"keep me"}) {
		t.Fatalf("purge failed, clips now %q", values(t, s))
	}
}

func TestDatabaseIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")
	os.WriteFile(path, nil, 0o644) // as created by older versions
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	add(t, s, "x", "")
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		if st, err := os.Stat(p); err != nil || st.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", filepath.Base(p), st, err)
		}
	}
}

// On first run the daemon, a capture process and the window can all create the database at once.
func TestConcurrentFirstOpen(t *testing.T) {
	for range 20 {
		path := filepath.Join(t.TempDir(), "s.db")
		var wg sync.WaitGroup
		for range 6 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				s, err := Open(path)
				if err != nil {
					t.Error(err)
					return
				}
				s.Close()
			}()
		}
		wg.Wait()
	}
}
