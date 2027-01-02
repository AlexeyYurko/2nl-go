package game

import (
	"2nline/internal/assets"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestFontFacesMeasureText(t *testing.T) {
	fonts, err := assets.LoadFonts()
	if err != nil {
		t.Fatalf("LoadFonts: %v", err)
	}
	faces := []text.Face{
		newFontFace(fonts.Regular, 16),
		newFontFace(fonts.Bold, 16),
		newFontFace(fonts.Bold, 32),
		newFontFace(fonts.Bold, 11),
	}
	for i, face := range faces {
		width, _ := text.Measure("2NLINE Привет", face, 0)
		if width <= 0 {
			t.Errorf("face %d measured text width %v, want positive", i, width)
		}
		if face.Metrics().HAscent <= 0 {
			t.Errorf("face %d has invalid ascent %v", i, face.Metrics().HAscent)
		}
	}
}
