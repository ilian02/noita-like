// Package sim holds the simulation state and rules. It knows nothing about
// rendering or input; it only exposes its contents as a board of colors.
package sim

import (
	"image/color"
	"math/rand"
)

const (
	gravity  = 0.25 // cells per tick added to fall speed each tick
	maxSpeed = 8    // terminal velocity, cells per tick

	liquidSpread = 4    // how many cells a resting liquid can flow sideways per tick
	gasDrift     = 4    // a gas drifts sideways instead of rising 1 tick in gasDrift
	igniteChance = 0.06 // per tick, per burning neighbor, that wood catches fire
	smokeChance  = 0.03 // per tick that a fire puffs smoke into the cell above
	gasFadeTicks = 60   // gases fade out over their last ticks of life

	// While shaking, the world rocks left and right, flipping every
	// sloshPeriod ticks. Liquids surge with it and their surface splashes up;
	// gases get tossed around in every direction.
	sloshPeriod  = 12
	surgeChance  = 0.5  // per tick that a liquid cell surges with the rocking
	splashChance = 0.15 // per tick that a liquid cell with air above jumps up
	splashHeight = 2    // how many cells a splash can jump
	tossChance   = 0.5  // per tick that a gas cell is tossed in a random direction
)

var neighbors = [...][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

type World struct {
	w, h       int
	cells      []Material
	vel        []float32 // downward speed of each cell, in cells per tick
	life       []int32   // ticks left before the cell decays; 0 means forever
	done       []bool    // cell already updated this tick
	shakeTicks int
	tick       int
}

func NewWorld(w, h int) *World {
	return &World{
		w:     w,
		h:     h,
		cells: make([]Material, w*h),
		vel:   make([]float32, w*h),
		life:  make([]int32, w*h),
		done:  make([]bool, w*h),
	}
}

func (w *World) inBounds(x, y int) bool {
	return x >= 0 && x < w.w && y >= 0 && y < w.h
}

func (w *World) get(x, y int) Material {
	return w.cells[y*w.w+x]
}

// set places a fresh m at (x, y), at rest and with a new lifetime. The cell
// is marked done so it doesn't also act in the tick it was created.
func (w *World) set(x, y int, m Material) {
	i := y*w.w + x
	w.cells[i] = m
	w.vel[i] = 0
	w.life[i] = 0
	if l := materials[m].life; l[1] > 0 {
		w.life[i] = int32(randIn(l))
	}
	w.done[i] = true
}

// ignite sets the wood at (x, y) on fire.
func (w *World) ignite(x, y int) {
	w.set(x, y, Fire)
	w.life[y*w.w+x] = int32(randIn(burnLife))
}

// Paint fills a square brush centered on (cx, cy). Scattering materials are
// sprinkled so they pour naturally; others are painted as a solid block.
// Fire only lights empty cells and wood, so it can't erase other materials.
func (w *World) Paint(cx, cy, radius int, m Material) {
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			if !w.inBounds(x, y) {
				continue
			}
			if materials[m].scatter && rand.Intn(3) != 0 {
				continue
			}
			if m == Fire {
				switch w.get(x, y) {
				case Wood:
					w.ignite(x, y)
				case Empty:
					w.set(x, y, Fire)
				}
				continue
			}
			w.set(x, y, m)
		}
	}
}

// Shake agitates the world for the given number of ticks, letting heavier
// powders sink through lighter ones.
func (w *World) Shake(ticks int) {
	w.shakeTicks = max(w.shakeTicks, ticks)
}

func (w *World) Shaking() bool { return w.shakeTicks > 0 }

// rockDir is the direction the world is currently rocking while shaking.
func (w *World) rockDir() int {
	if (w.shakeTicks/sloshPeriod)%2 == 0 {
		return 1
	}
	return -1
}

// Step advances the simulation by one tick.
func (w *World) Step() {
	if w.Shaking() {
		defer func() { w.shakeTicks-- }()
	}
	w.tick++
	clear(w.done)

	// Bottom-up so falling cells move into rows already processed this tick;
	// the done flags stop rising gases and flowing liquids from being moved
	// twice. Alternate the horizontal scan direction to avoid a sideways bias.
	for y := w.h - 1; y >= 0; y-- {
		for k := range w.w {
			x := k
			if w.tick%2 == 0 {
				x = w.w - 1 - k
			}
			i := y*w.w + x
			if w.cells[i] != Empty && !w.done[i] {
				w.update(x, y)
			}
		}
	}
}

func (w *World) update(x, y int) {
	if w.age(x, y) {
		return
	}
	switch materials[w.get(x, y)].kind {
	case powder:
		w.fall(x, y)
	case liquid:
		w.flow(x, y)
	case gas:
		w.rise(x, y)
	case flame:
		w.burn(x, y)
	}
}

// age counts down the cell's life and reports whether it decayed into
// something else this tick.
func (w *World) age(x, y int) bool {
	i := y*w.w + x
	if w.life[i] == 0 {
		return false
	}
	w.life[i]--
	if w.life[i] > 0 {
		return false
	}
	w.set(x, y, decay(w.cells[i]))
	return true
}

// fall moves the cell at (x, y) down by its current speed, one cell at a
// time, sliding diagonally when blocked straight down. It reports whether
// the cell is resting on something.
func (w *World) fall(x, y int) (resting bool) {
	v := min(w.vel[y*w.w+x]+gravity, maxSpeed)

	// Random rounding: a grain at speed 1.3 moves 1 cell 70% of the time and
	// 2 cells 30% of the time. This breaks up falling shapes so they don't
	// move as rigid blocks.
	steps := int(v + rand.Float32())
	if steps == 0 && !w.canEnter(x, y, x, y+1) {
		v = 0 // resting on something: don't build up speed
		resting = true
	}

	for s := range steps {
		dir := randDir()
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
				return false
			}
			if dx != 0 {
				v *= 0.8 // sliding sideways costs some speed
			}
			break
		}
		if !moved {
			v = 0 // landed
			resting = s == 0
			break
		}
	}
	w.vel[y*w.w+x] = v
	return resting
}

