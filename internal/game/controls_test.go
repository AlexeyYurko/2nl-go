package game

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestDefaultKeyBindingsAreCompleteAndUnique(t *testing.T) {
	bindings := defaultKeyBindings()
	if got := loadKeyBindings(nil); !reflect.DeepEqual(got, bindings) {
		t.Fatalf("missing stored bindings: got %v, want defaults %v", got, bindings)
	}
	if len(bindings) != len(controlDefinitions) {
		t.Fatalf("got %d bindings, want %d", len(bindings), len(controlDefinitions))
	}
	used := map[ebiten.Key]bool{}
	for _, def := range controlDefinitions {
		key := bindings.key(def.action)
		if key != def.defaultKey {
			t.Errorf("%s: got %s, want %s", def.label, key, def.defaultKey)
		}
		if used[key] {
			t.Errorf("key %s is assigned more than once", key)
		}
		used[key] = true
	}
}

func TestKeyBindingsSerializationRoundTrip(t *testing.T) {
	want := defaultKeyBindings()
	want[controlMoveLeft] = ebiten.KeyA
	want[controlMoveRight] = ebiten.KeyD
	want[controlMoveUp] = ebiten.KeyW
	want[controlMoveDown] = ebiten.KeyS

	got := loadKeyBindings(want.serialize())
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLoadKeyBindingsRejectsInvalidMaps(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]string)
	}{
		{name: "missing action", mutate: func(stored map[string]string) { delete(stored, "rotate") }},
		{name: "unknown key", mutate: func(stored map[string]string) { stored["rotate"] = "NotAKey" }},
		{name: "duplicate key", mutate: func(stored map[string]string) { stored["rotate"] = "ArrowLeft" }},
		{name: "reserved key", mutate: func(stored map[string]string) { stored["rotate"] = "Enter" }},
		{name: "fullscreen shortcut", mutate: func(stored map[string]string) { stored["rotate"] = "F11" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaults := defaultKeyBindings()
			stored := defaults.serialize()
			tt.mutate(stored)
			if got := loadKeyBindings(stored); !reflect.DeepEqual(got, defaults) {
				t.Fatalf("got %v, want defaults %v", got, defaults)
			}
		})
	}
}

func TestKeyBindingConflict(t *testing.T) {
	bindings := defaultKeyBindings()
	conflict, ok := bindings.conflict(controlRotate, ebiten.KeyArrowLeft)
	if !ok || conflict.action != controlMoveLeft {
		t.Fatalf("got conflict %+v and %v, want move left and true", conflict, ok)
	}
	if _, ok := bindings.conflict(controlMoveLeft, ebiten.KeyArrowLeft); ok {
		t.Fatal("current action conflicts with its own key")
	}
	if _, ok := bindings.conflict(controlRotate, ebiten.KeyQ); ok {
		t.Fatal("unused key reported as a conflict")
	}
}
