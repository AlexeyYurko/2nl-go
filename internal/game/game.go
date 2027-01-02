package game

import (
	"2nline/internal/assets"
	"2nline/internal/leaderboard"
	"2nline/internal/logic"
	"2nline/internal/settings"
	"2nline/internal/sfx"
	"fmt"
	"image/color"
	"log"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	updateStep = 1.0 / 60.0 // Ebitengine default TPS: one Update call = one logic tick

	nameLenMax = 6 // keeps HUD lines within the side panel (field starts at x=100)

	keyRepeatDelay    = 12 // ticks before key auto-repeat begins (~0.2 s)
	keyRepeatInterval = 2  // ticks between auto-repeats

	hudLineH = 22

	goTitleY    = 216
	goScoreY    = 246
	goNameY     = 300
	goNameHintY = 330
	goBestY     = 284
	goListY     = 304
	goHintY     = 430

	clearPauseDuration = 0.40
	levelPauseDuration = 0.70
	popupDuration      = 0.90
)

type gameState int

const (
	stateSplash gameState = iota
	stateMenu
	stateScores
	stateOptions
	stateControls
	statePlaying
	statePaused
	stateNameEntry
	stateGameOver
)

type Anim struct {
	x0, y0, x1, y1 float64
	t, d           float64
	s0, s1         float64
	dead           bool
}

func (a *Anim) step(dt float64) {
	a.t += dt
	if a.t >= a.d {
		a.t = a.d
		a.dead = true
	}
}
func (a *Anim) pos() (x, y, s float64) {
	if a.d <= 0 {
		return a.x1, a.y1, a.s1
	}
	u := a.t / a.d
	if u < 0 {
		u = 0
	}
	if u > 1 {
		u = 1
	}
	// easeOutQuad
	u = 1 - (1-u)*(1-u)
	x = a.x0 + (a.x1-a.x0)*u
	y = a.y0 + (a.y1-a.y0)*u
	s = a.s0 + (a.s1-a.s0)*u
	return x, y, s
}

type Ghost struct {
	name string
	anim *Anim
}

type scorePopup struct {
	text string
	x, y float64
	age  float64
}

type Game struct {
	nl *logic.NLine

	atlas *assets.Atlas

	cfg        logic.Config
	tileSize   int
	scale      float64 // for @2x assets
	windowW    int
	windowH    int
	layerOffX  float64
	layerOffY  float64
	state      gameState
	timeLeft   float64 // seconds to tick
	tickLength float64 // seconds per shape

	splashTime         float64
	menuIdleTicks      int
	menuSelection      int
	optionsSelection   int
	optionsReturnState gameState
	controlsSelection  int
	rebinding          bool
	controlsMessage    string

	demoMode        bool
	demoPlan        *demoPlan
	demoActionTimer float64

	anims          map[int]*Anim
	lastVis        map[int][2]float64
	ghosts         []*Ghost
	scorePopups    []*scorePopup
	settleTimer    float64
	nextShapeTimer float64

	timerRadius float32
	timerPosX   float32
	timerPosY   float32

	sfx             *sfx.SFX
	options         *settings.Options
	bindings        keyBindings
	showTileSymbols bool

	lb *leaderboard.Leaderboard

	tileOp      *ebiten.DrawImageOptions
	textOp      *text.DrawOptions
	regularFont text.Face
	boldFont    text.Face
	titleFont   text.Face
	tileFont    text.Face

	hudScoreVal    int
	hudScoreStr    string
	hudLevelVal    int
	hudLevelStr    string
	hudProgressStr string
	hudStreakVal   int
	hudComboStr    string
	hudBestStr     string
	hudLB          []string
	lbDirty        bool

	lastScore  int
	lastRank   int
	goScoreStr string
	nameBuf    string
	lastName   string

	panelScore *ebiten.Image
	panelGO    *ebiten.Image
}

func newFontFace(source *text.GoTextFaceSource, size float64) text.Face {
	return &text.GoTextFace{Source: source, Size: size}
}

