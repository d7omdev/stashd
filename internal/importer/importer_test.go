package importer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d7omdev/stashd/internal/store"
)

func TestImportClipseHistory(t *testing.T) {
	dir := t.TempDir()
	clipseTmp := filepath.Join(dir, "clipse", "tmp_files")
	os.MkdirAll(clipseTmp, 0o700)
	img := filepath.Join(clipseTmp, "2048-20261201.png")
	os.WriteFile(img, []byte("\x89PNG fake"), 0o600)
	hist := filepath.Join(dir, "clipboard_history.json")
	// Real clipse format: newest first.
	os.WriteFile(hist, []byte(`{"clipboardHistory":[
	 {"value":"newest text","recorded":"2026-12-19 18:00:00.000000003","filePath":"null","pinned":false},
	 {"value":"📷 2048-20261201.png","recorded":"2026-12-01 09:00:00.000000002","filePath":"`+img+`","pinned":false},
	 {"value":"gone image","recorded":"2026-11-30 09:00:00.5","filePath":"/nope/1-1.png","pinned":false},
	 {"value":"ssh d7om@ssh.d7om.dev","recorded":"2026-11-01 08:00:00.000000001","filePath":"null","pinned":true}
	]}`), 0o600)

	s, err := store.Open(filepath.Join(dir, "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	imgDir := filepath.Join(dir, "stashd-images")
	res, err := Import(s, hist, imgDir)
	if err != nil {
		t.Fatal(err)
	}
	if res.Found != 4 || res.Imported != 3 || res.Pinned != 1 || res.Images != 1 || res.MissingImages != 1 {
		t.Fatalf("result %+v", res)
	}
	clips, _ := s.List(0)
	if len(clips) != 3 || clips[0].Value != "newest text" || clips[2].Value != "ssh d7om@ssh.d7om.dev" || !clips[2].Pinned {
		t.Fatalf("order/pins wrong: %+v", clips)
	}
	if clips[1].FilePath != filepath.Join(imgDir, "2048-20261201.png") {
		t.Fatalf("image should be copied into stashd dir, got %s", clips[1].FilePath)
	}
	if _, err := os.Stat(clips[1].FilePath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(img); err != nil {
		t.Fatal("clipse's original image must be left alone")
	}
	res, _ = Import(s, hist, imgDir)
	if res.Imported != 0 {
		t.Fatalf("re-import should add nothing, got %d", res.Imported)
	}
}
