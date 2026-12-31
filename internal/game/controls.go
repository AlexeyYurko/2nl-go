package game

import "github.com/hajimehoshi/ebiten/v2"

type controlAction int

const (
	controlMoveLeft controlAction = iota
	controlMoveRight
	controlMoveUp
	controlMoveDown
	controlRotate
	controlSettle
	controlShiftColors
	controlPause
)

type controlDefinition struct {
	action     controlAction
	label      string
	setting    string
	defaultKey ebiten.Key
}

var controlDefinitions = []controlDefinition{
	{action: controlMoveLeft, label: "Move left", setting: "move_left", defaultKey: ebiten.KeyArrowLeft},
	{action: controlMoveRight, label: "Move right", setting: "move_right", defaultKey: ebiten.KeyArrowRight},
	{action: controlMoveUp, label: "Move up", setting: "move_up", defaultKey: ebiten.KeyArrowUp},
	{action: controlMoveDown, label: "Move down", setting: "move_down", defaultKey: ebiten.KeyArrowDown},
	{action: controlRotate, label: "Rotate", setting: "rotate", defaultKey: ebiten.KeyR},
	{action: controlSettle, label: "Settle shape", setting: "settle", defaultKey: ebiten.KeySpace},
	{action: controlShiftColors, label: "Shift colors", setting: "shift_colors", defaultKey: ebiten.KeyC},
	{action: controlPause, label: "Pause", setting: "pause", defaultKey: ebiten.KeyP},
}

type keyBindings map[controlAction]ebiten.Key

func defaultKeyBindings() keyBindings {
	bindings := keyBindings{}
	for _, def := range controlDefinitions {
		bindings[def.action] = def.defaultKey
	}
	return bindings
}

func loadKeyBindings(stored map[string]string) keyBindings {
	defaults := defaultKeyBindings()
	if len(stored) == 0 {
		return defaults
	}
	bindings := keyBindings{}
	used := map[ebiten.Key]bool{}
	for _, def := range controlDefinitions {
		name, ok := stored[def.setting]
		if !ok {
			return defaults
		}
		var key ebiten.Key
		if err := key.UnmarshalText([]byte(name)); err != nil || reservedBindingKey(key) || used[key] {
			return defaults
		}
		bindings[def.action] = key
		used[key] = true
	}
	return bindings
}

func (b keyBindings) key(action controlAction) ebiten.Key {
	return b[action]
}

func (b keyBindings) serialize() map[string]string {
	stored := make(map[string]string, len(controlDefinitions))
	for _, def := range controlDefinitions {
		stored[def.setting] = b.key(def.action).String()
	}
	return stored
}

func (b keyBindings) conflict(action controlAction, key ebiten.Key) (controlDefinition, bool) {
	for _, def := range controlDefinitions {
		if def.action != action && b.key(def.action) == key {
			return def, true
		}
	}
	return controlDefinition{}, false
}

func reservedBindingKey(key ebiten.Key) bool {
	switch key {
	case ebiten.KeyEnter, ebiten.KeyNumpadEnter, ebiten.KeyEscape,
		ebiten.KeyN, ebiten.KeyV, ebiten.KeyMinus, ebiten.KeyEqual, ebiten.KeyF11:
		return true
	default:
		return false
	}
}
