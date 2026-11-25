package player

// Output device choice, as the player asks for it. What a platform can do
// differs: Windows can list the outputs and play to the one picked, and the
// others play to whatever the system defaults to. The player and the views
// only see this, so no Windows detail reaches them.

// AudioDevice is an output the system can play to.
type AudioDevice struct {
	// ID is the endpoint ID: the same across restarts, and what SetOutput
	// takes.
	ID string
	// Name is what the system calls it, as the listener sees it in
	// Settings.
	Name string
	// Default says the system plays to it when nothing else is asked for.
	Default bool
}

// AudioFormat is what an output renders at, as the endpoint reports it. A
// shared stream is converted to this, so it can differ from what the song
// holds: a 44.1 kHz file plays at a 48 kHz endpoint without the app
// resampling.
type AudioFormat struct {
	Rate     int  // frames a second
	Channels int  // samples a frame
	Bits     int  // bits a sample
	Float    bool // samples are float, not integer
}

// AudioOutput is what the output opened, and how.
type AudioOutput struct {
	// Device is the device open, its ID empty until one opens.
	Device AudioDevice
	Format AudioFormat
	// Err says why the device asked for was not the one opened: the
	// system's default played in its place.
	Err string
	// Pinned says the device open is the one asked for, not the default.
	Pinned bool
}

// AudioDeviceManager is what a platform offers for choosing an output.
type AudioDeviceManager interface {
	// Devices lists the outputs, the system's default first.
	Devices() ([]AudioDevice, error)
	// SetOutput asks for the device with this ID, or "" for the system's
	// default. It takes effect as the output next opens, which while
	// playing is at once.
	SetOutput(id string) error
	// Output reports the device open, the format it renders at, and why
	// the device asked for was not the one opened.
	Output() AudioOutput
}

// Outputs is the manager the platform provides, or nil where the system
// offers no way to choose: there the views show no device picker rather than
// one that does nothing.
var Outputs AudioDeviceManager

// AudioDevices lists the outputs, the system's default first, or none where
// the platform cannot choose.
func AudioDevices() []AudioDevice {
	if Outputs == nil {
		return nil
	}
	devs, err := Outputs.Devices()
	if err != nil {
		return nil
	}
	return devs
}

// SetAudioDevice asks for an output, "" for the system's default. It reports
// an error only when the platform cannot choose at all.
func SetAudioDevice(id string) error {
	if Outputs == nil {
		if id == "" {
			return nil
		}
		return errNoDeviceChoice
	}
	return Outputs.SetOutput(id)
}

// CurrentAudioOutput returns what the output opened, or the zero value before
// one opens.
func CurrentAudioOutput() AudioOutput {
	if Outputs == nil {
		return AudioOutput{}
	}
	return Outputs.Output()
}
