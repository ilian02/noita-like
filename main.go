package main

import (
	"image/color"
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"noita-like/internal/input"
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

// Game wires the layers together for Ebitengine: input devices produce a
// frame, the controller turns it into actions, and the world applies them.
type Game struct {
	source     input.Source
	controller *input.Controller
	world      *sim.World
	renderer   *view.Renderer
	palette    *view.Palette
}

func (g *Game) Update() error {
	g.world.Apply(g.controller.Update(g.source.Read())...)
	g.world.Step()

	g.renderer.OffsetX, g.renderer.OffsetY = panelW, 0
	if g.world.Shaking() {
		g.renderer.OffsetX += rand.IntN(5) - 2
		g.renderer.OffsetY += rand.IntN(5) - 2
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Draw(screen, g.world)
	// After the world, so shaking can't cover the panel.
	g.palette.Draw(screen, g.controller.Selected)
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
	palette := &view.Palette{Width: panelW, Swatch: 12, Gap: 6, Colors: colors}

	g := &Game{
		source: input.Ebiten{},
		controller: &input.Controller{
			Brushes:    brushes,
			Panel:      palette,
			PanelW:     panelW,
			BrushSize:  brushSize,
			ShakeTicks: shakeTicks,
		},
		world:    sim.NewWorld(worldW, worldH, rand.Uint64()), // a different world every run
		renderer: view.NewRenderer(),
		palette:  palette,
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
