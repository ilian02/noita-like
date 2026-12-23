package main

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"noita-like/internal/sim"
	"noita-like/internal/view"
)

const (
	worldW     = 320
	worldH     = 180
	scale      = 4
	shakeTicks = 90 // 1.5s at 60 TPS
)

var materialNames = map[sim.Material]string{
	sim.Sand:  "sand",
	sim.Stone: "stone",
}

// Game wires input, simulation and rendering together for Ebitengine.
type Game struct {
	world    *sim.World
	renderer *view.Renderer
	brush    sim.Material
}

func (g *Game) Update() error {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.Key1):
		g.brush = sim.Sand
	case inpututil.IsKeyJustPressed(ebiten.Key2):
		g.brush = sim.Stone
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.world.Shake(shakeTicks)
	}

	mx, my := ebiten.CursorPosition()
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.world.Paint(mx, my, 3, g.brush)
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		g.world.Paint(mx, my, 3, sim.Empty)
	}

	g.world.Step()

	if g.world.Shaking() {
		g.renderer.OffsetX, g.renderer.OffsetY = rand.Intn(5)-2, rand.Intn(5)-2
	} else {
		g.renderer.OffsetX, g.renderer.OffsetY = 0, 0
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Draw(screen, g.world)
	ebitenutil.DebugPrint(screen, fmt.Sprintf(
		"LMB paint  RMB erase  1 sand  2 stone  Space shake\nBrush: %s", materialNames[g.brush]))
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.world.Size()
}

func main() {
	ebiten.SetWindowSize(worldW*scale, worldH*scale)
	ebiten.SetWindowTitle("noita-like")
	g := &Game{
		world:    sim.NewWorld(worldW, worldH),
		renderer: view.NewRenderer(),
		brush:    sim.Sand,
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
