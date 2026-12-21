package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteReplacesAtomically(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "f.json")
	for _, want := range []string{"one", "two"} {
		if err := Write(p, []byte(want), 0o700); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(p); string(got) != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
	if es, _ := os.ReadDir(filepath.Dir(p)); len(es) != 1 {
		t.Errorf("temp files left behind: %v", es)
	}
}
