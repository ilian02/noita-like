// Package input turns the player's raw input into simulation actions. It
// owns the control scheme (which button paints, which key shakes) and the
// player's choices (the selected brush), but never touches the world itself:
// its only output is a list of sim.Actions.
package input

import "noita-like/internal/sim"

// Frame is a snapshot of the player's input devices for one tick, in screen
// coordinates. It's plain data, so controls can be tested without a window.
type Frame struct {
	X, Y        int  // cursor position
	Left, Right bool // mouse buttons held down
	Click       bool // left button went down this tick
	Number      int  // number key 1-9 pressed this tick, 0 if none
	Shake       bool // shake key pressed this tick
}

// Source reads the input devices once per tick.
type Source interface {
	Read() Frame
}

// Picker finds which brush swatch, if any, is at a screen position.
type Picker interface {
	Hit(x, y int) (int, bool)
}

// Controller maps frames to actions. The screen is a panel of brush swatches
// PanelW pixels wide, with the world to its right.
type Controller struct {
	Brushes    []sim.Material
	Selected   int // index into Brushes
	Panel      Picker
	PanelW     int
	BrushSize  int
	ShakeTicks int
}

// Update applies f to the controller's own state (the selected brush) and
// returns the actions the player asked for this tick.
func (c *Controller) Update(f Frame) []sim.Action {
	var actions []sim.Action

	if f.Number >= 1 && f.Number <= len(c.Brushes) {
		c.Selected = f.Number - 1
	}
	if f.Shake {
		actions = append(actions, sim.Shake{Ticks: c.ShakeTicks})
	}

	if f.X < c.PanelW {
		if f.Click {
			if i, ok := c.Panel.Hit(f.X, f.Y); ok {
				c.Selected = i
			}
		}
		return actions
	}

	wx, wy := f.X-c.PanelW, f.Y // screen to world coordinates
	switch {
	case f.Left:
		actions = append(actions, sim.Paint{X: wx, Y: wy, Radius: c.BrushSize, Material: c.Brushes[c.Selected]})
	case f.Right:
		actions = append(actions, sim.Erase{X: wx, Y: wy, Radius: c.BrushSize})
	}
	return actions
}