func New() (*Game, error) {
	atlas, err := assets.LoadAtlas()
	if err != nil {
		return nil, err
	}
	fonts, err := assets.LoadFonts()
	if err != nil {
		return nil, err
	}
	g := &Game{
		atlas:       atlas,
		tileSize:    30,
		scale:       0.5, // assets are @2x ~60px
		windowW:     480,
		windowH:     640,
		regularFont: newFontFace(fonts.Regular, 16),
		boldFont:    newFontFace(fonts.Bold, 16),
		titleFont:   newFontFace(fonts.Bold, 32),
		tileFont:    newFontFace(fonts.Bold, 11),
	}

	g.anims = map[int]*Anim{}
	g.lastVis = map[int][2]float64{}

	s, err := sfx.LoadSFX()
	if err != nil {
		return nil, err
	}
	g.sfx = s
	opts, err := settings.Load()
	if err != nil {
		log.Printf("settings: %v; using defaults", err)
	}
	g.options = opts
	g.bindings = loadKeyBindings(opts.KeyBindings)
	g.showTileSymbols = opts.TileLabels
	g.sfx.SetVolumePercent(opts.SoundVolume)
	ebiten.SetFullscreen(opts.Fullscreen)

	if lb, err := leaderboard.LoadLeaderboard(); err != nil {
		log.Printf("leaderboard: %v; starting with empty scores", err)
		g.lb = lb
	} else {
		g.lb = lb
	}

	g.tileOp = &ebiten.DrawImageOptions{}
	g.textOp = &text.DrawOptions{}
	g.lbDirty = true
	g.hudScoreVal = -1
	g.hudLevelVal = -1
	g.hudStreakVal = -1

	g.panelScore = ebiten.NewImage(190, 122)
	g.panelScore.Fill(color.NRGBA{0x00, 0x00, 0x00, 0x80})

	g.panelGO = ebiten.NewImage(g.windowW, g.windowH)
	g.panelGO.Fill(color.NRGBA{0x00, 0x00, 0x00, 0xB0})

	g.cfg = logic.DefaultConfig()

	g.layerOffX = float64(g.windowW)/2 - (float64(g.cfg.NumColumns)*float64(g.tileSize)+float64(g.cfg.NumColumns))/2
	g.layerOffY = float64(g.windowH)/2 - (float64(g.cfg.NumRows)*float64(g.tileSize)+float64(g.cfg.NumRows))/2

	g.timerRadius = 40
	g.timerPosX = float32(g.windowW) - 70
	g.timerPosY = 70

	nl := logic.NewNLineDefault()
	nl.Delegate = g
	g.nl = nl
	g.state = stateSplash
	g.optionsReturnState = stateMenu
	return g, nil
}

func (g *Game) Layout(_, _ int) (w, h int) { // fixed logical resolution; outside size ignored
	return g.windowW, g.windowH
}
func (g *Game) WindowW() int { return g.windowW }
func (g *Game) WindowH() int { return g.windowH }

func (g *Game) Update() error {
	g.resetMenuIdleOutsideMenu()
	if g.demoMode && g.state == statePlaying && demoInputPressed() {
		g.stopDemo()
		return nil
	}
	g.handleVolumeInput()
	g.handleDisplayInput()
	switch g.state {
	case stateSplash:
		g.updateSplash()
		return nil
	case stateMenu:
		return g.updateMainMenu()
	case stateScores:
		g.updateScores()
		return nil
	case stateOptions:
		return g.updateOptions()
	case stateControls:
		return g.updateControls()
	case statePaused:
		return g.updatePauseMenu()
	case stateNameEntry:
		g.handleNameEntry()
		return nil
	case stateGameOver:
		g.updateGameOver()
		return nil
	case statePlaying:
		return g.updatePlaying()
	default:
		return nil
	}
}

func (g *Game) updatePlaying() error {
	if inpututil.IsKeyJustPressed(g.bindings.key(controlPause)) {
		g.menuSelection = 0
		g.state = statePaused
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) {
		g.startNewGame()
		return nil
	}

	if g.demoMode {
		g.updateDemo()
	} else {
		g.handleInput()
	}
	g.updateAnims(updateStep)
	g.tickLogic()
	g.sfx.Update()
	return nil
}

func (g *Game) updateGameOver() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.state = stateMenu
		g.menuSelection = 0
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) ||
		inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.startNewGame()
	}
}

