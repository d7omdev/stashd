package main

import (
	"fmt"
	"os"
	"time"

	qt "github.com/mappu/miqt/qt6"

	"github.com/d7omdev/stashd/internal/view"
)

// Roles exposed to QML (Qt.UserRole = 0x0100; start above it).
const (
	roleValue = 0x0101 + iota
	roleTitle
	roleMeta
	roleKind
	roleGroup
	rolePinned
	roleRTL
	roleNumber
	roleImageURL
	roleRecorded
)

var roleNames = map[int][]byte{
	roleValue: []byte("value"), roleTitle: []byte("title"), roleMeta: []byte("meta"), roleKind: []byte("kind"),
	roleGroup: []byte("group"), rolePinned: []byte("pinned"), roleRTL: []byte("rtl"), roleNumber: []byte("number"),
	roleImageURL: []byte("imageUrl"), roleRecorded: []byte("recorded"),
}

func (a *app) data(idx *qt.QModelIndex, role int) *qt.QVariant {
	r := idx.Row()
	if !idx.IsValid() || r < 0 || r >= len(a.rows) {
		return qt.NewQVariant()
	}
	row := a.rows[r]
	switch role {
	case roleValue:
		return qt.NewQVariant14(row.Clip.Value)
	case roleTitle:
		return qt.NewQVariant14(row.Title)
	case roleMeta:
		return qt.NewQVariant14(row.Meta)
	case roleKind:
		return qt.NewQVariant14(string(row.Clip.Kind))
	case roleGroup:
		return qt.NewQVariant14(row.Group)
	case rolePinned:
		return qt.NewQVariant8(row.Clip.Pinned)
	case roleRTL:
		return qt.NewQVariant8(row.RTL)
	case roleNumber:
		return qt.NewQVariant4(row.Number)
	case roleImageURL:
		return qt.NewQVariant14(row.ImageURL)
	case roleRecorded:
		return qt.NewQVariant14(row.Clip.Recorded)
	}
	return qt.NewQVariant()
}

// reload re-reads clips and resets the model. Must run on the Qt thread.
func (a *app) reload() {
	clips, err := a.st.List(0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: list:", err)
		return
	}
	a.clips = clips
	a.rebuild()
}

// rebuild re-filters the cached clips (no disk read) and resets the model.
func (a *app) rebuild() {
	clips := a.clips
	a.model.BeginResetModel()
	a.rows = view.Build(clips, a.filter, time.Now())
	a.setProp("appKind", a.filter.Kind)
	a.model.EndResetModel()
	counts := map[string]qt.QVariant{}
	n := map[string]int{}
	for _, r := range a.rows {
		n[r.Group]++
	}
	for g, c := range n {
		counts[g] = *qt.NewQVariant4(c)
	}
	a.ctx.SetContextProperty2("groupCounts", qt.NewQVariant20(counts))
	a.ctx.SetContextProperty2("clipCount", qt.NewQVariant4(len(clips)))
}
