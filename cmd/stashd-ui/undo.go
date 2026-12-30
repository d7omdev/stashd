package main

import (
	"time"

	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/d7omdev/stashd/internal/store"
)

const undoFor = 8 * time.Second

// deleteClips deletes now and offers undo for a while. Deleting again meanwhile
// adds to the same undo and restarts the time.
func (a *app) deleteClips(recorded []string) {
	gone, err := a.st.Take(recorded)
	a.setUndo(append(a.undo, gone...))
	a.afterEdit("delete", err, false)
}

func (a *app) undoDelete() {
	if len(a.undo) == 0 {
		return
	}
	err := a.st.PutBack(a.undo)
	if err == nil {
		a.setUndo(nil)
	}
	a.afterEdit("undo", err, false)
}

func (a *app) setUndo(d []store.Deleted) {
	a.undo = d
	a.setProp("appUndoCount", len(d))
	if a.undoTimer != nil {
		a.undoTimer.Stop()
		a.undoTimer = nil
	}
	if len(d) == 0 {
		return
	}
	var t *time.Timer
	t = time.AfterFunc(undoFor, func() {
		mainthread.Wait(func() {
			if a.undoTimer == t { // else another delete or an undo came first
				a.setUndo(nil)
			}
		})
	})
	a.undoTimer = t
}
