package sim

import "image/color"

type Material uint8

const (
	Empty Material = iota
	Sand
	Stone
	Wood
	Fire
	Water
	Steam
	Smoke
)

// kind decides how a material moves each tick.
type kind uint8

const (
	static kind = iota // never moves on its own (wood)
	powder             // falls and piles up (sand, stone)
	liquid             // falls, then spreads sideways (water)
	gas                // rises, drifts sideways under a ceiling (steam, smoke)
	flame              // stays put, burns its neighbors, then dies out (fire)
)

type materialInfo struct {
	color   color.RGBA
	kind    kind
	density int  // heavier materials sink through lighter liquids and gases
	scatter bool // painted as loose grains rather than a solid block
	// life is the range of ticks the material lasts before it decays (see
	// decay). The zero value means it lasts forever.
	life [2]int
}

var materials = [...]materialInfo{
	Empty: {color: color.RGBA{0x10, 0x10, 0x18, 0xff}},
	Sand:  {color: color.RGBA{0xe0, 0xc0, 0x70, 0xff}, kind: powder, density: 2, scatter: true},
	Stone: {color: color.RGBA{0x70, 0x70, 0x78, 0xff}, kind: powder, density: 3},
	Wood:  {color: color.RGBA{0x6b, 0x45, 0x22, 0xff}, kind: static, density: 10},
	Fire:  {kind: flame, scatter: true, life: [2]int{20, 50}}, // color flickers, see At
	Water: {color: color.RGBA{0x30, 0x60, 0xd0, 0xff}, kind: liquid, density: 1},
	Steam: {color: color.RGBA{0xc8, 0xd0, 0xe0, 0xff}, kind: gas, density: -1, life: [2]int{120, 300}},
	Smoke: {color: color.RGBA{0x58, 0x58, 0x5e, 0xff}, kind: gas, density: -2, life: [2]int{60, 180}},
}

// burnLife is how long fire lasts once it has caught on wood: much longer
// than a stray spark, so a burning plank glows for a while.
var burnLife = [2]int{120, 240}

var fireColors = [...]color.RGBA{
	{0xff, 0xd0, 0x40, 0xff},
	{0xff, 0x90, 0x20, 0xff},
	{0xe0, 0x40, 0x10, 0xff},
}

// ColorOf returns a representative color for m, e.g. for a UI swatch.
func ColorOf(m Material) color.RGBA {
	if m == Fire {
		return fireColors[1]
	}
	return materials[m].color
}

func (w *World) randIn(r [2]int) int {
	return r[0] + w.rng.IntN(r[1]-r[0]+1)
}

// decay says what a material turns into when its life runs out.
func (w *World) decay(m Material) Material {
	switch m {
	case Fire:
		if w.rng.IntN(3) == 0 {
			return Smoke
		}
	case Steam:
		if w.rng.IntN(5) < 2 {
			return Water // condenses and rains back down
		}
	}
	return Empty
}

// lerp blends a toward b; t=0 gives a, t=1 gives b.
func lerp(a, b color.RGBA, t float32) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}
