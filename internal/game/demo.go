package game

import (
	"2nline/internal/logic"

	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	demoIdleSeconds = 15
	demoIdleTicks   = demoIdleSeconds / updateStep

	demoActionSeconds       = 0.12
	demoClearedTileReward   = 300
	demoOccupiedTilePenalty = 1
	demoSpawnTilePenalty    = 60
	demoPotentialReward     = 24

	demoPotentialMissingTiles = 1
)

type demoAction uint8

const (
	demoMoveLeft demoAction = iota
	demoMoveRight
	demoMoveUp
	demoMoveDown
	demoRotate
)

type demoPlan struct {
	shape   *logic.Shape
	actions []demoAction
}

type demoPosition struct {
	column      int
	row         int
	orientation logic.Orientation
}

type demoCell struct {
	column int
	row    int
}

type demoSearchNode struct {
	shape *logic.Shape
	path  []demoAction
}

type demoBoard [][]int

var demoSearchSteps = [...]struct {
	action      demoAction
	column, row int
}{
	{action: demoMoveLeft, column: -1},
	{action: demoMoveRight, column: 1},
	{action: demoMoveUp, row: -1},
	{action: demoMoveDown, row: 1},
	{action: demoRotate},
}

var demoRunDirections = [...][2]int{{1, 0}, {0, 1}, {1, 1}, {-1, 1}}

func demoInputPressed() bool {
	return len(inpututil.AppendJustPressedKeys(nil)) > 0
}

func (g *Game) resetMenuIdle() {
	g.menuIdleTicks = 0
}

func (g *Game) resetMenuIdleOutsideMenu() {
	if g.state != stateMenu {
		g.resetMenuIdle()
	}
}

func (g *Game) updateMenuIdle() bool {
	g.menuIdleTicks++
	if g.menuIdleTicks < demoIdleTicks {
		return false
	}
	g.menuIdleTicks = 0
	return true
}

func (g *Game) startDemo() {
	g.startGame(true)
}

func (g *Game) stopDemo() {
	g.demoMode = false
	g.demoPlan = nil
	g.menuIdleTicks = 0
	g.menuSelection = 0
	g.state = stateMenu
}

func (g *Game) updateDemo() {
	shape := g.nl.FallingShape
	if shape == nil {
		return
	}
	if g.demoPlan == nil || g.demoPlan.shape != shape {
		g.planDemoMove()
	}
	g.demoActionTimer -= updateStep
	if g.demoActionTimer > 0 {
		return
	}
	g.demoActionTimer = demoActionSeconds

	if len(g.demoPlan.actions) == 0 {
		g.nl.DropShape()
		return
	}
	action := g.demoPlan.actions[0]
	g.demoPlan.actions = g.demoPlan.actions[1:]
	switch action {
	case demoMoveLeft:
		g.nl.MoveShapeLeft()
	case demoMoveRight:
		g.nl.MoveShapeRight()
	case demoMoveUp:
		g.nl.MoveShapeUp()
	case demoMoveDown:
		g.nl.MoveShapeDown()
	case demoRotate:
		g.nl.RotateShape()
	default:
		// Unknown actions are ignored; the next update will continue the plan.
	}
}

func (g *Game) planDemoMove() {
	shape := g.nl.FallingShape
	if shape == nil {
		g.demoPlan = nil
		return
	}

	bestScore := 0
	hasBest := false
	var bestPath []demoAction
	queue := []demoSearchNode{{shape: cloneDemoShape(shape)}}
	visited := map[demoPosition]bool{positionOfDemoShape(shape): true}
	for head := 0; head < len(queue); head++ {
		node := queue[head]
		if score := g.demoPlacementScore(node.shape.Blocks); !hasBest || score > bestScore {
			bestScore = score
			bestPath = node.path
			hasBest = true
		}
		for _, step := range demoSearchSteps {
			next := cloneDemoShape(node.shape)
			applyDemoShapeAction(next, step.action)
			position := positionOfDemoShape(next)
			if visited[position] || !g.validDemoPlacement(next.Blocks) {
				continue
			}
			visited[position] = true
			path := make([]demoAction, len(node.path), len(node.path)+1)
			copy(path, node.path)
			queue = append(queue, demoSearchNode{
				shape: next,
				path:  append(path, step.action),
			})
		}
	}
	g.demoPlan = &demoPlan{shape: shape, actions: bestPath}
}

