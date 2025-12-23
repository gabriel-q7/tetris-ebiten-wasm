package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenW = 480
	screenH = 640
)

type Game struct {
	x, y  float64
	vx, vy float64
}

func (g *Game) Update() error {
	// Minimal input + movement just to prove Ebiten runs in both desktop and WASM.
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.x -= 3
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.x += 3
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		g.y -= 3
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		g.y += 3
	}

	// Simple bouncing movement (so something moves even without input)
	g.x += g.vx
	g.y += g.vy
	if g.x < 0 || g.x > screenW-40 {
		g.vx = -g.vx
	}
	if g.y < 0 || g.y > screenH-40 {
		g.vy = -g.vy
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 18, G: 18, B: 22, A: 255})
	ebitenutil.DebugPrint(screen, "Ebiten + WASM skeleton\nArrow keys move the square")
	ebitenutil.DrawRect(screen, g.x, g.y, 40, 40, color.RGBA{R: 80, G: 170, B: 255, A: 255})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenW, screenH
}

func main() {
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Tetris (Ebiten) - Skeleton")

	game := &Game{x: 200, y: 200, vx: 1.2, vy: 0.9}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
