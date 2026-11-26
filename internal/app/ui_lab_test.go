package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
)

// Lab switches apply immediately, and reset leaves playback and safety settings alone.
func TestLabSwitchAndScopedReset(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.settingsPage = "experiments"
	a.settings.Volume, a.settings.AudioDevice, a.settings.LyricOffset = 0.37, "device-7", 250
	tt := ui.NewTester(a.settingsView, 780, 900)
	settled(tt)
	if !tt.HasText("Demo data only. Nothing is sent to the audio engine.") {
		t.Fatal("the synthetic preview is not labeled as demo data")
	}
	if r, ok := tt.Find("Demo Preview"); !ok || r.Y < 0 || r.Y+r.H > 900 {
		t.Fatalf("the narrow Lab preview is outside the first screen: %v, visible=%v", r, ok)
	}
	clickSettingRole(t, tt, ui.RoleSwitch, "Energy Saver")
	tt.Frame()
	if !a.settings.LowPower {
		t.Fatal("Energy Saver did not apply")
	}
	if pulse, ok := tt.AccessByRole(ui.RoleSwitch, "Smoke on the Progress Bar"); !ok || !pulse.Disabled {
		t.Fatal("Energy Saver left a decorative effect enabled")
	}
	if err := tt.Click("Restore Lab Defaults"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.LowPower || a.settings.Smoke || a.settings.Fog || a.settings.GrowFromCover || a.settings.StageSparks {
		t.Fatal("Lab reset left an experiment enabled")
	}
	if a.settings.Volume != 0.37 || a.settings.AudioDevice != "device-7" || a.settings.LyricOffset != 250 {
		t.Fatal("Lab reset changed playback or safety settings")
	}
}
