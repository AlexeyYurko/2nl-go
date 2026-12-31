package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const defaultSoundVolume = 100

type Options struct {
	SoundVolume int               `json:"sound_volume"`
	TileLabels  bool              `json:"tile_labels"`
	Fullscreen  bool              `json:"fullscreen"`
	KeyBindings map[string]string `json:"key_bindings,omitempty"`
	path        string
}

type diskOptions struct {
	SoundVolume *int              `json:"sound_volume"`
	TileLabels  *bool             `json:"tile_labels"`
	Fullscreen  *bool             `json:"fullscreen"`
	KeyBindings map[string]string `json:"key_bindings"`
}

func defaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "2nl-go", "settings.json")
}

// Load returns usable defaults alongside an error for unreadable or invalid files.
func Load() (*Options, error) {
	return loadFile(defaultPath())
}

func loadFile(path string) (*Options, error) {
	opts := &Options{SoundVolume: defaultSoundVolume, path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return opts, nil
		}
		return opts, fmt.Errorf("read %s: %w", path, err)
	}
	var stored diskOptions
	if err := json.Unmarshal(data, &stored); err != nil {
		return opts, fmt.Errorf("parse %s: %w", path, err)
	}
	if stored.SoundVolume != nil {
		if *stored.SoundVolume < 0 || *stored.SoundVolume > 100 {
			return opts, fmt.Errorf("parse %s: sound volume %d is outside 0..100", path, *stored.SoundVolume)
		}
		opts.SoundVolume = *stored.SoundVolume
	}
	if stored.TileLabels != nil {
		opts.TileLabels = *stored.TileLabels
	}
	if stored.Fullscreen != nil {
		opts.Fullscreen = *stored.Fullscreen
	}
	opts.KeyBindings = stored.KeyBindings
	return opts, nil
}

func (o *Options) Save() error {
	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(o.path), 0o755); err != nil {
		return err
	}
	tmp := o.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, o.path)
}
