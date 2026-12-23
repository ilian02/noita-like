package sim

import (
	"reflect"
	"testing"
)

// testSeed fixes the worlds' randomness, so every run of a test plays out
// the same way.
const testSeed = 1

func TestStoneFallsWithoutShake(t *testing.T) {
	w := NewWorld(10, 10, testSeed)
	w.set(5, 2, Stone)
	for range 60 {
		w.Step()
	}
	if w.get(5, 9) != Stone {
		t.Fatal("stone should fall to the floor")
	}
}

func TestStoneRestsOnSandWithoutShake(t *testing.T) {
	w := NewWorld(10, 10, testSeed)
	for x := range 10 {
		w.set(x, 9, Sand)
	}
	w.set(5, 2, Stone)
	for range 60 {
		w.Step()
	}
	if w.get(5, 8) != Stone || w.get(5, 9) != Sand {
		t.Fatal("stone should land on sand, not sink into it")
	}
}

func TestShakeSinksStoneBelowSand(t *testing.T) {
	const W, H = 20, 20
	w := NewWorld(W, H, testSeed)
	// Bottom half sand, a stone layer resting on top of it.
	for y := H / 2; y < H; y++ {
		for x := range W {
			w.set(x, y, Sand)
		}
	}
	for x := range W {
		w.set(x, H/2-1, Stone)
	}

	w.Apply(Shake{Ticks: 200})
	for w.Shaking() {
		w.Step()
	}

	// Every stone must be below every sand grain in its column.
	for x := range W {
		seenStone := false
		for y := range H {
			switch w.get(x, y) {
			case Stone:
				seenStone = true
			case Sand:
				if seenStone {
					t.Fatalf("sand above stone in column %d at y=%d", x, y)
				}
			}
		}
	}
}

func count(w *World, m Material) int {
	n := 0
	for _, c := range w.cells {
		if c == m {
			n++
		}
	}
	return n
}

func TestWaterSpreadsAcrossFloor(t *testing.T) {
	const W, H = 30, 20
	w := NewWorld(W, H, testSeed)
	for y := range 10 {
		w.set(15, y, Water)
	}
	for range 300 {
		w.Step()
	}
	if count(w, Water) != 10 {
		t.Fatalf("water should be conserved, got %d cells", count(w, Water))
	}
	for x := range W {
		for y := range H - 1 {
			if w.get(x, y) == Water {
				t.Fatalf("water should level out to one row, found some at (%d,%d)", x, y)
			}
		}
	}
}

func TestSandSinksThroughWater(t *testing.T) {
	w := NewWorld(5, 10, testSeed)
	for y := 5; y < 10; y++ {
		for x := range 5 {
			w.set(x, y, Water)
		}
	}
	w.set(2, 0, Sand)
	for range 200 {
		w.Step()
	}
	for x := range 5 {
		if w.get(x, 9) == Sand {
			return
		}
	}
	t.Fatal("sand should sink to the bottom of the water")
}

func TestFireBurnsWoodIntoSmoke(t *testing.T) {
	const W, H = 20, 30
	w := NewWorld(W, H, testSeed)
	for x := range W {
		w.set(x, H-1, Wood)
	}
	w.ignite(10, H-1)

	sawSmoke := false
	for range 3000 {
		w.Step()
		sawSmoke = sawSmoke || count(w, Smoke) > 0
	}
	if count(w, Wood) != 0 {
		t.Fatalf("fire should spread along the plank, %d wood left", count(w, Wood))
	}
	if !sawSmoke {
		t.Fatal("burning wood should give off smoke")
	}
}

func TestFireBoilsWaterIntoRisingSteam(t *testing.T) {
	const W, H = 10, 40
	w := NewWorld(W, H, testSeed)
	for x := range W {
		w.set(x, H-1, Water) // a full row, so it can't flow away
	}
	w.set(5, H-2, Fire)
	w.Step()
	if w.get(5, H-1) != Steam {
		t.Fatal("fire should turn touching water into steam")
	}
	if count(w, Steam) != 1 {
		t.Fatalf("expected one steam cell, got %d", count(w, Steam))
	}
	for range 20 {
		w.Step()
	}
	for y := H - 10; y < H; y++ {
		for x := range W {
			if w.get(x, y) == Steam {
				t.Fatalf("steam should float up, still at (%d,%d)", x, y)
			}
		}
	}
}

func TestSmokeRisesAndFades(t *testing.T) {
	w := NewWorld(10, 30, testSeed)
	w.set(5, 29, Smoke)
	for range 10 {
		w.Step()
	}
	if w.get(5, 29) == Smoke {
		t.Fatal("smoke should rise")
	}
	for range 300 {
		w.Step()
	}
	if count(w, Smoke) != 0 {
		t.Fatal("smoke should fade away")
	}
}

func TestShakeSloshesWaterThenItSettles(t *testing.T) {
	const W, H = 40, 30
	w := NewWorld(W, H, testSeed)
	for y := H - 3; y < H; y++ {
		for x := range W {
			w.set(x, y, Water)
		}
	}
	surface := func() int { // highest row holding water
		for y := range H {
			for x := range W {
				if w.get(x, y) == Water {
					return y
				}
			}
		}
		return H
	}

	w.Apply(Shake{Ticks: 120})
	highest := H
	for w.Shaking() {
		w.Step()
		highest = min(highest, surface())
	}
	if highest >= H-3 {
		t.Fatal("shaking should splash water above its resting level")
	}

	for range 600 {
		w.Step()
	}
	if count(w, Water) != 3*W {
		t.Fatalf("water should be conserved, got %d of %d", count(w, Water), 3*W)
	}
	if surface() != H-3 {
		t.Fatalf("water should settle back to a flat surface, top at y=%d", surface())
	}
}

// run plays a scripted session that exercises every material and the shake,
// and returns the world afterward.
func run(seed uint64) *World {
	w := NewWorld(60, 40, seed)
	script := map[int][]Action{
		0:   {Paint{X: 30, Y: 35, Radius: 20, Material: Wood}},
		5:   {Paint{X: 15, Y: 5, Radius: 4, Material: Sand}},
		10:  {Paint{X: 45, Y: 5, Radius: 4, Material: Water}},
		40:  {Paint{X: 30, Y: 20, Radius: 3, Material: Fire}},
		80:  {Shake{Ticks: 60}, Paint{X: 10, Y: 2, Radius: 2, Material: Stone}},
		150: {Erase{X: 30, Y: 30, Radius: 5}},
	}
	for tick := range 300 {
		w.Apply(script[tick]...)
		w.Step()
	}
	return w
}

func sameState(a, b *World) bool {
	return reflect.DeepEqual(a.cells, b.cells) &&
		reflect.DeepEqual(a.life, b.life) &&
		reflect.DeepEqual(a.vel, b.vel)
}

func TestSameSeedReplaysExactly(t *testing.T) {
	if !sameState(run(42), run(42)) {
		t.Fatal("two worlds with the same seed and actions should end up identical")
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	if sameState(run(1), run(2)) {
		t.Fatal("the seed should affect how the world evolves")
	}
}
