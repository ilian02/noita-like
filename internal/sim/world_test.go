package sim

import "testing"

func TestStoneFallsWithoutShake(t *testing.T) {
	w := NewWorld(10, 10)
	w.set(5, 2, Stone)
	for range 60 {
		w.Step()
	}
	if w.get(5, 9) != Stone {
		t.Fatal("stone should fall to the floor")
	}
}

func TestStoneRestsOnSandWithoutShake(t *testing.T) {
	w := NewWorld(10, 10)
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
	w := NewWorld(W, H)
	// Bottom half sand, a stone layer resting on top of it.
	for y := H / 2; y < H; y++ {
		for x := range W {
			w.set(x, y, Sand)
		}
	}
	for x := range W {
		w.set(x, H/2-1, Stone)
	}

	w.Shake(200)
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
