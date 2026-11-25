//go:build !(windows && (amd64 || arm64))

package player

import "errors"

// Choosing an output is Windows's for now. Elsewhere the app plays to what
// the system defaults to, and the views show no device picker.

var errNoDeviceChoice = errors.New("player: choosing an output device is not supported on this platform")

// Outputs stays nil here, which AudioDevices and CurrentAudioOutput read as
// "no choice", and SetAudioDevice accepts only "" for.
