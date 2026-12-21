package cursor

// Rect is a screen area in logical pixels.
type Rect struct{ X, Y, W, H int }

// Placement is where the popup card goes inside its screen, and where its notch points.
type Placement struct {
	X, Y   int  // card top-left, relative to the screen
	NotchX int  // notch centre, relative to the card's left edge
	Below  bool // true: card is below the pointer, notch on top edge
}

const (
	notchGap  = 14 // pointer tip to card edge (room for the notch)
	edge      = 8  // keep this far from screen edges
	notchSide = 22 // notch centre stays this far from card corners
)

// Place puts a w×h card near point p (global) on screen s (global geometry).
// It prefers below-right of the pointer and flips/clamps to stay on screen.
// For non-exact sources the card is centred and has no notch target.
func Place(p Point, s Rect, w, h int) Placement {
	if p.Source == Center || s.W == 0 {
		return Placement{X: (s.W - w) / 2, Y: (s.H - h) / 3, NotchX: -1, Below: true}
	}
	lx, ly := p.X-s.X, p.Y-s.Y
	pl := Placement{Below: true}
	pl.Y = ly + notchGap
	if pl.Y+h > s.H-edge && ly-notchGap-h >= edge {
		pl.Below = false
		pl.Y = ly - notchGap - h
	}
	pl.Y = clamp(pl.Y, edge, s.H-h-edge)

	pl.X = clamp(lx-notchSide, edge, s.W-w-edge)
	pl.NotchX = clamp(lx-pl.X, notchSide, w-notchSide)
	if p.Source != Exact {
		pl.NotchX = -1
	}
	return pl
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
