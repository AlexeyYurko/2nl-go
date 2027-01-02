package assets

import "testing"

func TestLoadFonts(t *testing.T) {
	fonts, err := LoadFonts()
	if err != nil {
		t.Fatalf("LoadFonts: %v", err)
	}
	if fonts.Regular == nil || fonts.Bold == nil {
		t.Fatal("LoadFonts returned a nil regular or bold source")
	}
}