func (g *Game) handleNameEntry() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		name := strings.ToUpper(strings.TrimSpace(g.nameBuf))
		g.lastRank = g.lb.Add(g.lastScore, name)
		if err := g.lb.Save(); err != nil {
			log.Printf("save scores: %v", err)
		}
		g.lbDirty = true
		g.lastName = name
		g.state = stateGameOver
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && g.nameBuf != "" {
		r := []rune(g.nameBuf)
		g.nameBuf = string(r[:len(r)-1])
	}
	cur := []rune(g.nameBuf)
	for _, ch := range ebiten.AppendInputChars(nil) {
		if ch == ' ' || !unicode.IsPrint(ch) || len(cur) >= nameLenMax {
			continue
		}
		cur = append(cur, unicode.ToUpper(ch))
	}
	g.nameBuf = string(cur)
}

func (g *Game) handleInput() {
	if inpututil.IsKeyJustPressed(g.bindings.key(controlRotate)) {
		g.nl.RotateShape()
	}
	if keyRepeat(g.bindings.key(controlMoveLeft)) {
		g.nl.MoveShapeLeft()
	}
	if keyRepeat(g.bindings.key(controlMoveRight)) {
		g.nl.MoveShapeRight()
	}
	if keyRepeat(g.bindings.key(controlMoveDown)) {
		g.nl.MoveShapeDown()
	}
	if keyRepeat(g.bindings.key(controlMoveUp)) {
		g.nl.MoveShapeUp()
	}
	if inpututil.IsKeyJustPressed(g.bindings.key(controlSettle)) {
		g.nl.DropShape()
	}
	if inpututil.IsKeyJustPressed(g.bindings.key(controlShiftColors)) {
		g.nl.ColorShift()
	}
}

func (g *Game) handleVolumeInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) {
		g.adjustVolume(-0.1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) {
		g.adjustVolume(0.1)
	}
}

func (g *Game) adjustVolume(delta float64) {
	g.sfx.AdjustVolume(delta)
	g.options.SoundVolume = g.sfx.VolumePercent()
	g.saveOptions()
}

func (g *Game) handleDisplayInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		g.toggleFullscreen()
	}
	if g.state != stateNameEntry && inpututil.IsKeyJustPressed(ebiten.KeyV) {
		g.toggleTileLabels()
	}
}

func (g *Game) toggleFullscreen() {
	ebiten.SetFullscreen(!ebiten.IsFullscreen())
	g.options.Fullscreen = ebiten.IsFullscreen()
	g.saveOptions()
}

func (g *Game) toggleTileLabels() {
	g.showTileSymbols = !g.showTileSymbols
	g.options.TileLabels = g.showTileSymbols
	g.saveOptions()
}

func (g *Game) saveOptions() {
	g.options.KeyBindings = g.bindings.serialize()
	if err := g.options.Save(); err != nil {
		log.Printf("save settings: %v", err)
	}
}

func (g *Game) updateAnims(dt float64) {
	for id, a := range g.anims {
		a.step(dt)
		if a.dead {
			delete(g.anims, id)
		}
	}
	for i := 0; i < len(g.ghosts); {
		g.ghosts[i].anim.step(dt)
		if g.ghosts[i].anim.dead {
			g.ghosts[i] = g.ghosts[len(g.ghosts)-1]
			g.ghosts = g.ghosts[:len(g.ghosts)-1]
		} else {
			i++
		}
	}
	for i := 0; i < len(g.scorePopups); {
		g.scorePopups[i].age += dt
		if g.scorePopups[i].age >= popupDuration {
			g.scorePopups[i] = g.scorePopups[len(g.scorePopups)-1]
			g.scorePopups = g.scorePopups[:len(g.scorePopups)-1]
		} else {
			i++
		}
	}
}

