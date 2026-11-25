package audio

import (
	"sync"
	"time"
)

// Output device selection. Upstream MyGo always plays to the system's
// default output; musme needs to play to the one the listener picked, and to
// say which one it got and at what format. Only the Windows backend can do
// it, so the hooks are per platform and the rest is here.

// Device is an output the system can play to.
type Device struct {
	// ID is the endpoint ID, which stays the same as devices come and go,
	// and across restarts. It is what SetOutputDevice takes.
	ID string
	// Name is what the system calls it, as the listener sees it in
	// Settings.
	Name string
	// Default says the system plays to it when nothing else is asked for.
	Default bool
	// Active says it is plugged in and enabled: a device that is not can
	// still be listed, and asking for it falls back.
	Active bool
}

// Format is what an endpoint renders at, as it reports it: the format the
// system mixes to, not the one asked for. A shared stream is converted to it
// by WASAPI, which is why a 44.1 kHz song plays at a 48 kHz endpoint without
// the app resampling.
type Format struct {
	Rate     int           // frames a second
	Channels int           // samples a frame
	Bits     int           // bits a sample
	Float    bool          // samples are float, not integer
	Latency  time.Duration // the endpoint's own reported latency
}

// OutputStatus is what the output opened, and how.
type OutputStatus struct {
	// Device is the device opened, its ID empty when none did.
	Device Device
	Format Format
	// Err says why the device asked for was not opened, when it was not:
	// the system's default played in its place.
	Err error
	// Pinned says the device opened is the one asked for, not the default.
	Pinned bool
}

var output struct {
	mu     sync.Mutex
	wanted string // the device asked for, "" for the system's default
	status OutputStatus
	// reopen asks the output to open again, for a device just asked for.
	reopen bool
}

// SetOutputDevice asks for the output with this ID, or "" for the system's
// default. It returns an error only when the platform cannot choose at all,
// or has no device with that ID: a device that is refused is not asked for
// afterwards, so a stale ID in the settings cannot leave the output pinned
// to something that is not there.
//
// The output opens the device the next time it opens, which while playing is
// at once: what plays moves to the new device, a buffer later.
func SetOutputDevice(id string) error {
	if err := setOutputDevice(id); err != nil {
		return err
	}
	output.mu.Lock()
	changed := output.wanted != id
	output.wanted = id
	if changed {
		output.reopen = true
	}
	output.mu.Unlock()
	if changed {
		wakeOutputForDevice()
	}
	return nil
}

// OutputDevice returns the ID asked for, "" for the system's default.
func OutputDevice() string {
	output.mu.Lock()
	defer output.mu.Unlock()
	return output.wanted
}

// Output returns the device the output opened, the format it renders at, and
// why the device asked for was not the one opened.
func Output() OutputStatus {
	output.mu.Lock()
	defer output.mu.Unlock()
	return output.status
}

// setStatus records what the output opened. The platform backends call it as
// they open a device.
func setStatus(s OutputStatus) {
	output.mu.Lock()
	output.status = s
	output.mu.Unlock()
}

// takeReopen reports whether a device was just asked for, and clears it.
func takeReopen() bool {
	output.mu.Lock()
	defer output.mu.Unlock()
	reopen := output.reopen
	output.reopen = false
	return reopen
}