// flow lets a liquid fall, and once it rests, spread sideways so it levels
// out instead of piling up.
func (w *World) flow(x, y int) {
	if w.Shaking() && w.slosh(x, y) {
		return
	}
	if !w.fall(x, y) {
		return
	}
	dir := randDir()
	for _, d := range [...]int{dir, -dir} {
		if w.spread(x, y, d) {
			return
		}
	}
}

// spread moves the liquid at (x, y) up to liquidSpread cells in direction d
// through empty cells, and reports whether it moved. It stops over a gap so
// the liquid drops in rather than skipping over holes.
func (w *World) spread(x, y, d int) bool {
	cx := x
	for range liquidSpread {
		if !w.isEmpty(cx+d, y) {
			break
		}
		w.swap(cx, y, cx+d, y)
		cx += d
		if w.canEnter(cx, y, cx, y+1) {
			break
		}
	}
	return cx != x
}

// slosh moves a liquid with the shaking: surface cells splash upward, and
// cells surge sideways in the direction the world is rocking. It reports
// whether the cell moved.
func (w *World) slosh(x, y int) bool {
	dir := w.rockDir()
	if rand.Float32() < splashChance {
		for _, dx := range [...]int{dir, 0} {
			if !w.isEmpty(x+dx, y-1) {
				continue
			}
			w.swap(x, y, x+dx, y-1)
			x, y = x+dx, y-1
			for range splashHeight - 1 {
				if !w.isEmpty(x, y-1) {
					break
				}
				w.swap(x, y, x, y-1)
				y--
			}
			return true
		}
	}
	return rand.Float32() < surgeChance && w.spread(x, y, dir)
}

// rise moves a gas up one cell, mostly straight but sometimes drifting, and
// spreads it sideways when there's a ceiling. Gas bubbles up through liquids.
func (w *World) rise(x, y int) {
	if w.Shaking() && rand.Float32() < tossChance {
		d := neighbors[rand.Intn(len(neighbors))]
		if w.isEmpty(x+d[0], y+d[1]) {
			w.swap(x, y, x+d[0], y+d[1])
			return
		}
	}
	dir := randDir()
	if rand.Intn(gasDrift) != 0 {
		for _, dx := range [...]int{0, dir, -dir} {
			if w.isEmpty(x+dx, y-1) || w.isLiquid(x+dx, y-1) {
				w.swap(x, y, x+dx, y-1)
				return
			}
		}
	}
	if w.isEmpty(x+dir, y) {
		w.swap(x, y, x+dir, y)
	}
}

// burn spreads fire to neighboring wood, boils neighboring water into steam
// (which puts the fire out) and occasionally puffs smoke.
func (w *World) burn(x, y int) {
	for _, d := range neighbors {
		nx, ny := x+d[0], y+d[1]
		if !w.inBounds(nx, ny) {
			continue
		}
		switch w.get(nx, ny) {
		case Wood:
			if rand.Float32() < igniteChance {
				w.ignite(nx, ny)
			}
		case Water:
			w.set(nx, ny, Steam)
			w.set(x, y, Smoke)
			return
		}
	}
	if rand.Float32() < smokeChance && w.isEmpty(x, y-1) {
		w.set(x, y-1, Smoke)
	}
}

// canEnter reports whether the cell at (x, y) may move into (tx, ty): the
// target must be empty or a lighter liquid or gas, or, while shaking, a
// lighter powder.
func (w *World) canEnter(x, y, tx, ty int) bool {
	if !w.inBounds(tx, ty) {
		return false
	}
	t := w.get(tx, ty)
	if t == Empty {
		return true
	}
	src, dst := materials[w.get(x, y)], materials[t]
	if dst.density >= src.density {
		return false
	}
	switch dst.kind {
	case liquid, gas:
		return true
	case powder:
		return w.Shaking()
	}
	return false
}

func (w *World) isEmpty(x, y int) bool {
	return w.inBounds(x, y) && w.get(x, y) == Empty
}

// swap exchanges two cells and marks both as updated. The cell being
// displaced loses its speed.
func (w *World) swap(x, y, tx, ty int) {
	i, j := y*w.w+x, ty*w.w+tx
	w.cells[i], w.cells[j] = w.cells[j], w.cells[i]
	w.life[i], w.life[j] = w.life[j], w.life[i]
	w.vel[j] = w.vel[i]
	w.vel[i] = 0
	w.done[i], w.done[j] = true, true
}

func (w *World) isLiquid(x, y int) bool {
	return w.inBounds(x, y) && materials[w.get(x, y)].kind == liquid
}

func randDir() int {
	if rand.Intn(2) == 0 {
		return -1
	}
	return 1
}

// Size and At make World satisfy view.Board.
func (w *World) Size() (int, int) { return w.w, w.h }

func (w *World) At(x, y int) color.RGBA {
	i := y*w.w + x
	m := w.cells[i]
	switch materials[m].kind {
	case flame:
		// Flicker: each cell picks a new shade every few ticks.
		h := uint(x*73856093 ^ y*19349663 ^ (w.tick/4)*83492791)
		return fireColors[h%uint(len(fireColors))]
	case gas:
		if l := w.life[i]; l < gasFadeTicks {
			return lerp(materials[Empty].color, materials[m].color, float32(l)/gasFadeTicks)
		}
	}
	return materials[m].color
}
