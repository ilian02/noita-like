// Package view draws a board of pixels to the screen. It knows nothing about
// the simulation; anything that implements Board can be drawn.
package view

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Board is a grid of colored pixels.
type Board interface {
	Size() (w, h int)
	At(x, y int) color.RGBA
}

type Renderer struct {
	// OffsetX and OffsetY shift the drawn board, e.g. for screen shake.
	OffsetX, OffsetY int

	pixels []byte
	img    *ebiten.Image
}

func NewRenderer() *Renderer {
	return &Renderer{}
}

// Draw writes the board onto screen, one board pixel per screen pixel.
func (r *Renderer) Draw(screen *ebiten.Image, b Board) {
	w, h := b.Size()
	if r.img == nil || r.img.Bounds().Dx() != w || r.img.Bounds().Dy() != h {
		r.pixels = make([]byte, w*h*4)
		r.img = ebiten.NewImage(w, h)
	}
	i := 0
	for y := range h {
		for x := range w {
			c := b.At(x, y)
			r.pixels[i], r.pixels[i+1], r.pixels[i+2], r.pixels[i+3] = c.R, c.G, c.B, c.A
			i += 4
		}
	}
	r.img.WritePixels(r.pixels)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(r.OffsetX), float64(r.OffsetY))
	screen.DrawImage(r.img, op)
}
