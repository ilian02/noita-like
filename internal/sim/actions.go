package sim

// Action is something a player can do to the world. Actions are plain values:
// a client builds them, and World.Apply carries them out.
//
// The interface's only method is unexported, so the set of actions is closed:
// code outside sim can ask for a Paint or a Shake, but can't define new ways
// to reach into the world's state.
type Action interface {
	apply(w *World)
}

// Paint fills a square brush of the given radius centered on (X, Y), in
// world coordinates.
type Paint struct {
	X, Y, Radius int
	Material     Material
}

// Erase clears a square brush of the given radius centered on (X, Y).
type Erase struct {
	X, Y, Radius int
}

// Shake agitates the world for at least Ticks ticks.
type Shake struct {
	Ticks int
}

// Apply carries out actions in order. Call it before Step, so the actions
// take effect in the coming tick.
func (w *World) Apply(actions ...Action) {
	for _, a := range actions {
		a.apply(w)
	}
}

// Scattering materials are sprinkled so they pour naturally; others are
// painted as a solid block. Fire only lights empty cells and wood, so it
// can't erase other materials.
func (a Paint) apply(w *World) {
	w.eachInBrush(a.X, a.Y, a.Radius, func(x, y int) {
		if materials[a.Material].scatter && w.rng.IntN(3) != 0 {
			return
		}
		if a.Material == Fire {
			switch w.get(x, y) {
			case Wood:
				w.ignite(x, y)
			case Empty:
				w.set(x, y, Fire)
			}
			return
		}
		w.set(x, y, a.Material)
	})
}

func (a Erase) apply(w *World) {
	w.eachInBrush(a.X, a.Y, a.Radius, func(x, y int) { w.set(x, y, Empty) })
}

// While shaking, heavier powders sink through lighter ones, liquids slosh
// and gases get tossed around.
func (a Shake) apply(w *World) {
	w.shakeTicks = max(w.shakeTicks, a.Ticks)
}

// eachInBrush calls f for every in-bounds cell of the square brush.
func (w *World) eachInBrush(cx, cy, radius int, f func(x, y int)) {
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			if w.inBounds(x, y) {
				f(x, y)
			}
		}
	}
}
