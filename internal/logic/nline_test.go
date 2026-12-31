package logic

import (
	"math/rand"
	"testing"
)

type recordingDelegate struct {
	NopDelegate
	begun    int
	ended    int
	leveled  int
	matched  int
	lineLens []int
}

func (d *recordingDelegate) GameDidBegin(*NLine) { d.begun++ }
func (d *recordingDelegate) GameDidEnd(*NLine)   { d.ended++ }
func (d *recordingDelegate) GameDidLevelUp(*NLine) {
	d.leveled++
}
func (d *recordingDelegate) LinesMatched(_ *NLine, lines []*Line) {
	d.matched++
	for _, line := range lines {
		d.lineLens = append(d.lineLens, line.Length())
	}
}

func newTestNLine() *NLine {
	cfg := DefaultConfig()
	cfg.RNG = rand.New(rand.NewSource(1)) //nolint:gosec // deterministic game RNG for tests
	return NewNLine(cfg)
}

func addTestTile(n *NLine, column, row, tile int) {
	t := n.newTile(column, row, tile)
	n.BlockArray[column][row] = &t
}

func newTestShape(n *NLine, column, row int, def map[Orientation][]pt, orientation Orientation) *Shape {
	s := &Shape{Column: column, Row: row, Orientation: orientation, pos: def}
	for range def[orientation] {
		s.Blocks = append(s.Blocks, n.newTile(0, 0, 1))
	}
	s.rotateBlocks(orientation)
	return s
}

func TestRemoveMatchesInAllDirections(t *testing.T) {
	tests := []struct {
		name  string
		cells [][2]int
		kind  LineType
	}{
		{name: "horizontal", cells: [][2]int{{2, 4}, {3, 4}, {4, 4}}, kind: Horizontal},
		{name: "vertical", cells: [][2]int{{4, 2}, {4, 3}, {4, 4}}, kind: Vertical},
		{name: "diagonal down right", cells: [][2]int{{2, 2}, {3, 3}, {4, 4}}, kind: Diagonal},
		{name: "diagonal up right", cells: [][2]int{{2, 4}, {3, 3}, {4, 2}}, kind: Diagonal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := newTestNLine()
			for _, cell := range tt.cells {
				addTestTile(n, cell[0], cell[1], 2)
			}

			lines := n.removeMatches()
			if len(lines) != 1 {
				t.Fatalf("got %d lines, want 1", len(lines))
			}
			if lines[0].Type != tt.kind || lines[0].Length() != 3 {
				t.Fatalf("got line type %v and length %d, want %v and 3", lines[0].Type, lines[0].Length(), tt.kind)
			}
			for _, cell := range tt.cells {
				if n.BlockArray[cell[0]][cell[1]] != nil {
					t.Errorf("tile at %v was not removed", cell)
				}
			}
		})
	}
}

func TestRemoveMatchesKeepsShortAndMixedRuns(t *testing.T) {
	n := newTestNLine()
	addTestTile(n, 2, 4, 1)
	addTestTile(n, 3, 4, 1)
	addTestTile(n, 4, 4, 2)
	addTestTile(n, 5, 4, 2)
	addTestTile(n, 6, 4, 1)

	if lines := n.removeMatches(); len(lines) != 0 {
		t.Fatalf("got %d lines, want none", len(lines))
	}
	for c := 2; c <= 6; c++ {
		if n.BlockArray[c][4] == nil {
			t.Errorf("tile at column %d was unexpectedly removed", c)
		}
	}
}

func TestRemoveMatchesReportsOneMaximalLongLine(t *testing.T) {
	n := newTestNLine()
	for c := 1; c <= 5; c++ {
		addTestTile(n, c, 4, 3)
	}

	lines := n.removeMatches()
	if len(lines) != 1 || lines[0].Length() != 5 {
		t.Fatalf("got %#v, want one five-tile line", lines)
	}
	for c := 1; c <= 5; c++ {
		if n.BlockArray[c][4] != nil {
			t.Errorf("tile at column %d was not removed", c)
		}
	}
}

func TestRemoveMatchesHandlesIntersectingLines(t *testing.T) {
	n := newTestNLine()
	for _, cell := range [][2]int{{2, 4}, {3, 4}, {4, 4}, {3, 3}, {3, 5}} {
		addTestTile(n, cell[0], cell[1], 4)
	}

	lines := n.removeMatches()
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}
	seen := map[LineType]int{}
	for _, line := range lines {
		seen[line.Type]++
		if line.Length() != 3 {
			t.Errorf("got line length %d, want 3", line.Length())
		}
	}
	if seen[Horizontal] != 1 || seen[Vertical] != 1 {
		t.Fatalf("got line types %v, want one horizontal and one vertical", seen)
	}
	for _, cell := range [][2]int{{2, 4}, {3, 4}, {4, 4}, {3, 3}, {3, 5}} {
		if n.BlockArray[cell[0]][cell[1]] != nil {
			t.Errorf("tile at %v was not removed", cell)
		}
	}
}

