package game

import (
	"2nline/internal/assets"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestFontFacesMeasureText(t *testing.T) {
	source, err := assets.LoadFont()
	if err != nil {
		t.Fatalf("LoadFont: %v", err)
	}
	faces := []text.Face{
		newFontFace(source, 16, 400),
		newFontFace(source, 16, 600),
		newFontFace(source, 32, 600),
		newFontFace(source, 11, 600),
	}
	for i, face := range faces {
		width, _ := text.Measure("2NLINE", face, 0)
		if width <= 0 {
			t.Errorf("face %d measured text width %v, want positive", i, width)
		}
		if face.Metrics().HAscent <= 0 {
			t.Errorf("face %d has invalid ascent %v", i, face.Metrics().HAscent)
		}
	}
}