func cloneDemoShape(shape *logic.Shape) *logic.Shape {
	clone := *shape
	clone.Blocks = append([]logic.TileType(nil), shape.Blocks...)
	return &clone
}

func positionOfDemoShape(shape *logic.Shape) demoPosition {
	return demoPosition{column: shape.Column, row: shape.Row, orientation: shape.Orientation}
}

func applyDemoShapeAction(shape *logic.Shape, action demoAction) {
	if action == demoRotate {
		shape.RotateClockwise()
		return
	}
	step := demoSearchSteps[action]
	shape.ShiftBy(step.column, step.row)
}

func (g *Game) validDemoPlacement(blocks []logic.TileType) bool {
	for _, block := range blocks {
		if block.Column < 0 || block.Column >= g.cfg.NumColumns ||
			block.Row < 0 || block.Row >= g.cfg.NumRows ||
			g.nl.BlockArray[block.Column][block.Row] != nil {
			return false
		}
	}
	return true
}

func (g *Game) demoPlacementScore(blocks []logic.TileType) int {
	board := g.snapshotDemoBoard()
	for _, block := range blocks {
		board[block.Column][block.Row] = block.Tile
	}
	score := demoClearedTileReward * clearDemoMatches(board)
	for column := range board {
		for row, tile := range board[column] {
			if tile == 0 {
				continue
			}
			score -= demoOccupiedTilePenalty
			if column >= g.cfg.SpawnStart && column <= g.cfg.SpawnEnd &&
				row >= g.cfg.SpawnStart && row <= g.cfg.SpawnEnd {
				score -= demoSpawnTilePenalty
			}
		}
	}
	return score + demoPotentialReward*demoPotentialScore(board)
}

func (g *Game) snapshotDemoBoard() demoBoard {
	board := make(demoBoard, g.cfg.NumColumns)
	for column := range board {
		board[column] = make([]int, g.cfg.NumRows)
		for row := range board[column] {
			if tile := g.nl.BlockArray[column][row]; tile != nil {
				board[column][row] = tile.Tile
			}
		}
	}
	return board
}

func clearDemoMatches(board demoBoard) int {
	matched := map[demoCell]bool{}
	for column := range board {
		for row, tile := range board[column] {
			if tile == 0 {
				continue
			}
			for _, direction := range demoRunDirections {
				dc, dr := direction[0], direction[1]
				if demoSameTile(board, column-dc, row-dr, tile) {
					continue
				}
				length := demoBoardRunLength(board, column, row, dc, dr, tile)
				if length < logic.MinLineLength {
					continue
				}
				for offset := range length {
					matched[demoCell{column: column + offset*dc, row: row + offset*dr}] = true
				}
			}
		}
	}
	for position := range matched {
		board[position.column][position.row] = 0
	}
	return len(matched)
}

func demoBoardRunLength(board demoBoard, column, row, dc, dr, tile int) int {
	length := 0
	for demoSameTile(board, column, row, tile) {
		length++
		column += dc
		row += dr
	}
	return length
}

func demoSameTile(board demoBoard, column, row, tile int) bool {
	return column >= 0 && column < len(board) && row >= 0 && row < len(board[column]) &&
		board[column][row] == tile
}

func demoPotentialScore(board demoBoard) int {
	score := 0
	for column := range board {
		for row := range board[column] {
			for _, direction := range demoRunDirections {
				score += demoWindowPotential(board, column, row, direction[0], direction[1])
			}
		}
	}
	return score
}

func demoWindowPotential(board demoBoard, column, row, dc, dr int) int {
	lastOffset := logic.MinLineLength - 1
	lastColumn, lastRow := column+lastOffset*dc, row+lastOffset*dr
	if lastColumn < 0 || lastColumn >= len(board) || lastRow < 0 || lastRow >= len(board[lastColumn]) {
		return 0
	}
	var tiles [logic.MinLineLength]int
	for offset := range tiles {
		tiles[offset] = board[column+offset*dc][row+offset*dr]
	}
	empty, color := 0, 0
	for _, tile := range tiles {
		if tile == 0 {
			empty++
		} else if color == 0 {
			color = tile
		} else if color != tile {
			return 0
		}
	}
	if empty == demoPotentialMissingTiles && color != 0 {
		return 1
	}
	return 0
}
