// Package sim holds the simulation state and rules. It knows nothing about
// rendering or input; it only exposes its contents as a board of colors.
package sim

import (
	"image/color"
	"math/rand"
)

type Material uint8

const (
	Empty Material = iota
	Sand
	Stone
)

type materialInfo struct {
	color   color.RGBA
	density int  // while shaking, heavier materials sink below lighter ones
	scatter bool // painted as loose grains rather than a solid block
}

var materials = [...]materialInfo{
	Empty: {color: color.RGBA{0x10, 0x10, 0x18, 0xff}, density: 0},
	Sand:  {color: color.RGBA{0xe0, 0xc0, 0x70, 0xff}, density: 1, scatter: true},
	Stone: {color: color.RGBA{0x70, 0x70, 0x78, 0xff}, density: 2},
}

const (
	gravity  = 0.25 // cells per tick added to fall speed each tick
	maxSpeed = 8    // terminal velocity, cells per tick
)

type World struct {
	w, h       int
	cells      []Material
	vel        []float32 // downward speed of each cell, in cells per tick
	shakeTicks int
	tick       int
}

func NewWorld(w, h int) *World {
	return &World{
		w:     w,
		h:     h,
		cells: make([]Material, w*h),
		vel:   make([]float32, w*h),
	}
}

func (w *World) inBounds(x, y int) bool {
	return x >= 0 && x < w.w && y >= 0 && y < w.h
}

func (w *World) get(x, y int) Material {
	return w.cells[y*w.w+x]
}

func (w *World) set(x, y int, m Material) {
	i := y*w.w + x
	w.cells[i] = m
	w.vel[i] = 0
}

// Paint fills a square brush centered on (cx, cy). Scattering materials are
// sprinkled so they pour naturally; others are painted as a solid block.
func (w *World) Paint(cx, cy, radius int, m Material) {
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			if !w.inBounds(x, y) {
				continue
			}
			if materials[m].scatter && rand.Intn(3) != 0 {
				continue
			}
			w.set(x, y, m)
		}
	}
}

// Shake agitates the world for the given number of ticks, letting heavier
// materials sink through lighter ones.
func (w *World) Shake(ticks int) {
	w.shakeTicks = max(w.shakeTicks, ticks)
}

func (w *World) Shaking() bool { return w.shakeTicks > 0 }

// Step advances the simulation by one tick.
func (w *World) Step() {
	if w.Shaking() {
		defer func() { w.shakeTicks-- }()
	}
	w.tick++

	// Bottom-up so a cell only ever moves into rows already processed this
	// tick. Alternate the horizontal scan direction to avoid a sideways bias.
	for y := w.h - 2; y >= 0; y-- {
		for k := range w.w {
			x := k
			if w.tick%2 == 0 {
				x = w.w - 1 - k
			}
			if w.get(x, y) != Empty {
				w.fall(x, y)
			}
		}
	}
}

// fall moves the cell at (x, y) down by its current speed, one cell at a
// time, sliding diagonally when blocked straight down.
func (w *World) fall(x, y int) {
	v := min(w.vel[y*w.w+x]+gravity, maxSpeed)

	// Random rounding: a grain at speed 1.3 moves 1 cell 70% of the time and
	// 2 cells 30% of the time. This breaks up falling shapes so they don't
	// move as rigid blocks.
	steps := int(v + rand.Float32())
	if steps == 0 && !w.canEnter(x, y, x, y+1) {
		v = 0 // resting on something: don't build up speed
	}

	for range steps {
		dir := 1
		if rand.Intn(2) == 0 {
			dir = -1
		}
		moved := false
		for _, dx := range [...]int{0, dir, -dir} {
			if !w.canEnter(x, y, x+dx, y+1) {
				continue
			}
			sinking := w.get(x+dx, y+1) != Empty
			w.swap(x, y, x+dx, y+1)
			x, y = x+dx, y+1
			moved = true
			if sinking {
				// Pushing through a lighter material: sink slowly, one
				// cell per tick, instead of accelerating.
				v = min(v, 1)
				w.vel[y*w.w+x] = v
				return
			}
			if dx != 0 {
				v *= 0.8 // sliding sideways costs some speed
			}
			break
		}
		if !moved {
			v = 0 // landed
			break
		}
	}
	w.vel[y*w.w+x] = v
}

// canEnter reports whether the cell at (x, y) may move into (tx, ty): the
// target must be empty, or, while shaking, any lighter material.
func (w *World) canEnter(x, y, tx, ty int) bool {
	if !w.inBounds(tx, ty) {
		return false
	}
	t := w.get(tx, ty)
	if t == Empty {
		return true
	}
	return w.Shaking() && materials[t].density < materials[w.get(x, y)].density
}

// swap exchanges two cells. The cell being displaced loses its speed.
func (w *World) swap(x, y, tx, ty int) {
	i, j := y*w.w+x, ty*w.w+tx
	w.cells[i], w.cells[j] = w.cells[j], w.cells[i]
	w.vel[j] = w.vel[i]
	w.vel[i] = 0
}

// Size and At make World satisfy view.Board.
func (w *World) Size() (int, int) { return w.w, w.h }

func (w *World) At(x, y int) color.RGBA {
	return materials[w.get(x, y)].color
}