func TestMoveShapeRejectsBoundariesAndOccupiedCells(t *testing.T) {
	n := newTestNLine()
	n.FallingShape = newTestShape(n, 0, 0, oneBlock, Zero)

	n.MoveShapeLeft()
	n.MoveShapeUp()
	if n.FallingShape.Column != 0 || n.FallingShape.Row != 0 {
		t.Fatalf("shape moved outside board to (%d, %d)", n.FallingShape.Column, n.FallingShape.Row)
	}

	addTestTile(n, 1, 0, 2)
	n.MoveShapeRight()
	if n.FallingShape.Column != 0 || n.FallingShape.Row != 0 {
		t.Fatalf("shape moved into occupied cell to (%d, %d)", n.FallingShape.Column, n.FallingShape.Row)
	}

	n.MoveShapeDown()
	if n.FallingShape.Column != 0 || n.FallingShape.Row != 1 {
		t.Fatalf("shape is at (%d, %d), want (0, 1)", n.FallingShape.Column, n.FallingShape.Row)
	}
}

func TestRotateShapeCommitsOnlyLegalRotation(t *testing.T) {
	n := newTestNLine()
	n.FallingShape = newTestShape(n, 4, 4, threeLine, Zero)
	n.RotateShape()
	if n.FallingShape.Orientation != Ninety {
		t.Fatalf("got orientation %v, want %v", n.FallingShape.Orientation, Ninety)
	}
	for _, block := range n.FallingShape.Blocks {
		if block.Column != 4 {
			t.Errorf("rotated block has column %d, want 4", block.Column)
		}
	}

	n.FallingShape = newTestShape(n, 0, 1, threeLine, Ninety)
	n.RotateShape()
	if n.FallingShape.Orientation != Ninety {
		t.Fatalf("illegal rotation changed orientation to %v", n.FallingShape.Orientation)
	}
	for _, block := range n.FallingShape.Blocks {
		if block.Column != 0 {
			t.Errorf("rejected rotation moved block to column %d", block.Column)
		}
	}
}

func TestNewShapeEndsGameWhenSpawnZoneIsFull(t *testing.T) {
	n := newTestNLine()
	delegate := &recordingDelegate{}
	n.Delegate = delegate
	for c := n.cfg.SpawnStart; c <= n.cfg.SpawnEnd; c++ {
		for r := n.cfg.SpawnStart; r <= n.cfg.SpawnEnd; r++ {
			addTestTile(n, c, r, 1)
		}
	}
	n.NextShapes = []*Shape{newTestShape(n, n.cfg.PreviewColumn, n.cfg.PreviewRow, oneBlock, Zero)}

	falling, next := n.NewShape()
	if falling != nil || next != nil {
		t.Fatal("NewShape returned shapes after spawn failure")
	}
	if !n.Over() || delegate.ended != 1 {
		t.Fatalf("game over = %v, end callbacks = %d; want true and 1", n.Over(), delegate.ended)
	}
}

func testLineOfLength(length int) []*Line {
	return []*Line{{Tiles: make([]*TileType, length)}}
}

func TestLetShapeFallAppliesAndResetsStreak(t *testing.T) {
	n := newTestNLine()
	delegate := &recordingDelegate{}
	n.Delegate = delegate
	addTestTile(n, 0, 1, 1)
	addTestTile(n, 0, 2, 1)
	n.FallingShape = newTestShape(n, 0, 0, oneBlock, Zero)

	n.LetShapeFall()
	if n.Score != 50 || n.Streak != 1 || delegate.matched != 1 {
		t.Fatalf("match: score=%d streak=%d callbacks=%d, want 50, 1, 1", n.Score, n.Streak, delegate.matched)
	}

	n.FallingShape = newTestShape(n, 5, 5, oneBlock, Zero)
	n.LetShapeFall()
	if n.Score != 50 || n.Streak != 0 || n.LastScoreGain != 0 || delegate.matched != 1 {
		t.Fatalf("empty placement: score=%d streak=%d gain=%d callbacks=%d, want 50, 0, 0, 1",
			n.Score, n.Streak, n.LastScoreGain, delegate.matched)
	}
}

func TestScoreForLinesRewardsLengthAndStreak(t *testing.T) {
	n := newTestNLine()

	n.scoreForLines(testLineOfLength(3))
	if n.Score != 50 || n.LastScoreGain != 50 || n.Streak != 1 {
		t.Fatalf("first match: score=%d gain=%d streak=%d, want 50, 50, 1", n.Score, n.LastScoreGain, n.Streak)
	}

	n.scoreForLines(testLineOfLength(4))
	if n.Score != 200 || n.LastScoreGain != 150 || n.Streak != 2 {
		t.Fatalf("second match: score=%d gain=%d streak=%d, want 200, 150, 2", n.Score, n.LastScoreGain, n.Streak)
	}

	n.scoreForLines(nil)
	if n.Score != 200 || n.LastScoreGain != 0 || n.Streak != 0 {
		t.Fatalf("empty placement: score=%d gain=%d streak=%d, want 200, 0, 0", n.Score, n.LastScoreGain, n.Streak)
	}
}