// tickLogic advances settle/next-shape timers and the shape countdown by one
// Update tick; NLine itself is inert after game over.
func (g *Game) tickLogic() {
	if g.settleTimer > 0 {
		g.settleTimer -= updateStep
		if g.settleTimer <= 0 {
			g.nl.LetShapeFall()
		}
	}
	if g.nextShapeTimer > 0 {
		g.nextShapeTimer -= updateStep
		if g.nextShapeTimer <= 0 {
			g.nextShapeTimer = 0
			g.NextShape()
		}
	}
	if g.settleTimer <= 0 && g.nextShapeTimer <= 0 {
		if g.timeLeft <= 0 {
			g.nl.DropShape()
		} else {
			g.timeLeft -= updateStep
		}
	}
}

func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, geoM ebiten.GeoM) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM = geoM
	screen.DrawImage(offscreen, op)
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.state == stateSplash {
		screen.Fill(menuBackgroundColor)
		g.drawSplash(screen)
		return
	}
	switch g.state {
	case stateMenu, stateScores, stateOptions, stateControls:
		g.drawMenuBackground(screen)
		switch g.state {
		case stateMenu:
			g.drawMainMenu(screen)
		case stateScores:
			g.drawScores(screen)
		case stateOptions:
			g.drawOptions(screen)
		case stateControls:
			g.drawControls(screen)
		default:
			// All clean menu states are handled above.
		}
		return
	default:
		// Playing, pause, and game over use the game board.
	}
	g.drawField(screen)
	g.drawSettled(screen)
	g.drawFallingShape(screen)
	g.drawGhosts(screen)
	g.drawNextShapes(screen)
	g.drawScorePopups(screen)
	g.drawHUD(screen)
	switch g.state {
	case statePaused:
		g.drawPauseMenu(screen)
	case stateNameEntry, stateGameOver:
		g.drawGameOver(screen)
	default:
		// The playing state has no overlay.
	}
}

func (g *Game) drawField(screen *ebiten.Image) {
	// Field (free/spawn)
	for r := 0; r < g.cfg.NumRows; r++ {
		for c := 0; c < g.cfg.NumColumns; c++ {
			spawn := (r >= g.cfg.SpawnStart && r <= g.cfg.SpawnEnd) && (c >= g.cfg.SpawnStart && c <= g.cfg.SpawnEnd)
			name := "free@2x.png"
			if spawn {
				name = "spawn@2x.png"
			}
			g.drawTile(screen, c, r, name)
		}
	}
	if g.spawnZoneCrowded() {
		x0, y0 := g.pointForColumn(g.cfg.SpawnStart, g.cfg.SpawnStart)
		x1, y1 := g.pointForColumn(g.cfg.SpawnEnd, g.cfg.SpawnEnd)
		vector.StrokeRect(screen, float32(x0-3), float32(y0-3), float32(x1-x0+36), float32(y1-y0+36), 3,
			color.NRGBA{255, 190, 60, 220}, true)
	}
}

func (g *Game) spawnZoneCrowded() bool {
	occupied := 0
	for c := g.cfg.SpawnStart; c <= g.cfg.SpawnEnd; c++ {
		for r := g.cfg.SpawnStart; r <= g.cfg.SpawnEnd; r++ {
			if g.nl.BlockArray[c][r] != nil {
				occupied++
			}
		}
	}
	total := (g.cfg.SpawnEnd - g.cfg.SpawnStart + 1) * (g.cfg.SpawnEnd - g.cfg.SpawnStart + 1)
	return occupied*4 >= total*3
}

func (g *Game) drawSettled(screen *ebiten.Image) {
	// settled blocks
	for r := 0; r < g.cfg.NumRows; r++ {
		for c := 0; c < g.cfg.NumColumns; c++ {
			if bt := g.nl.BlockArray[c][r]; bt != nil {
				px, py := g.pointForColumn(c, r)
				g.drawGameTileAt(screen, px, py, bt.Tile, 1)
			}
		}
	}
}

func (g *Game) drawFallingShape(screen *ebiten.Image) {
	// falling shape animation
	if s := g.nl.FallingShape; s != nil {
		for i := range s.Blocks {
			b := &s.Blocks[i]
			if a, ok := g.anims[b.ID]; ok {
				x, y, sc := a.pos()
				g.drawGameTileAt(screen, x, y, b.Tile, sc)
				g.lastVis[b.ID] = [2]float64{x, y}
			} else {
				px, py := g.pointForColumn(b.Column, b.Row)
				g.drawGameTileAt(screen, px, py, b.Tile, 1)
				g.lastVis[b.ID] = [2]float64{px, py}
			}
		}
	}
}

