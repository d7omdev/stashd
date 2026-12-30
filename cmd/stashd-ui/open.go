package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/d7omdev/stashd/internal/kind"
	"github.com/d7omdev/stashd/internal/preview"
	"github.com/d7omdev/stashd/internal/view"
)

// publishPreview sends the preview page its clip.
func (a *app) publishPreview(flash string) {
	r := a.preview
	heading := map[string]string{"text": "Text", "url": "Link", "code": "Code", "image": "Image", "path": "Path", "color": "Colour"}[string(r.Clip.Kind)]
	if heading == "" {
		heading = "Text"
	}
	if r.Clip.Kind == kind.Image {
		heading = r.Title
	}
	meta := []string{}
	for _, part := range strings.Split(r.Meta, " · ") { // "Kitty · 2m · 3 lines": keep app and age
		if part != "" && !strings.Contains(part, "line") {
			meta = append(meta, part)
		}
	}
	if r.Clip.Kind != "image" {
		meta = append(meta, preview.Stats(r.Clip.Value))
	}
	b, _ := json.Marshal(map[string]any{
		"kind": r.Clip.Kind, "value": r.Clip.Value, "imageUrl": r.ImageURL,
		"rtl": view.IsRTL(r.Clip.Value), "heading": heading, "meta": strings.Join(meta, " · "),
		"flash": flash, "nonce": time.Now().UnixNano(), // re-publish even when nothing else changed
	})
	a.setProp("appPreviewJson", string(b))
}

// openURL hands an http(s) link to the desktop's default browser and closes the popup/window.
func (a *app) openURL(v string) {
	u := strings.TrimSpace(v)
	if l := strings.ToLower(u); !strings.HasPrefix(l, "http://") && !strings.HasPrefix(l, "https://") {
		return
	}
	a.xdgOpen(u)
}

// openPath opens a copied file or folder (or, with folder set, its containing folder).
func (a *app) openPath(v string, folder bool) {
	p := strings.TrimSpace(v)
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		p = filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	st, err := os.Stat(p)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: open path:", err)
		return
	}
	if folder && !st.IsDir() {
		p = filepath.Dir(p)
	}
	a.xdgOpen(p)
}

func (a *app) xdgOpen(target string) {
	if err := exec.Command("xdg-open", target).Start(); err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: open:", err)
		return
	}
	a.dismiss()
}
