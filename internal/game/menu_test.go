package game

import "testing"

func TestWrapSelection(t *testing.T) {
	tests := []struct {
		name            string
		current, count  int
		delta, expected int
	}{
		{name: "move down", current: 0, count: 3, delta: 1, expected: 1},
		{name: "move up", current: 1, count: 3, delta: -1, expected: 0},
		{name: "wrap down", current: 2, count: 3, delta: 1, expected: 0},
		{name: "wrap up", current: 0, count: 3, delta: -1, expected: 2},
		{name: "no movement", current: 1, count: 3, delta: 0, expected: 1},
		{name: "empty menu", current: 1, count: 0, delta: 1, expected: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := wrapSelection(tt.current, tt.count, tt.delta); got != tt.expected {
				t.Fatalf("got %d, want %d", got, tt.expected)
			}
		})
	}
}
