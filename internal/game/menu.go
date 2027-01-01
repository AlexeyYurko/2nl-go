package game

import (
	"2nline/internal/assets"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	splashDuration = 2.5
	optionsText    = "Options"
)

var menuBackgroundColor = color.NRGBA{16, 20, 30, 255}

func wrapSelection(current, count, delta int) int {
	if count <= 0 {
		return 0
	}
	return (current + delta + count) % count
}

func menuNavigationDelta() int {
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		return -1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		return 1
	}
	return 0
}

func menuAdjustmentDirection() int {
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
		return -1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		return 1
	}
	return 0
}

func menuActivated() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
}

func (g *Game) updateSplash() {
	g.splashTime += updateStep
	if g.splashTime >= splashDuration || menuActivated() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.state = stateMenu
	}
}

func (g *Game) updateMainMenu() error {
	if demoInputPressed() {
		g.resetMenuIdle()
	} else if g.updateMenuIdle() {
		g.startDemo()
		return nil
	}
	g.menuSelection = wrapSelection(g.menuSelection, 4, menuNavigationDelta())
	if !menuActivated() {
		return nil
	}
	switch g.menuSelection {
	case 0:
		g.startNewGame()
	case 1:
		g.state = stateScores
	case 2:
		g.optionsReturnState = stateMenu
		g.optionsSelection = 0
		g.state = stateOptions
	case 3:
		return ebiten.Termination
	default:
		// Invalid selections are ignored until navigation fixes them.
	}
	return nil
}

func (g *Game) updateScores() {
	if menuActivated() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.menuSelection = 1
		g.state = stateMenu
	}
}

func (g *Game) updateOptions() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.closeOptions()
		return nil
	}
	g.optionsSelection = wrapSelection(g.optionsSelection, 5, menuNavigationDelta())
	direction := menuAdjustmentDirection()
	activated := menuActivated()
	switch g.optionsSelection {
	case 0:
		if direction != 0 {
			g.adjustVolume(0.1 * float64(direction))
		}
	case 1:
		if direction != 0 || activated {
			g.toggleTileLabels()
		}
	case 2:
		if direction != 0 || activated {
			g.toggleFullscreen()
		}
	case 3:
		if activated {
			g.controlsSelection = 0
			g.rebinding = false
			g.controlsMessage = "Select an action and press Enter"
			g.state = stateControls
		}
	case 4:
		if activated {
			g.closeOptions()
		}
	default:
		// Invalid selections have no action.
	}
	return nil
}

func (g *Game) closeOptions() {
	g.state = g.optionsReturnState
}

func (g *Game) updatePauseMenu() error {
	if inpututil.IsKeyJustPressed(g.bindings.key(controlPause)) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.state = statePlaying
		return nil
	}
	g.menuSelection = wrapSelection(g.menuSelection, 3, menuNavigationDelta())
	if !menuActivated() {
		return nil
	}
	switch g.menuSelection {
	case 0:
		g.state = statePlaying
	case 1:
		g.optionsReturnState = statePaused
		g.optionsSelection = 0
		g.state = stateOptions
	case 2:
		g.state = stateMenu
		g.menuSelection = 0
	default:
		// Invalid selections are ignored until navigation fixes them.
	}
	return nil
}

func (g *Game) updateControls() error {
	if g.rebinding {
		g.updateRebinding()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.closeControls()
		return nil
	}
	g.controlsSelection = wrapSelection(g.controlsSelection, len(controlDefinitions)+2, menuNavigationDelta())
	if !menuActivated() {
		return nil
	}
	switch {
	case g.controlsSelection < len(controlDefinitions):
		g.rebinding = true
		g.controlsMessage = "Press a key for " + controlDefinitions[g.controlsSelection].label
	case g.controlsSelection == len(controlDefinitions):
		g.bindings = defaultKeyBindings()
		g.controlsMessage = "Default controls restored"
		g.saveOptions()
	default:
		g.closeControls()
	}
	return nil
}

func (g *Game) updateRebinding() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.rebinding = false
		g.controlsMessage = "Rebinding canceled"
		return
	}
	keys := inpututil.AppendJustPressedKeys(nil)
	if len(keys) == 0 {
		return
	}
	key := keys[0]
	def := controlDefinitions[g.controlsSelection]
	g.rebinding = false
	if key.String() == "" {
		g.controlsMessage = "Unsupported key"
		return
	}
	if reservedBindingKey(key) {
		g.controlsMessage = key.String() + " is reserved"
		return
	}
	if conflict, ok := g.bindings.conflict(def.action, key); ok {
		g.controlsMessage = fmt.Sprintf("%s is already used for %s", key, conflict.label)
		return
	}
	g.bindings[def.action] = key
	g.controlsMessage = fmt.Sprintf("%s assigned to %s", key, def.label)
	g.saveOptions()
}

func (g *Game) closeControls() {
	g.optionsSelection = 3
	g.state = stateOptions
}

func (g *Game) drawSplash(screen *ebiten.Image) {
	g.drawTitle(screen, 220, "2NLINE", color.NRGBA{255, 220, 100, 255})
	g.drawCenteredText(screen, 250, "MATCH-3 x TETROMINO", color.White)
	for tile := 1; tile <= 6; tile++ {
		x := float64(g.windowW)/2 - 3*31 + float64(tile-1)*31
		y := 295 + 8*math.Sin(g.splashTime*5+float64(tile)*0.6)
		g.drawTileAt(screen, x, y, assets.ImageName(tile), 1)
	}
	g.drawCenteredText(screen, 390, "Press Enter to skip", color.NRGBA{160, 160, 160, 255})
}

