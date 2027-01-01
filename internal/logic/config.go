package logic

import (
	"math/rand"
	"time"
)

// MinLineLength is the number of matching tiles required to clear a line.
const MinLineLength = 3

const (
	minSecondsPerShape = 6.0
	lateRoundSpeedStep = 0.25
)

var earlyRoundSeconds = [...]float64{20, 18, 16, 14, 13, 12, 11, 10, 9, 8}

type Config struct {
	NumColumns, NumRows           int
	StartingColumn, StartingRow   int
	PreviewColumn, PreviewRow     int
	SpawnStart, SpawnEnd          int
	PointsPerLine, LevelThreshold int
	RNG                           *rand.Rand
}

type LevelSpec struct {
	SecondsPerShape float64
	NumColors       int
	NumShapeTypes   int
}

func LevelSpecForRound(round int) LevelSpec {
	if round < 1 {
		round = 1
	}
	spec := LevelSpec{NumColors: 4, NumShapeTypes: 4}
	if round >= 5 {
		spec.NumColors = 5
	}
	if round >= 9 {
		spec.NumColors = 6
	}
	if round >= 3 {
		spec.NumShapeTypes = 7
	}
	if round >= 6 {
		spec.NumShapeTypes = 11
	}
	if round <= len(earlyRoundSeconds) {
		spec.SecondsPerShape = earlyRoundSeconds[round-1]
	} else {
		spec.SecondsPerShape = max(
			minSecondsPerShape,
			earlyRoundSeconds[len(earlyRoundSeconds)-1]-lateRoundSpeedStep*float64(round-len(earlyRoundSeconds)),
		)
	}
	return spec
}

func DefaultConfig() Config {
	return Config{
		NumColumns:     10,
		NumRows:        10,
		StartingColumn: 4,
		StartingRow:    4,
		PreviewColumn:  4,
		PreviewRow:     12,
		SpawnStart:     3,
		SpawnEnd:       6,
		PointsPerLine:  50,
		LevelThreshold: 1000,
		RNG:            rand.New(rand.NewSource(time.Now().UnixNano())), //nolint:gosec // game RNG, not security-sensitive
	}
}
