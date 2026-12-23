package view

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	panelColor    = color.RGBA{0x1c, 0x1c, 0x26, 0xff}
	outlineColor  = color.RGBA{0x40, 0x40, 0x50, 0xff}
	selectedColor = color.RGBA{0xff, 0xff, 0xff, 0xff}
)

// Palette is a vertical column of color swatches drawn in a side panel. It
// knows nothing about what the swatches stand for and keeps no selection of
// its own; it only draws them and reports which one is at a position.
type Palette struct {
	Width  int // panel width; swatches are centered in it
	Swatch int // swatch side length
	Gap    int // space between swatches
	Colors []color.RGBA
}

func (p *Palette) swatchPos(i int) (x, y int) {
	return (p.Width - p.Swatch) / 2, p.Gap + i*(p.Swatch+p.Gap)
}

// Hit returns the index of the swatch under (mx, my), if any.
func (p *Palette) Hit(mx, my int) (int, bool) {
	for i := range p.Colors {
		x, y := p.swatchPos(i)
		if mx >= x && mx < x+p.Swatch && my >= y && my < y+p.Swatch {
			return i, true
		}
	}
	return 0, false
}

// Draw paints the panel background and swatches, outlining the selected one.
func (p *Palette) Draw(screen *ebiten.Image, selected int) {
	h := screen.Bounds().Dy()
	vector.FillRect(screen, 0, 0, float32(p.Width), float32(h), panelColor, false)
	for i, c := range p.Colors {
		x, y := p.swatchPos(i)
		fx, fy, s := float32(x), float32(y), float32(p.Swatch)
		vector.FillRect(screen, fx, fy, s, s, c, false)
		outline := outlineColor
		if i == selected {
			outline = selectedColor
		}
		// The stroke is centered on the path, so a path half a pixel outside
		// the swatch gives a crisp one-pixel border around it.
		vector.StrokeRect(screen, fx-0.5, fy-0.5, s+1, s+1, 1, outline, false)
	}
}
