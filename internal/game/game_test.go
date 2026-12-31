package game

import "testing"

func TestLevelProgress(t *testing.T) {
	tests := []struct {
		name            string
		score, round    int
		threshold       int
		current, needed int
	}{
		{name: "new game", score: 0, round: 1, threshold: 1000, current: 0, needed: 1000},
		{name: "partway", score: 250, round: 1, threshold: 1000, current: 250, needed: 1000},
		{name: "later round", score: 2250, round: 3, threshold: 1000, current: 250, needed: 1000},
		{name: "clamped high", score: 1500, round: 1, threshold: 1000, current: 1000, needed: 1000},
		{name: "clamped low", score: 0, round: 3, threshold: 1000, current: 0, needed: 1000},
		{name: "disabled", score: 100, round: 1, threshold: 0, current: 0, needed: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current, needed := levelProgress(tt.score, tt.round, tt.threshold)
			if current != tt.current || needed != tt.needed {
				t.Fatalf("got %d/%d, want %d/%d", current, needed, tt.current, tt.needed)
			}
		})
	}
}
