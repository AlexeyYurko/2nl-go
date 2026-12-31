package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReturnsDefaultsWhenFileDoesNotExist(t *testing.T) {
	opts, err := loadFile(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if opts.SoundVolume != 100 || opts.TileLabels {
		t.Fatalf("got %+v, want volume 100 and labels disabled", opts)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	opts := &Options{
		SoundVolume: 35,
		TileLabels:  true,
		Fullscreen:  true,
		KeyBindings: map[string]string{"move_left": "A", "rotate": "R"},
		path:        path,
	}
	if err := opts.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded, err := loadFile(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.SoundVolume != 35 || !loaded.TileLabels || !loaded.Fullscreen ||
		loaded.KeyBindings["move_left"] != "A" || loaded.KeyBindings["rotate"] != "R" {
		t.Fatalf("got %+v, want saved volume, labels, and key bindings", loaded)
	}
}

func TestLoadKeepsDefaultsForMissingFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"tile_labels":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	opts, err := loadFile(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if opts.SoundVolume != 100 || !opts.TileLabels {
		t.Fatalf("got %+v, want default volume and enabled labels", opts)
	}
}

func TestLoadReturnsDefaultsForInvalidData(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "invalid JSON", data: `{`},
		{name: "volume too low", data: `{"sound_volume":-1}`},
		{name: "volume too high", data: `{"sound_volume":101}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(tt.data), 0o600); err != nil {
				t.Fatal(err)
			}
			opts, err := loadFile(path)
			if err == nil {
				t.Fatal("expected an error")
			}
			if opts.SoundVolume != 100 || opts.TileLabels {
				t.Fatalf("got %+v, want usable defaults", opts)
			}
		})
	}
}