func (g *Game) drawGhosts(screen *ebiten.Image) {
	// "explosions"
	for _, gh := range g.ghosts {
		x, y, sc := gh.anim.pos()
		g.drawTileAt(screen, x, y, gh.name, sc)
	}
}

func (g *Game) drawNextShapes(screen *ebiten.Image) {
	centers := [][2]float64{{160, 520}, {320, 520}}
	labels := []string{"NEXT", "LATER"}
	for i, shape := range g.nl.NextShapes {
		if i >= len(centers) || shape == nil {
			break
		}
		g.drawText(screen, centers[i][0]-14, 485, labels[i], color.NRGBA{200, 200, 200, 255})
		for j := range shape.Blocks {
			b := &shape.Blocks[j]
			px := centers[i][0] + float64(b.Column-shape.Column)*float64(g.tileSize+1)
			py := centers[i][1] + float64(b.Row-shape.Row)*float64(g.tileSize+1)
			g.drawGameTileAt(screen, px, py, b.Tile, 1)
		}
	}
}

func (g *Game) drawScorePopups(screen *ebiten.Image) {
	for _, popup := range g.scorePopups {
		progress := popup.age / popupDuration
		alpha := uint8(255 * (1 - progress))
		g.drawText(screen, popup.x, int(popup.y-24*progress), popup.text, color.NRGBA{255, 240, 150, alpha})
	}
}

func (g *Game) drawHUD(screen *ebiten.Image) {
	g.drawTimer(screen)
	if g.demoMode {
		g.drawCenteredText(screen, 30, "DEMO", color.NRGBA{255, 220, 100, 255})
		g.drawCenteredText(screen, 50, "Press any key for menu", color.NRGBA{190, 190, 190, 255})
	}

	op := g.tileOp
	op.GeoM.Reset()
	op.GeoM.Translate(8, 8)
	screen.DrawImage(g.panelScore, op)

	if g.nl.Score != g.hudScoreVal || g.nl.Round != g.hudLevelVal {
		g.hudScoreVal = g.nl.Score
		g.hudLevelVal = g.nl.Round
		g.hudScoreStr = fmt.Sprintf("Score: %d", g.hudScoreVal)
		g.hudLevelStr = fmt.Sprintf("Level: %d", g.hudLevelVal)
		current, needed := levelProgress(g.nl.Score, g.nl.Round, g.cfg.LevelThreshold)
		g.hudProgressStr = fmt.Sprintf("Next: %d/%d", current, needed)
	}
	if g.nl.Streak != g.hudStreakVal {
		g.hudStreakVal = g.nl.Streak
		g.hudComboStr = fmt.Sprintf("Combo: x%.1f", logic.StreakMultiplier(g.nl.Streak))
	}
	if g.lbDirty {
		g.lbDirty = false
		g.hudBestStr = ""
		g.hudLB = g.hudLB[:0]
		if g.lb != nil && len(g.lb.Scores) > 0 {
			g.hudBestStr = fmt.Sprintf("Best: %d", g.lb.Scores[0].Score)
			mx := min(5, len(g.lb.Scores))
			for i := range mx {
				g.hudLB = append(g.hudLB, fmt.Sprintf("%-6s %4d", g.lb.Scores[i].Name, g.lb.Scores[i].Score))
			}
		}
	}

	g.drawText(screen, 16, 30, g.hudScoreStr, color.White)
	g.drawText(screen, 16, 50, g.hudLevelStr, color.White)
	g.drawText(screen, 16, 70, g.hudProgressStr, color.White)
	nextY := 92
	if g.hudBestStr != "" {
		g.drawText(screen, 16, nextY, g.hudBestStr, color.White)
		nextY += 22
	}
	if g.nl.Streak >= 2 {
		g.drawText(screen, 16, nextY, g.hudComboStr, color.NRGBA{255, 220, 100, 255})
	}
	if g.spawnZoneCrowded() {
		g.drawCenteredText(screen, 150, "CENTER ZONE IS CROWDED", color.NRGBA{255, 190, 60, 255})
	}
}

