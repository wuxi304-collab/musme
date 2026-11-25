//go:build windows && (amd64 || arm64)

package player

import (
	"errors"

	"github.com/egoist/mygo/audio"
)

// windowsOutputs is MyGo's WASAPI backend, which musme patches to choose a
// device: see scripts/patch-mygo-audio.sh.

var errNoDeviceChoice = errors.New("player: choosing an output device is not supported on this platform")

type windowsOutputs struct{}

func (windowsOutputs) Devices() ([]AudioDevice, error) {
	devs, err := audio.Devices()
	if err != nil {
		return nil, err
	}
	out := make([]AudioDevice, 0, len(devs))
	for _, d := range devs {
		out = append(out, AudioDevice{ID: d.ID, Name: d.Name, Default: d.Default})
	}
	return out, nil
}

func (windowsOutputs) SetOutput(id string) error { return audio.SetOutputDevice(id) }

func (windowsOutputs) Output() AudioOutput {
	s := audio.Output()
	o := AudioOutput{
		Device: AudioDevice{ID: s.Device.ID, Name: s.Device.Name, Default: s.Device.Default},
		Format: AudioFormat{
			Rate:     s.Format.Rate,
			Channels: s.Format.Channels,
			Bits:     s.Format.Bits,
			Float:    s.Format.Float,
		},
		Pinned: s.Pinned,
	}
	if s.Err != nil {
		o.Err = s.Err.Error()
	}
	return o
}

func init() { Outputs = windowsOutputs{} }
