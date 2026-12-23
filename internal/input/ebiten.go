package input

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Ebiten reads the mouse and keyboard through Ebitengine. It's the only part
// of the input layer that knows about Ebitengine.
type Ebiten struct{}

func (Ebiten) Read() Frame {
	x, y := ebiten.CursorPosition()
	f := Frame{
		X:     x,
		Y:     y,
		Left:  ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		Right: ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight),
		Click: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Shake: inpututil.IsKeyJustPressed(ebiten.KeySpace),
	}
	for n := 1; n <= 9; n++ {
		if inpututil.IsKeyJustPressed(ebiten.Key0 + ebiten.Key(n)) {
			f.Number = n
		}
	}
	return f
}