func (g *Game) drawMainMenu(screen *ebiten.Image) {
	g.drawMenuShade(screen)
	g.drawTitle(screen, 190, "2NLINE", color.NRGBA{255, 220, 100, 255})
	g.drawMenuItems(screen, []string{"Start", "Scores", optionsText, "Exit"}, g.menuSelection, 260, 44)
	g.drawCenteredText(screen, 450, "Match 3+ colors. Keep the center zone open.", color.NRGBA{190, 190, 190, 255})
	g.drawCenteredText(screen, 480, "Up/Down to select | Enter to confirm", color.NRGBA{140, 140, 140, 255})
}

func (g *Game) drawScores(screen *ebiten.Image) {
	g.drawMenuShade(screen)
	g.drawTitle(screen, 120, "BEST SCORES", color.NRGBA{255, 220, 100, 255})
	if g.lb == nil || len(g.lb.Scores) == 0 {
		g.drawCenteredText(screen, 300, "No scores yet", color.White)
	} else {
		const left, right = 90.0, 390.0
		g.drawText(screen, left, 155, "NAME", color.NRGBA{150, 150, 150, 255})
		g.drawRightText(screen, right, 155, "SCORE", color.NRGBA{150, 150, 150, 255})
		for i, entry := range g.lb.Scores {
			clr := color.NRGBA{220, 220, 220, 255}
			if i == g.lastRank {
				clr = color.NRGBA{255, 220, 100, 255}
			}
			name := entry.Name
			if name == "" {
				name = "---"
			}
			y := 195 + i*32
			g.drawText(screen, left, y, name, clr)
			g.drawRightText(screen, right, y, fmt.Sprintf("%d", entry.Score), clr)
		}
	}
	g.drawCenteredText(screen, 540, "Enter or Esc to go back", color.NRGBA{150, 150, 150, 255})
}

func (g *Game) drawOptions(screen *ebiten.Image) {
	g.drawMenuShade(screen)
	g.drawTitle(screen, 190, "OPTIONS", color.NRGBA{255, 220, 100, 255})
	labelState := "Off"
	if g.showTileSymbols {
		labelState = "On"
	}
	displayMode := "Windowed"
	if ebiten.IsFullscreen() {
		displayMode = "Fullscreen"
	}
	items := []string{
		fmt.Sprintf("Sound: %d%%", g.sfx.VolumePercent()),
		"Tile labels: " + labelState,
		"Display: " + displayMode,
		"Controls",
		"Back",
	}
	g.drawMenuItems(screen, items, g.optionsSelection, 220, 42)
	g.drawCenteredText(screen, 450, "Left/Right to change | Enter to toggle", color.NRGBA{190, 190, 190, 255})
	g.drawCenteredText(screen, 480, "Esc to go back", color.NRGBA{140, 140, 140, 255})
}

func (g *Game) drawControls(screen *ebiten.Image) {
	g.drawMenuShade(screen)
	g.drawTitle(screen, 105, "CONTROLS", color.NRGBA{255, 220, 100, 255})
	items := make([]string, 0, len(controlDefinitions)+2)
	for i, def := range controlDefinitions {
		keyName := g.bindings.key(def.action).String()
		if g.rebinding && i == g.controlsSelection {
			keyName = "Press a key..."
		}
		items = append(items, fmt.Sprintf("%s: %s", def.label, keyName))
	}
	items = append(items, "Reset defaults", "Back")
	g.drawMenuItems(screen, items, g.controlsSelection, 155, 34)
	g.drawCenteredText(screen, 525, g.controlsMessage, color.NRGBA{255, 220, 100, 255})
	g.drawCenteredText(screen, 555, "Enter to rebind | Esc to cancel or go back", color.NRGBA{150, 150, 150, 255})
}

func (g *Game) drawPauseMenu(screen *ebiten.Image) {
	g.drawMenuShade(screen)
	g.drawTitle(screen, 180, "PAUSED", color.NRGBA{255, 220, 100, 255})
	g.drawMenuItems(screen, []string{"Resume", optionsText, "Main menu"}, g.menuSelection, 270, 48)
	g.drawCenteredText(screen, 450, "Configure keys in Options > Controls", color.NRGBA{190, 190, 190, 255})
	g.drawCenteredText(screen, 480, fmt.Sprintf("%s or Esc to resume", g.bindings.key(controlPause)), color.NRGBA{140, 140, 140, 255})
}

func (g *Game) drawMenuBackground(screen *ebiten.Image) {
	screen.Fill(menuBackgroundColor)
	for tile := 1; tile <= 6; tile++ {
		x := float64(g.windowW)/2 - 3*23 + float64(tile-1)*23
		g.drawTileAt(screen, x, 580, assets.ImageName(tile), 0.65)
	}
}

func (g *Game) drawMenuShade(screen *ebiten.Image) {
	op := g.tileOp
	op.GeoM.Reset()
	screen.DrawImage(g.panelGO, op)
}

func (g *Game) drawMenuItems(screen *ebiten.Image, items []string, selected, startY, spacing int) {
	for i, item := range items {
		clr := color.NRGBA{190, 190, 190, 255}
		face := g.regularFont
		if i == selected {
			item = "> " + item + " <"
			clr = color.NRGBA{255, 220, 100, 255}
			face = g.boldFont
		}
		g.drawCenteredTextFace(screen, face, startY+i*spacing, item, clr)
	}
}