func levelProgress(score, round, threshold int) (current, needed int) {
	if threshold <= 0 {
		return 0, 0
	}
	current = max(0, score-(round-1)*threshold)
	return min(current, threshold), threshold
}

func (g *Game) drawText(dst *ebiten.Image, x float64, y int, str string, clr color.Color) {
	g.drawTextFace(dst, g.regularFont, x, y, str, clr)
}

func (g *Game) drawRightText(dst *ebiten.Image, x float64, y int, str string, clr color.Color) {
	w, _ := text.Measure(str, g.regularFont, 0)
	g.drawText(dst, x-w, y, str, clr)
}

func (g *Game) drawTextFace(dst *ebiten.Image, face text.Face, x float64, y int, str string, clr color.Color) {
	op := g.textOp
	op.GeoM.Reset()
	op.GeoM.Translate(math.Round(x), math.Round(float64(y)-face.Metrics().HAscent))
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, str, face, op)
}

func (g *Game) drawCenteredText(dst *ebiten.Image, y int, str string, clr color.Color) {
	g.drawCenteredTextFace(dst, g.regularFont, y, str, clr)
}

func (g *Game) drawCenteredTextFace(dst *ebiten.Image, face text.Face, y int, str string, clr color.Color) {
	w, _ := text.Measure(str, face, 0)
	g.drawTextFace(dst, face, (float64(g.windowW)-w)/2, y, str, clr)
}

func (g *Game) drawTitle(dst *ebiten.Image, y int, str string, clr color.Color) {
	g.drawCenteredTextFace(dst, g.titleFont, y, str, clr)
}

func (g *Game) drawGameOver(screen *ebiten.Image) {
	op := g.tileOp
	op.GeoM.Reset()
	screen.DrawImage(g.panelGO, op)

	red := color.NRGBA{255, 0x50, 0x50, 255}
	yellow := color.NRGBA{255, 0xD0, 0x20, 255}
	grey := color.NRGBA{0xAA, 0xAA, 0xAA, 255}

	g.drawTitle(screen, goTitleY, "GAME OVER", red)
	g.drawCenteredText(screen, goScoreY, g.goScoreStr, color.White)
	if g.state == stateNameEntry {
		cursor := " "
		if time.Now().UnixMilli()/500%2 == 0 {
			cursor = "_"
		}
		g.drawCenteredText(screen, goNameY, "NAME: "+g.nameBuf+cursor, color.White)
		g.drawCenteredText(screen, goNameHintY, "Enter to confirm", grey)
		return
	}
	if len(g.hudLB) > 0 {
		g.drawCenteredText(screen, goBestY, "Best:", color.White)
		for i := 0; i < len(g.hudLB); i++ {
			var clr color.Color = color.White
			if i == g.lastRank {
				clr = yellow
			}
			g.drawCenteredText(screen, goListY+hudLineH*i, g.hudLB[i], clr)
		}
	}
	g.drawCenteredText(screen, goHintY, "Press N or Enter for a new game", grey)
}

func keyRepeat(key ebiten.Key) bool {
	if inpututil.IsKeyJustPressed(key) {
		return true
	}
	d := inpututil.KeyPressDuration(key)
	return d >= keyRepeatDelay && (d-keyRepeatDelay)%keyRepeatInterval == 0
}

func (g *Game) drawTile(dst *ebiten.Image, col, row int, name string) {
	img := g.atlas.Get(name)
	op := g.tileOp
	op.GeoM.Reset()
	px, py := g.pointForColumn(col, row)
	op.GeoM.Scale(g.scale, g.scale)
	op.GeoM.Translate(px, py)
	dst.DrawImage(img, op)
}

func (g *Game) drawTileAt(dst *ebiten.Image, px, py float64, name string, scale float64) {
	img := g.atlas.Get(name)
	op := g.tileOp
	op.GeoM.Reset()
	op.GeoM.Scale(g.scale*scale, g.scale*scale)
	op.GeoM.Translate(px, py)
	dst.DrawImage(img, op)
}

var tileSymbols = [...]string{"", "B", "G", "P", "R", "W", "Y"}

