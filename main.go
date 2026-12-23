package main

import (
	"image/color"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"noita-like/internal/sim"
	"noita-like/internal/view"
)

const (
	worldW     = 320
	worldH     = 180
	panelW     = 20 // side panel with the material swatches, left of the world
	scale      = 4
	brushSize  = 3
	shakeTicks = 90 // 1.5s at 60 TPS
)

// brushes lists the paintable materials in panel order. Number keys 1..n
// select them too.
var brushes = []sim.Material{sim.Sand, sim.Stone, sim.Wood, sim.Fire, sim.Water}

// Game wires input, simulation and rendering together for Ebitengine.
type Game struct {
	world    *sim.World
	renderer *view.Renderer
	palette  *view.Palette // palette.Selected indexes brushes
}

func (g *Game) Update() error {
	for i := range brushes {
		if inpututil.IsKeyJustPressed(ebiten.Key1 + ebiten.Key(i)) {
			g.palette.Selected = i
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.world.Shake(shakeTicks)
	}

	mx, my := ebiten.CursorPosition()
	if mx < panelW {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			if i, ok := g.palette.Hit(mx, my); ok {
				g.palette.Selected = i
			}
		}
	} else {
		wx := mx - panelW // screen to world coordinates
		switch {
		case ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft):
			g.world.Paint(wx, my, brushSize, brushes[g.palette.Selected])
		case ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight):
			g.world.Paint(wx, my, brushSize, sim.Empty)
		}
	}

	g.world.Step()

	g.renderer.OffsetX, g.renderer.OffsetY = panelW, 0
	if g.world.Shaking() {
		g.renderer.OffsetX += rand.Intn(5) - 2
		g.renderer.OffsetY += rand.Intn(5) - 2
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Draw(screen, g.world)
	g.palette.Draw(screen) // after the world, so shaking can't cover the panel
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	w, h := g.world.Size()
	return panelW + w, h
}

func main() {
	ebiten.SetWindowSize((panelW+worldW)*scale, worldH*scale)
	ebiten.SetWindowTitle("noita-like")

	colors := make([]color.RGBA, len(brushes))
	for i, m := range brushes {
		colors[i] = sim.ColorOf(m)
	}
	g := &Game{
		world:    sim.NewWorld(worldW, worldH),
		renderer: view.NewRenderer(),
		palette:  &view.Palette{Width: panelW, Swatch: 12, Gap: 6, Colors: colors},
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