func TestScoreForLinesSumsSimultaneousLines(t *testing.T) {
	n := newTestNLine()
	lines := []*Line{{Tiles: make([]*TileType, 3)}, {Tiles: make([]*TileType, 4)}}
	n.scoreForLines(lines)
	if n.Score != 150 || n.LastScoreGain != 150 {
		t.Fatalf("score=%d gain=%d, want 150 and 150", n.Score, n.LastScoreGain)
	}
}

func TestStreakMultiplierCapsAtThree(t *testing.T) {
	want := []float64{1, 1, 1.5, 2, 2.5, 3, 3, 3}
	for streak, expected := range want {
		if got := StreakMultiplier(streak); got != expected {
			t.Errorf("StreakMultiplier(%d) = %v, want %v", streak, got, expected)
		}
	}
}

func TestScoreForLinesAdvancesLevelsAndShapeCap(t *testing.T) {
	n := newTestNLine()
	delegate := &recordingDelegate{}
	n.Delegate = delegate

	n.Score = 950
	n.scoreForLines(testLineOfLength(3))
	if n.Score != 1000 || n.Round != 2 || delegate.leveled != 1 {
		t.Fatalf("score = %d, round = %d, level callbacks = %d; want 1000, 2, 1", n.Score, n.Round, delegate.leveled)
	}

	n.Score = 1950
	n.Streak = 0
	n.scoreForLines(testLineOfLength(3))
	if n.Score != 2050 || n.Round != 3 || n.numShapeTypes != 7 {
		t.Fatalf("score = %d, round = %d, shape cap = %d; want 2050, 3, 7", n.Score, n.Round, n.numShapeTypes)
	}

	n.Round = 6
	n.applyLevelSpec()
	if n.numShapeTypes != 11 {
		t.Fatalf("shape cap = %d, want 11", n.numShapeTypes)
	}
}

func TestScoreForLinesCanAdvanceMultipleLevels(t *testing.T) {
	n := newTestNLine()
	n.Score = 4950
	n.scoreForLines(testLineOfLength(5))
	if n.Score != 5100 || n.Round != 6 {
		t.Fatalf("score=%d round=%d, want 5100 and 6", n.Score, n.Round)
	}
}

func TestNewShapeUsesTwoShapeQueue(t *testing.T) {
	n := newTestNLine()
	n.BeginGame()
	first, second := n.NextShapes[0], n.NextShapes[1]

	falling, next := n.NewShape()
	if falling != first || next != second {
		t.Fatal("falling and next shapes do not follow the preview queue")
	}
	if len(n.NextShapes) != 2 || n.NextShapes[0] != second || n.NextShapes[1] == nil {
		t.Fatalf("invalid queue after spawn: %#v", n.NextShapes)
	}
}

func TestBeginGameResetsBoardAndProgress(t *testing.T) {
	n := newTestNLine()
	delegate := &recordingDelegate{}
	n.Delegate = delegate
	addTestTile(n, 0, 0, 1)
	n.FallingShape = newTestShape(n, 4, 4, oneBlock, Zero)
	n.NextShapes = []*Shape{newTestShape(n, 4, 12, oneBlock, Zero)}
	n.Score = 5000
	n.Round = 8
	n.Streak = 4
	n.LastScoreGain = 300
	n.over = true

	n.BeginGame()
	if n.Over() {
		t.Fatal("game remains over after reset")
	}
	type progressState struct {
		score, round, streak, gain, shapeCap, colors int
	}
	progress := progressState{n.Score, n.Round, n.Streak, n.LastScoreGain, n.numShapeTypes, n.numColors}
	want := progressState{0, 1, 0, 0, 4, 4}
	if progress != want {
		t.Fatalf("unexpected reset progress: got %+v, want %+v", progress, want)
	}
	if n.FallingShape != nil || len(n.NextShapes) != 2 || n.NextShapes[0] == nil || n.NextShapes[1] == nil {
		t.Fatal("reset should clear falling shape and prepare two next shapes")
	}
	if delegate.begun != 1 {
		t.Fatalf("begin callbacks = %d, want 1", delegate.begun)
	}
	for c := range n.cfg.NumColumns {
		for r := range n.cfg.NumRows {
			if n.BlockArray[c][r] != nil {
				t.Fatalf("tile remains at (%d, %d) after reset", c, r)
			}
		}
	}
}
