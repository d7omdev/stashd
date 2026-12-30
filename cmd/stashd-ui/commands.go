package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/d7omdev/stashd/internal/ipc"
	"github.com/d7omdev/stashd/internal/kind"
	"github.com/d7omdev/stashd/internal/preview"
	"github.com/d7omdev/stashd/internal/state"
	"github.com/d7omdev/stashd/internal/view"
)

const commandRole = 0x0100

// command is one JSON message from QML (control model, commandRole).
type command struct {
	Op    string   `json:"op"`
	Row   int      `json:"row"`
	Keys  []string `json:"keys"` // recorded values, for actions that outlive a model reset
	Query string   `json:"query"`
	Kind  string   `json:"kind"`
	Key   string   `json:"key"`
	Value string   `json:"value"` // JSON text
}

func logf(what string, err error) { fmt.Fprintln(os.Stderr, "stashd-ui: "+what+":", err) }

func (a *app) rowAt(i int) (view.Row, bool) {
	if i < 0 || i >= len(a.rows) {
		return view.Row{}, false
	}
	return a.rows[i], true
}

func (a *app) command(raw string) {
	var c command
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return
	}
	r, hasRow := a.rowAt(c.Row)
	switch c.Op {
	case "filter":
		a.filter.Query = c.Query
		a.rebuild()
	case "kind":
		a.filter.Kind = c.Kind
		a.rebuild()
	case "preview":
		if hasRow {
			a.preview = r
			a.publishPreview("")
		}
	case "openUrl", "open":
		if hasRow {
			a.openClip(r)
		}
	case "openFolder":
		if hasRow && r.Clip.Kind == kind.Path {
			a.openPath(r.Clip.Value, true)
		}
	case "previewFormat":
		a.formatPreview()
	case "copyText":
		if err := a.cmds.Copy(c.Query, ""); err != nil {
			logf("copy", err)
		}
	case "pin":
		if hasRow {
			_, err := a.st.TogglePin(r.Clip.Recorded)
			a.afterEdit("pin", err, true)
		}
	case "delete":
		if hasRow {
			a.deleteClips([]string{r.Clip.Recorded})
		}
	case "deleteKeys":
		a.deleteClips(c.Keys)
	case "undo":
		a.undoDelete()
	case "paste", "pastePlain":
		if hasRow {
			a.pasteRow(r, c.Op == "pastePlain")
		}
	case "pastePreview", "pastePreviewPlain":
		// Not by row: Ctrl+C in the preview re-records the clip and shifts the list.
		if a.preview.Clip.Recorded != "" {
			a.pasteRow(a.preview, c.Op == "pastePreviewPlain")
		}
	case "shown":
		a.notifyShown()
	case "set":
		_ = a.setSetting(c.Key, c.Value)
	case "setService":
		a.setService(c.Value)
	case "pause":
		a.setPaused(c.Value)
	case "close":
		a.dismiss()
	case "shotDone":
		qt.QCoreApplication_Exit()
	}
}

// afterEdit tells the daemon and reloads. With abortOnErr a failed edit logs and stops there.
func (a *app) afterEdit(what string, err error, abortOnErr bool) {
	if err != nil {
		logf(what, err)
		if abortOnErr {
			return
		}
	}
	ipc.Notify(ipc.SocketPath())
	a.reload()
}

func (a *app) openClip(r view.Row) {
	if r.Clip.Kind == kind.Path {
		a.openPath(r.Clip.Value, false)
		return
	}
	a.openURL(r.Clip.Value)
}

func (a *app) formatPreview() {
	if out, changed := preview.Format(a.preview.Clip.Value); changed {
		a.preview.Clip.Value = out
		a.publishPreview("Text formatted")
		return
	}
	a.publishPreview("No formatting applied")
}

func (a *app) pasteRow(r view.Row, plain bool) {
	img := ""
	if r.Clip.FilePath != "null" { // an image has no plain-text form
		img = r.Clip.FilePath
	}
	text := r.Clip.Value
	if plain {
		text = strings.TrimSpace(text)
	}
	if err := a.cmds.Copy(text, img); err != nil {
		logf("copy", err)
		return
	}
	// Unmap first so focus returns to the previous app, then type Ctrl+V off
	// the Qt thread. Non-resident runs quit once it has been delivered.
	a.window.Hide()
	cmds, simulate := a.cmds, a.prefs.EnterToPaste
	a.hidePopup(func() {
		go func() {
			if simulate {
				if err := cmds.SimulatePaste(); err != nil {
					logf("paste", err)
				}
			}
			if !a.resident {
				time.Sleep(100 * time.Millisecond)
				mainthread.Wait(func() { qt.QCoreApplication_Exit() })
			}
		}()
	})
}

func (a *app) setPaused(jsonValue string) {
	var v bool
	if json.Unmarshal([]byte(jsonValue), &v) != nil {
		return
	}
	if err := state.SetPaused(v); err != nil {
		logf("pause", err)
	}
	a.publishSettings()
}
