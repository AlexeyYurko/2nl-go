package assets

import "testing"

func TestLoadFont(t *testing.T) {
	source, err := LoadFont()
	if err != nil {
		t.Fatalf("LoadFont: %v", err)
	}
	if source == nil {
		t.Fatal("LoadFont returned a nil source")
	}
}
