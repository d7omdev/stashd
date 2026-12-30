package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTakeAndPutBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	img := filepath.Join(t.TempDir(), "3-1.png")
	os.WriteFile(img, []byte("png"), 0o600)
	add(t, s, "hunter2-secret", "")
	add(t, s, "📷 3-1.png", img)
	add(t, s, "newest", "")
	before, _ := s.List(0)
	s.TogglePin(before[2].Recorded)
	before[2].Pinned = true

	gone, err := s.Take([]string{before[1].Recorded, before[2].Recorded, "unknown"})
	if err != nil || len(gone) != 2 {
		t.Fatalf("took %d, err %v", len(gone), err)
	}
	if _, err := os.Stat(img); !os.IsNotExist(err) || onDisk(t, path, "hunter2-secret") {
		t.Fatal("deleted clips must leave the disk even while undo is possible")
	}
	if err := s.PutBack(gone); err != nil {
		t.Fatal(err)
	}
	after, _ := s.List(0)
	if len(after) != 3 {
		t.Fatalf("got %+v", after)
	}
	for i := range after {
		a, b := after[i], before[i]
		if a.Recorded != b.Recorded || a.Value != b.Value || a.Pinned != b.Pinned || a.Kind != b.Kind || !a.CreatedAt.Equal(b.CreatedAt) {
			t.Errorf("row %d: got %+v want %+v", i, a, b)
		}
	}
	if b, _ := os.ReadFile(img); string(b) != "png" {
		t.Error("image file not restored")
	}
}

func TestPutBackKeepsNewerCopy(t *testing.T) {
	s := open(t)
	add(t, s, "again", "")
	c, _ := s.List(0)
	s.TogglePin(c[0].Recorded)
	gone, err := s.Take([]string{c[0].Recorded})
	if err != nil {
		t.Fatal(err)
	}
	add(t, s, "other", "")
	add(t, s, "again", "")
	if err := s.PutBack(gone); err != nil {
		t.Fatal(err)
	}
	c, _ = s.List(0)
	if !eq(values(t, s), []string{"again", "other"}) || !c[0].Pinned {
		t.Fatalf("got %+v", c)
	}
}
