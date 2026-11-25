//go:build !(windows && (amd64 || arm64))

package audio

import "errors"

// Device selection is Windows's for now. Everywhere else the output plays to
// whatever the system defaults to, which asking for "" still means.

var errNoDeviceChoice = errors.New("audio: choosing an output device is not supported on this platform")

// setOutputDevice accepts the system's default, and says so when another
// device is asked for, rather than pretending it switched.
func setOutputDevice(id string) error {
	if id == "" {
		return nil
	}
	return errNoDeviceChoice
}

// wakeOutputForDevice does nothing: nothing opens a chosen device here.
func wakeOutputForDevice() {}

// Devices returns no devices, and says choosing one is unsupported.
func Devices() ([]Device, error) { return nil, errNoDeviceChoice }
