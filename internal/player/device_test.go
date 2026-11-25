package player

import (
	"testing"
	"time"
)

// waitOutput plays until the output reports what the test expects, and
// returns the metrics it read. A device opens on the mixer's own goroutine,
// and one left open by an earlier test closes on its own time, so waiting for
// the state rather than for a time is the only thing that is not a guess. It
// fails with what the output did report, which is what a reader needs.
func waitOutput(t *testing.T, ch chan func(), p *Player, what string, ok func(Metrics) bool) Metrics {
	t.Helper()
	var m Metrics
	for deadline := time.Now().Add(2 * time.Second); ; {
		run(t, ch, 20*time.Millisecond)
		m = p.Metrics()
		if ok(m) {
			return m
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: open %v, pinned %v, name %q, device error %q, frames %d",
				what, m.DeviceOpen, m.DevicePinned, m.DeviceName, m.DeviceErr, m.DecodedFrames)
		}
	}
}

// The outputs this machine has, or a skip where it has none to choose
// between: a test runner without a sound card is not a failure.
func outputsOrSkip(t *testing.T) []AudioDevice {
	t.Helper()
	if Outputs == nil {
		t.Skip("this platform cannot choose an output")
	}
	devs := AudioDevices()
	if len(devs) == 0 {
		t.Skip("no output devices")
	}
	return devs
}

// The outputs are listed with the system's default among them, named, and
// with the ID that choosing one takes.
func TestAudioDevicesListed(t *testing.T) {
	devs := outputsOrSkip(t)
	var def *AudioDevice
	for i := range devs {
		d := devs[i]
		if d.ID == "" {
			t.Errorf("device %q has no ID", d.Name)
		}
		if d.Name == "" {
			t.Errorf("device %s has no name", d.ID)
		}
		if d.Default {
			def = &devs[i]
		}
	}
	if def == nil {
		t.Error("no device says it is the default")
	}
	// The default comes first, as Settings shows it.
	if !devs[0].Default {
		t.Errorf("the first device %q is not the default", devs[0].Name)
	}
	for _, d := range devs {
		t.Logf("%s%s", d.Name, map[bool]string{true: " (default)"}[d.Default])
	}
}

// Asking for a device that does not exist says so, rather than quietly
// playing to the default and leaving the settings pointing at nothing.
func TestSetAudioDeviceRejectsUnknown(t *testing.T) {
	outputsOrSkip(t)
	if err := SetAudioDevice("{0.0.0.00000000}.{00000000-0000-0000-0000-000000000000}"); err == nil {
		t.Error("accepted a device that does not exist")
	}
	if err := SetAudioDevice(""); err != nil {
		t.Errorf("the system's default was refused: %v", err)
	}
}

// Playing to a device asked for opens that device, and says which it got and
// what the endpoint renders at, rather than leaving the caller to guess.
func TestPlayToChosenDevice(t *testing.T) {
	devs := outputsOrSkip(t)
	chosen := devs[0]
	t.Cleanup(func() { SetAudioDevice("") })

	if err := SetAudioDevice(chosen.ID); err != nil {
		t.Fatalf("choosing %q: %v", chosen.Name, err)
	}

	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	m := waitOutput(t, ch, p, "the device did not open pinned", func(m Metrics) bool {
		return m.DeviceOpen && m.DecodedFrames > 0 && m.DevicePinned && m.DeviceName == chosen.Name
	})
	if !m.DeviceOpen {
		t.Fatalf("the device did not open: %q", m.DeviceErr)
	}
	if m.DecodedFrames == 0 {
		t.Fatal("the mixer took no frames")
	}
	if m.DeviceName == "" {
		t.Error("the output did not say which device it opened")
	}
	if m.DeviceName != chosen.Name {
		t.Errorf("opened %q, asked for %q", m.DeviceName, chosen.Name)
	}
	if !m.DevicePinned {
		t.Error("playing to a device asked for, and not pinned")
	}
	// The endpoint reports what it renders at, which is what the lyrics and
	// the spectrum are timed against.
	if m.DeviceFormat.Rate == 0 || m.DeviceFormat.Channels == 0 {
		t.Errorf("the endpoint gave no format: %+v", m.DeviceFormat)
	}
	t.Logf("opened %q at %d Hz, %d channels, %d bits, float %v",
		m.DeviceName, m.DeviceFormat.Rate, m.DeviceFormat.Channels, m.DeviceFormat.Bits, m.DeviceFormat.Float)
}

// Going back to the system's default un-pins the output, so it follows the
// default again as it did before anything was chosen.
func TestPlayToSystemDefault(t *testing.T) {
	devs := outputsOrSkip(t)
	// Pin one first: the mixer keeps a device open for a few seconds after
	// it stops, so only a change of device makes it open again, and the
	// status it reports is the one from that open.
	if err := SetAudioDevice(devs[0].ID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { SetAudioDevice("") })
	if err := SetAudioDevice(""); err != nil {
		t.Fatal(err)
	}

	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	m := waitOutput(t, ch, p, "the default device did not open unpinned", func(m Metrics) bool {
		return m.DeviceOpen && m.DecodedFrames > 0 && m.DeviceName != "" && !m.DevicePinned
	})
	if !m.DeviceOpen {
		t.Fatalf("the default device did not open: %q", m.DeviceErr)
	}
	if m.DevicePinned {
		t.Error("playing to the default, and pinned")
	}
	if m.DeviceName == "" {
		t.Error("the default output did not say which device it opened")
	}
}

// Choosing another device while music plays moves what plays to it, rather
// than waiting for the next song.
func TestSwitchDeviceWhilePlaying(t *testing.T) {
	devs := outputsOrSkip(t)
	if len(devs) < 2 {
		t.Skip("only one output device, so nothing to switch to")
	}
	t.Cleanup(func() { SetAudioDevice("") })
	if err := SetAudioDevice(devs[0].ID); err != nil {
		t.Fatal(err)
	}
	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	run(t, ch, 500*time.Millisecond)
	first := p.Metrics()
	if !first.DeviceOpen {
		t.Fatalf("did not open: %q", first.DeviceErr)
	}

	if err := SetAudioDevice(devs[1].ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the output did not move to the other device", func() bool {
		run(t, ch, 100*time.Millisecond)
		m := p.Metrics()
		return m.DeviceOpen && m.DeviceName == devs[1].Name
	})
	// And it plays on, rather than stopping over the move.
	if !p.Playing() {
		t.Error("stopped playing over the switch")
	}
	before := p.Metrics().DecodedFrames
	run(t, ch, 300*time.Millisecond)
	if p.Metrics().DecodedFrames <= before {
		t.Error("the mixer took no frames after the switch")
	}
}
