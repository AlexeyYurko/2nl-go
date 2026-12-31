package logic

import "testing"

func TestLevelSpecUsesGentleTimingCurve(t *testing.T) {
	want := []float64{20, 18, 16, 14, 13, 12, 11, 10, 9, 8}
	for i, expected := range want {
		round := i + 1
		if got := LevelSpecForRound(round).SecondsPerShape; got != expected {
			t.Errorf("round %d: seconds = %v, want %v", round, got, expected)
		}
	}

	previous := 8.0
	for round := 11; round <= 100; round++ {
		got := LevelSpecForRound(round).SecondsPerShape
		if got > previous {
			t.Fatalf("round %d increased timer from %v to %v", round, previous, got)
		}
		if got < minSecondsPerShape {
			t.Fatalf("round %d: seconds = %v, below minimum %v", round, got, minSecondsPerShape)
		}
		previous = got
	}
	if got := LevelSpecForRound(18).SecondsPerShape; got != 6 {
		t.Fatalf("round 18: seconds = %v, want 6", got)
	}
	if got := LevelSpecForRound(0).SecondsPerShape; got != 20 {
		t.Fatalf("invalid round: seconds = %v, want 20", got)
	}
}

func TestLevelSpecUnlocksColorsAndShapes(t *testing.T) {
	tests := []struct {
		round      int
		colors     int
		shapeTypes int
	}{
		{round: 1, colors: 4, shapeTypes: 4},
		{round: 3, colors: 4, shapeTypes: 7},
		{round: 5, colors: 5, shapeTypes: 7},
		{round: 6, colors: 5, shapeTypes: 11},
		{round: 9, colors: 6, shapeTypes: 11},
	}
	for _, tt := range tests {
		spec := LevelSpecForRound(tt.round)
		if spec.NumColors != tt.colors || spec.NumShapeTypes != tt.shapeTypes {
			t.Errorf("round %d: got %d colors and %d shapes, want %d and %d",
				tt.round, spec.NumColors, spec.NumShapeTypes, tt.colors, tt.shapeTypes)
		}
	}
}

func TestRandomShapeRespectsColorLimit(t *testing.T) {
	n := newTestNLine()
	for _, round := range []int{1, 5, 9} {
		n.Round = round
		n.applyLevelSpec()
		for range 100 {
			shape := n.randomShape(n.cfg.PreviewColumn, n.cfg.PreviewRow)
			for _, block := range shape.Blocks {
				if block.Tile < 1 || block.Tile > n.numColors {
					t.Fatalf("round %d generated color %d, want 1..%d", round, block.Tile, n.numColors)
				}
			}
		}
	}
}
