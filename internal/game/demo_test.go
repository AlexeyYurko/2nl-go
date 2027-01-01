package game

import (
	"2nline/internal/logic"
	"2nline/internal/sfx"
	"math/rand"
	"testing"
)

func TestMenuIdleStartsDemoAfterDelay(t *testing.T) {
	g := &Game{}
	for tick := 1; tick < demoIdleTicks; tick++ {
		if g.updateMenuIdle() {
			t.Fatalf("demo started after %d ticks", tick)
		}
	}
	if !g.updateMenuIdle() {
		t.Fatal("demo did not start after the idle delay")
	}
	if g.menuIdleTicks != 0 {
		t.Fatalf("idle ticks = %d after starting demo, want 0", g.menuIdleTicks)
	}
}

func TestMenuIdleResetsOnInput(t *testing.T) {
	g := &Game{menuIdleTicks: demoIdleTicks - 1}
	g.resetMenuIdle()
	if g.menuIdleTicks != 0 {
		t.Fatalf("idle ticks = %d after input, want 0", g.menuIdleTicks)
	}
	if g.updateMenuIdle() {
		t.Fatal("demo started immediately after input")
	}
}

func TestPlanDemoMoveKeepsCurrentShapeUnchanged(t *testing.T) {
	n := logic.NewNLineDefault()
	n.BeginGame()
	n.NewShape()
	g := &Game{nl: n, cfg: logic.DefaultConfig()}
	shape := n.FallingShape
	original := cloneDemoShape(shape)

	g.planDemoMove()

	if g.demoPlan == nil || g.demoPlan.shape != shape {
		t.Fatal("demo plan does not reference the falling shape")
	}
	if shape.Column != original.Column || shape.Row != original.Row || shape.Orientation != original.Orientation {
		t.Fatal("planning changed the falling shape position or orientation")
	}
	for i := range shape.Blocks {
		if shape.Blocks[i] != original.Blocks[i] {
			t.Fatalf("planning changed block %d", i)
		}
	}

	candidate := cloneDemoShape(shape)
	for i, action := range g.demoPlan.actions {
		applyDemoShapeAction(candidate, action)
		if !g.validDemoPlacement(candidate.Blocks) {
			t.Fatalf("demo route entered an invalid placement at action %d", i)
		}
	}
}

func TestDemoBotChoosesPlacementThatClearsLine(t *testing.T) {
	g, n := newOneBlockDemoGame(t)
	n.BlockArray[0][0] = &logic.TileType{Column: 0, Row: 0, Tile: 1}
	n.BlockArray[1][0] = &logic.TileType{Column: 1, Row: 0, Tile: 1}
	for row := 1; row < g.cfg.NumRows; row++ {
		n.BlockArray[3][row] = &logic.TileType{Column: 3, Row: row, Tile: 2 + row%2}
	}
	n.FallingShape.Blocks[0].Tile = 1

	g.planDemoMove()

	candidate := cloneDemoShape(n.FallingShape)
	for i, action := range g.demoPlan.actions {
		applyDemoShapeAction(candidate, action)
		if !g.validDemoPlacement(candidate.Blocks) {
			t.Fatalf("demo route entered an occupied cell at action %d", i)
		}
	}
	board := g.snapshotDemoBoard()
	for _, block := range candidate.Blocks {
		board[block.Column][block.Row] = block.Tile
	}
	if cleared := clearDemoMatches(board); cleared != 3 {
		t.Fatalf("chosen placement clears %d tiles, want 3", cleared)
	}
}

func newOneBlockDemoGame(t *testing.T) (*Game, *logic.NLine) {
	t.Helper()
	for seed := range int64(100) {
		cfg := logic.DefaultConfig()
		cfg.RNG = rand.New(rand.NewSource(seed)) //nolint:gosec // deterministic game RNG for tests
		n := logic.NewNLine(cfg)
		n.BeginGame()
		n.NewShape()
		if len(n.FallingShape.Blocks) == 1 {
			return &Game{nl: n, cfg: cfg}, n
		}
	}
	t.Fatal("no one-block shape found")
	return nil, nil
}

func TestDemoBotPlaysMultipleShapes(t *testing.T) {
	cfg := logic.DefaultConfig()
	cfg.RNG = rand.New(rand.NewSource(1)) //nolint:gosec // deterministic game RNG for tests
	n := logic.NewNLine(cfg)
	g := &Game{
		nl:    n,
		cfg:   cfg,
		sfx:   &sfx.SFX{},
		anims: map[int]*Anim{},
	}
	n.Delegate = g
	g.startDemo()
	previousShape := n.FallingShape
	settled := 0

	for range 10000 {
		g.updateDemo()
		g.updateAnims(updateStep)
		g.tickLogic()
		if n.FallingShape != nil && n.FallingShape != previousShape {
			settled++
			if settled == 10 {
				return
			}
			previousShape = n.FallingShape
		}
		if g.state != statePlaying {
			break
		}
	}
	t.Fatalf("demo bot settled %d shapes, want 10: state=%v plan=%+v settle=%.2f next=%.2f",
		settled, g.state, g.demoPlan, g.settleTimer, g.nextShapeTimer)
}

func BenchmarkPlanDemoMove(b *testing.B) {
	cfg := logic.DefaultConfig()
	cfg.RNG = rand.New(rand.NewSource(1)) //nolint:gosec // deterministic game RNG for benchmarks
	n := logic.NewNLine(cfg)
	n.BeginGame()
	n.NewShape()
	g := &Game{nl: n, cfg: cfg}
	for b.Loop() {
		g.planDemoMove()
	}
}

func TestDemoGameOverReturnsToMenuWithoutLeaderboard(t *testing.T) {
	g := &Game{demoMode: true, state: statePlaying}

	g.GameDidEnd(logic.NewNLineDefault())

	if g.demoMode {
		t.Fatal("demo mode remains active after game over")
	}
	if g.state != stateMenu {
		t.Fatalf("state = %v after demo game over, want main menu", g.state)
	}
}
