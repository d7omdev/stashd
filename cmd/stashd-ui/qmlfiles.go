package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed qml
var qmlFS embed.FS

// qmlDir returns STASHD_QML_DIR (dev) or extracts the embedded QML once per build.
func qmlDir() (string, error) {
	if d := os.Getenv("STASHD_QML_DIR"); d != "" {
		return d, nil
	}
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = os.TempDir()
	}
	exe, _ := os.Executable()
	stamp := "x"
	if fi, err := os.Stat(exe); err == nil {
		stamp = fmt.Sprintf("%x-%x", fi.ModTime().UnixNano(), fi.Size())
	}
	dir := filepath.Join(base, "stashd-qml-"+stamp)
	if _, err := os.Stat(filepath.Join(dir, "Main.qml")); err == nil {
		return dir, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	err := fs.WalkDir(qmlFS, "qml", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := qmlFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, filepath.Base(p)), b, 0o600)
	})
	return dir, err
}