func (g *Game) drawGameTileAt(dst *ebiten.Image, px, py float64, tile int, scale float64) {
	g.drawTileAt(dst, px, py, assets.ImageName(tile), scale)
	if !g.showTileSymbols || tile <= 0 || tile >= len(tileSymbols) {
		return
	}
	clr := color.NRGBA{255, 255, 255, 230}
	if tile == 5 || tile == 6 {
		clr = color.NRGBA{30, 30, 30, 230}
	}
	g.drawTextFace(dst, g.tileFont, px+11, int(py+20), tileSymbols[tile], clr)
}

func (g *Game) pointForColumn(column, row int) (x, y float64) {
	newRow := row - 1
	newColumn := float64(column) + 0.5
	x = g.layerOffX + newColumn*float64(g.tileSize) + float64(column)
	y = g.layerOffY + float64(newRow)*float64(g.tileSize) + float64(row)
	return x, y
}

// startNewGame resets speed/timers and begins a fresh game; nl.BeginGame
// fires GameDidBegin → NextShape, which arms timeLeft.
func (g *Game) startNewGame() {
	g.startGame(false)
}

func (g *Game) startGame(demo bool) {
	g.tickLength = logic.LevelSpecForRound(1).SecondsPerShape
	g.settleTimer = 0
	g.nextShapeTimer = 0
	g.anims = map[int]*Anim{}
	g.ghosts = nil
	g.scorePopups = nil
	g.demoMode = demo
	g.demoPlan = nil
	g.demoActionTimer = 0
	g.state = statePlaying
	g.nl.BeginGame()
}

func (g *Game) GameDidBegin(_ *logic.NLine) {
	// field is drawn every frame; nothing to preload here
	// start first shape immediately
	g.NextShape()
}

func (g *Game) NextShape() {
	fs, _ := g.nl.NewShape()
	if fs == nil {
		return
	}
	g.lastVis = make(map[int][2]float64, len(fs.Blocks)) // reset to avoid leak
	g.startSpawnAnim(2, 0.20)
	g.timeLeft = g.tickLength
}

func (g *Game) GameShapeDidMove(_ *logic.NLine) {
	g.startFallingAnim(0.10)
}

func (g *Game) GameShapeDidDrop(_ *logic.NLine) {
	g.sfx.Play("drop.mp3", 1.0)
	g.startFallingAnim(0.05)
	g.settleTimer = 0.05
}

func (g *Game) GameShapeDidLand(_ *logic.NLine) {
	g.nextShapeTimer = 0.01
}

func (g *Game) GameDidEnd(n *logic.NLine) {
	if g.demoMode {
		g.stopDemo()
		return
	}
	g.sfx.Play("gameover.mp3", 1.0)
	g.lastScore = n.Score
	g.lastRank = -1
	if g.lb != nil && g.lb.Qualifies(n.Score) {
		g.nameBuf = g.lastName // prefill with previous name
		g.state = stateNameEntry
	} else {
		g.state = stateGameOver
	}
	g.goScoreStr = fmt.Sprintf("Score: %d", g.lastScore)
}

func (g *Game) ColorShiftMake(_ *logic.NLine) {}

func (g *Game) GameDidLevelUp(n *logic.NLine) {
	g.tickLength = logic.LevelSpecForRound(n.Round).SecondsPerShape
	g.nextShapeTimer = max(g.nextShapeTimer, levelPauseDuration)
	g.sfx.Play("levelup.mp3", 1.0)
}

func (g *Game) LinesMatched(n *logic.NLine, lines []*logic.Line) {
	g.sfx.Play("bomb.mp3", 1.0)
	for _, ln := range lines {
		for _, t := range ln.Tiles {
			sx, sy := g.pointForColumn(t.Column, t.Row)
			dx := t.Column + g.cfg.RNG.Intn(15) - g.cfg.RNG.Intn(15)
			dy := t.Row + g.cfg.RNG.Intn(15) - g.cfg.RNG.Intn(15)
			ex, ey := g.pointForColumn(dx, dy)
			gh := &Ghost{
				name: assets.ImageName(t.Tile),
				anim: &Anim{
					x0: sx, y0: sy, x1: ex, y1: ey,
					d: 0.20, s0: 1, s1: 5,
				},
			}
			g.ghosts = append(g.ghosts, gh)
		}
	}
	g.addMatchPopups(n, lines)
	g.nextShapeTimer = max(g.nextShapeTimer, clearPauseDuration)
}

