package sfx

import "testing"

func TestSetVolumePercent(t *testing.T) {
	s := &SFX{}
	s.SetVolumePercent(35)
	if got := s.VolumePercent(); got != 35 {
		t.Fatalf("volume = %d%%, want 35%%", got)
	}
	s.SetVolumePercent(-1)
	if got := s.VolumePercent(); got != 0 {
		t.Fatalf("volume = %d%%, want 0%%", got)
	}
	s.SetVolumePercent(101)
	if got := s.VolumePercent(); got != 100 {
		t.Fatalf("volume = %d%%, want 100%%", got)
	}
}

func TestAdjustVolumeClampsToValidRange(t *testing.T) {
	s := &SFX{volume: 0.5}
	s.AdjustVolume(0.1)
	if got := s.VolumePercent(); got != 60 {
		t.Fatalf("volume = %d%%, want 60%%", got)
	}
	s.AdjustVolume(-2)
	if got := s.VolumePercent(); got != 0 {
		t.Fatalf("volume = %d%%, want 0%%", got)
	}
	s.AdjustVolume(2)
	if got := s.VolumePercent(); got != 100 {
		t.Fatalf("volume = %d%%, want 100%%", got)
	}
}
