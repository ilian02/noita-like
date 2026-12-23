package input

import (
	"reflect"
	"testing"

	"noita-like/internal/sim"
)

// fakePanel has one swatch per brush, each 10 pixels tall, stacked from y=0.
type fakePanel struct{ n int }

func (p fakePanel) Hit(x, y int) (int, bool) {
	if i := y / 10; i < p.n {
		return i, true
	}
	return 0, false
}

func newController() *Controller {
	brushes := []sim.Material{sim.Sand, sim.Water}
	return &Controller{
		Brushes:    brushes,
		Panel:      fakePanel{len(brushes)},
		PanelW:     20,
		BrushSize:  3,
		ShakeTicks: 90,
	}
}

func TestLeftDragPaintsInWorldCoordinates(t *testing.T) {
	c := newController()
	got := c.Update(Frame{X: 25, Y: 7, Left: true})
	want := []sim.Action{sim.Paint{X: 5, Y: 7, Radius: 3, Material: sim.Sand}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRightDragErases(t *testing.T) {
	c := newController()
	got := c.Update(Frame{X: 30, Y: 4, Right: true})
	want := []sim.Action{sim.Erase{X: 10, Y: 4, Radius: 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestClickingSwatchSelectsBrushWithoutPainting(t *testing.T) {
	c := newController()
	if got := c.Update(Frame{X: 5, Y: 15, Left: true, Click: true}); len(got) != 0 {
		t.Fatalf("clicking the panel shouldn't paint, got %v", got)
	}
	if c.Selected != 1 {
		t.Fatalf("selected = %d, want 1", c.Selected)
	}
}

func TestNumberKeySelectsBrush(t *testing.T) {
	c := newController()
	c.Update(Frame{Number: 2})
	if c.Selected != 1 {
		t.Fatalf("selected = %d, want 1", c.Selected)
	}
	c.Update(Frame{Number: 9}) // no ninth brush: ignored
	if c.Selected != 1 {
		t.Fatalf("selected = %d after out-of-range key, want 1", c.Selected)
	}
}

func TestShakeKey(t *testing.T) {
	c := newController()
	got := c.Update(Frame{Shake: true})
	want := []sim.Action{sim.Shake{Ticks: 90}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
