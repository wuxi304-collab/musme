package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"musme/internal/music"
	"musme/internal/player"
)

// A container suffix never promotes a source's undeclared quality to lossless.
func TestSignalQualityUsesOnlySourceDeclaration(t *testing.T) {
	for _, typ := range []string{"flac", "wav"} {
		st := &music.Stream{URL: "track." + typ, Type: typ}
		if got := qualityLabel(st); got != T("Unknown") {
			t.Errorf("%s quality = %q, want Unknown", typ, got)
		}
		st.Quality = "lossless"
		if got := qualityLabel(st); got != T("Lossless") {
			t.Errorf("declared %s quality = %q, want Lossless", typ, got)
		}
	}
	if got := qualityLabel(nil); got != T("Unknown") {
		t.Errorf("missing stream quality = %q, want Unknown", got)
	}
}

// Before decoding, Signal distinguishes unavailable measurements from zero.
func TestSignalUnknownBeforeDecoding(t *testing.T) {
	m := player.Metrics{
		DeviceName:   "Speakers",
		DeviceFormat: player.AudioFormat{Rate: 48000, Channels: 2, Bits: 16},
	}
	rows := signalFields(m, &music.Stream{Type: "flac"}, "fake", false)
	for _, name := range []string{"Decoded PCM", "Resampling", "Output API", "Negotiated format", "Device", "Device selection", "Decoded frames", "Underruns", "Measured peak", "Output error"} {
		if got := signalValue(rows, name); got != T("Unknown") {
			t.Errorf("%s = %q, want Unknown", name, got)
		}
	}
	if got := signalValue(rows, "Source container"); got != "flac" {
		t.Errorf("source container = %q, want flac", got)
	}
}

// Decoded measurements describe this playback, including endpoint conversion and measured silence.
func TestSignalMeasuredPlayback(t *testing.T) {
	m := player.Metrics{
		Track: "Northern Lights", Playing: true, DecodedFrames: 48000,
		SampleRate: 48000, Channels: 2,
		DeviceName: "Speakers", DevicePinned: true,
		DeviceFormat: player.AudioFormat{Rate: 44100, Channels: 2, Bits: 16},
	}
	st := &music.Stream{Type: "flac", Quality: "lossless", BitRate: 1411}
	rows := signalFields(m, st, "fake", false)
	want := map[string]string{
		"Status":            T("Playing"),
		"Declared quality":  T("Lossless"),
		"Declared bitrate":  "1411 kb/s",
		"Decoded PCM":       "48 kHz · 2 ch · float32",
		"Resampling":        Tf("Endpoint conversion: %s → %s", "48 kHz", "44.1 kHz"),
		"Negotiated format": "44.1 kHz · 16-bit integer · 2 ch",
		"Device":            "Speakers",
		"Device selection":  T("Selected output"),
		"Exclusive mode":    T("Not supported"),
		"Decoded frames":    "48000",
		"Underruns":         "0",
		"Measured peak":     T("0% (measured silence)"),
		"Output error":      T("None"),
	}
	for name, value := range want {
		if got := signalValue(rows, name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if got := signalValue(rows, "Output API"); got == T("Unknown") {
		t.Error("decoded local playback has no output API")
	}
	m.Peak = 0.5
	if got := signalValue(signalFields(m, st, "fake", false), "Measured peak"); got != "50.0% · -6.0 dBFS" {
		t.Errorf("measured peak = %q", got)
	}
}

// A remote source's transport metrics are not local PCM or endpoint evidence.
func TestSignalRemoteDoesNotClaimLocalOutput(t *testing.T) {
	m := player.Metrics{Track: "Remote Song", Playing: true, DecodedFrames: 48000, SampleRate: 48000, Channels: 2}
	rows := signalFields(m, &music.Stream{Type: "flac"}, "remote", true)
	if got := signalValue(rows, "Output API"); got != T("Remote source") {
		t.Errorf("output API = %q, want Remote source", got)
	}
	for _, name := range []string{"Decoded PCM", "Resampling", "Negotiated format", "Device", "Device selection", "Decoded frames", "Underruns", "Measured peak", "Output error"} {
		if got := signalValue(rows, name); got != T("Unknown") {
			t.Errorf("remote %s = %q, want Unknown", name, got)
		}
	}
}

// Home Signal, player Signal and volume open one at a time without changing the volume.
func TestSignalPopoversAreExclusive(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("7", "宝船")})
	a.pl.SetLyrics(nil)
	a.volume = 0.63
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Signal"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.homeSignalOpen || a.signalOpen || a.volumeOpen {
		t.Fatalf("home=%v player=%v volume=%v", a.homeSignalOpen, a.signalOpen, a.volumeOpen)
	}
	for _, label := range []string{"Status", "Track", "Decoded PCM"} {
		r, ok := tt.Find(label)
		if !ok || r.H <= 0 || r.Y+r.H > 800.5 {
			t.Errorf("Signal field %q is not visible: %v, present=%v", label, r, ok)
		}
	}
	if err := tt.Click("Open Signal"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeSignalOpen || !a.signalOpen || a.volumeOpen {
		t.Fatalf("home=%v player=%v volume=%v", a.homeSignalOpen, a.signalOpen, a.volumeOpen)
	}
	if err := tt.Click("Volume"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeSignalOpen || a.signalOpen || !a.volumeOpen || a.volume != 0.63 {
		t.Fatalf("home=%v player=%v volume=%v level=%v", a.homeSignalOpen, a.signalOpen, a.volumeOpen, a.volume)
	}
	if err := tt.Click("Open Signal"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if a.homeSignalOpen || !a.signalOpen || a.volumeOpen || a.volume != 0.63 {
		t.Fatalf("home=%v player=%v volume=%v level=%v", a.homeSignalOpen, a.signalOpen, a.volumeOpen, a.volume)
	}
	if err := tt.Click("Output Settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.signalOpen || a.homeSignalOpen || a.settingsPage != "playback" {
		t.Fatalf("output route: home=%v player=%v settings=%q", a.homeSignalOpen, a.signalOpen, a.settingsPage)
	}
	if err := tt.Click("Open Signal"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.signalOpen {
		t.Fatal("player Signal did not close")
	}
}

func signalValue(rows []signalField, name string) string {
	for _, row := range rows {
		if row.name == name {
			return row.value
		}
	}
	return "<missing>"
}