func (g *Game) addMatchPopups(n *logic.NLine, lines []*logic.Line) {
	if len(lines) == 0 {
		return
	}
	x, y := 0.0, 0.0
	tiles := 0
	longLine := false
	seen := map[*logic.TileType]bool{}
	cross := false
	for _, line := range lines {
		longLine = longLine || line.Length() > 3
		for _, tile := range line.Tiles {
			if seen[tile] {
				cross = true
				continue
			}
			seen[tile] = true
			px, py := g.pointForColumn(tile.Column, tile.Row)
			x += px
			y += py
			tiles++
		}
	}
	if tiles == 0 {
		return
	}
	x /= float64(tiles)
	y /= float64(tiles)
	popupText := fmt.Sprintf("+%d", n.LastScoreGain)
	if n.Streak >= 2 {
		popupText += fmt.Sprintf(" COMBO x%.1f", logic.StreakMultiplier(n.Streak))
	}
	g.scorePopups = append(g.scorePopups, &scorePopup{text: popupText, x: x, y: y})
	if longLine {
		g.scorePopups = append(g.scorePopups, &scorePopup{text: "LONG LINE", x: x, y: y - 18})
	}
	if cross {
		g.scorePopups = append(g.scorePopups, &scorePopup{text: "CROSS", x: x, y: y - 32})
	}
}

func (g *Game) drawTimer(screen *ebiten.Image) {
	if g.tickLength <= 0 {
		return
	}
	remaining := min(1, max(0, g.timeLeft/g.tickLength))
	p := 1 - remaining

	vector.StrokeCircle(screen, g.timerPosX, g.timerPosY, g.timerRadius, 6, color.NRGBA{255, 255, 255, 60}, true)
	if p == 0 {
		return
	}

	arcColor := color.NRGBA{255, 255, 255, 220}
	if remaining <= 0.25 {
		arcColor = color.NRGBA{255, 190, 60, 240}
	}
	start := -math.Pi / 2
	end := start + 2*math.Pi*p
	drawArcStroke(screen, g.timerPosX, g.timerPosY, g.timerRadius, float32(6), start, end, arcColor)
}

func drawArcStroke(dst *ebiten.Image, cx, cy, r, width float32, start, end float64, col color.Color) {
	if end <= start {
		return
	}
	step := 3.0 * math.Pi / 180.0
	segs := max(int(math.Ceil((end-start)/step)), 1)
	a0 := start
	for range segs {
		a1 := a0 + (end-start)/float64(segs)
		x0 := cx + r*float32(math.Cos(a0))
		y0 := cy + r*float32(math.Sin(a0))
		x1 := cx + r*float32(math.Cos(a1))
		y1 := cy + r*float32(math.Sin(a1))
		vector.StrokeLine(dst, x0, y0, x1, y1, width, col, true)
		a0 = a1
	}
}

func (g *Game) startFallingAnim(duration float64) {
	if s := g.nl.FallingShape; s != nil {
		for i := range s.Blocks {
			b := &s.Blocks[i]
			tx, ty := g.pointForColumn(b.Column, b.Row)
			lv, ok := g.lastVis[b.ID]
			x0, y0 := tx, ty
			if ok {
				x0, y0 = lv[0], lv[1]
			}
			g.anims[b.ID] = &Anim{
				x0: x0, y0: y0, x1: tx, y1: ty,
				d: duration, s0: 1, s1: 1,
			}
		}
	}
}

func (g *Game) startSpawnAnim(offsetRows int, duration float64) {
	if s := g.nl.FallingShape; s != nil {
		for i := range s.Blocks {
			b := &s.Blocks[i]
			tx, ty := g.pointForColumn(b.Column, b.Row)
			sx, sy := g.pointForColumn(b.Column, b.Row-offsetRows)
			g.anims[b.ID] = &Anim{
				x0: sx, y0: sy, x1: tx, y1: ty,
				d: duration, s0: 1, s1: 1,
			}
		}
	}
}
