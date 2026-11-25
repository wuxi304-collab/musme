# Audio device report — musme 1.0.3

What the output backend can do, what musme had to change to make choosing a
device possible, and what was verified on this machine.

## 1. The backend as it ships

MyGo's Windows output is a pure-Go WASAPI client, no cgo, in
`audio/output_windows.go` (256 lines). It is a good backend: shared mode, 10 ms
writes, 250 ms mixed ahead, and it already notices the default output changing
and reopens on it.

What it does not have is any way to ask for a device. Specifically:

| Missing | Where |
| --- | --- |
| The endpoint is always `GetDefaultAudioEndpoint(eRender, eConsole)` | `output_windows.go:154` |
| No enumeration of the other endpoints | — |
| No exported device API at all: the package exports `NewPlayer`, `SetLatency`, `Err` and the decoders, and nothing about devices | `audio.go` |
| The format written is fixed at 48 kHz stereo float32 | `audio.go:34-37` |

Two consequences matter more than the missing picker:

**A failed device is invisible.** `output.go:74` catches the error from
`openOutput` and substitutes `newNullDevice`, which keeps perfect time. The
reason goes into `audio.Err()`, and nothing in musme read it. So a machine with
no output, or a device that refused to open, showed a song playing: position
advancing, lyrics scrolling, silence. G1 fixed the reporting half of this; the
metrics now say `DeviceOpen:false` and the player bar says why.

**The format is never asked for.** The app assumes 48 kHz stereo float32 and
lets WASAPI's resampler convert. On this machine the endpoint is indeed
48 kHz stereo float32, so the assumption happens to hold; on a 44.1 kHz or
5.1 endpoint it would be converted silently and nothing would say so.

## 2. What could have been done instead

Weighed before changing anything:

| Option | Why not |
| --- | --- |
| Change the system default device with `IPolicyConfig` before playing | An undocumented interface, and it changes the machine for every other app. A music player must not do that. |
| Open our own WASAPI stream in musme and feed it | The mixer lives in MyGo and writes to its own device. Owning a second stream means owning the mixing, the resampling and the voice lifetime: a rewrite of the player, which the brief forbids. |
| `//go:linkname` into the package's unexported `openDevice` | Fragile against any upstream change, and it would break the build in ways that look like compiler bugs. |
| Ask upstream for an API | Correct long term, and worth doing, but it does not ship in this round. |
| Replace `github.com/egoist/mygo/audio` with a nested module | Go refuses it: the parent module already contains `audio/`, so the package resolves to two modules and the build stops with `ambiguous import`. Tried; it fails. |
| **Vendor the dependency tree and patch the vendored backend** | Chosen. |

### The cost, stated plainly

`go mod vendor` brings 1915 files (30 MB) into the repository, of which exactly
four are changed:

- `audio/device.go` (new) — the cross-platform state: what device is asked for,
  what opened, in what format.
- `audio/device_windows.go` (new) — enumeration, device lookup, mix format.
- `audio/device_other.go` (new) — stubs that accept only the system default.
- `audio/output_windows.go` (changed) — open the device asked for, keep it when
  the default changes, fall back when it goes, and report the mix format.

Risks, and what holds each down:

| Risk | Held down by |
| --- | --- |
| `go mod vendor` silently reverts the patch | musme calls `audio.Devices` and `audio.SetOutputDevice`, so the build fails with `undefined: audio.Devices`. A hard failure, not a quiet regression. `scripts/patch-mygo-audio.sh` re-applies it from `scripts/vendor-patches/`. |
| The patch drifts from upstream on a MyGo upgrade | The changed file is one of 1915; `git diff` against a fresh `go mod vendor` shows exactly what to re-port. |
| 30 MB of vendored code in history | One commit; the alternative was a rewrite of the mixer. |
| The patch breaks playback | Every playback test in G1 runs against the patched backend, and the loopback check still reads a nonzero peak. |

## 3. The patch

### Choosing

`audio.SetOutputDevice(id)` takes an endpoint ID, or `""` for the system's
default. It validates first and only then commits, so a stale ID in the settings
cannot leave the output pinned to something that is not there.

The change takes effect at the output's next open. While playing, that is
immediate: `write` checks a reopen flag and returns, the mixer closes the device
and opens the chosen one, a buffer later. While paused, it applies when playback
starts, which is the same thing seen from the listener's side.

### The trap that had to be handled

`output_windows.go:234-239` polls the default endpoint ID every 500 ms and
reopens when it differs. With a pinned device that is not the default, this
would drag playback back to the default every half second: a reopen storm, the
position stuttering, and the picker doing nothing. So the poll now splits:

- **Default device:** unchanged. The default changing moves playback, which is
  what the listener asked for by choosing "system default".
- **Pinned device:** the default is ignored. Instead the device is asked for by
  ID every 500 ms and checked with `IMMDevice.GetState`; when it is no longer
  active, the output reopens on the default and reports why.

### Reporting

`audio.Output()` returns the device opened, its name, whether it is the one
asked for, and the format the endpoint renders at, read from
`IAudioClient.GetMixFormat` rather than assumed. On this machine:

```
扬声器 (Realtek(R) Audio)
48000 Hz, 2 channels, 32 bits, float
```

A 44.1 kHz MP3 plays through that at 48 kHz because WASAPI converts it, which is
what the report says and what the app used to assume without checking.

## 4. musme's side

`internal/player/device.go` holds `AudioDevice`, `AudioFormat`, `AudioOutput`
and the `AudioDeviceManager` interface. No Windows detail reaches the player or
the views:

- `AudioDevices()` — the outputs, default first, or none where the platform
  cannot choose.
- `SetAudioDevice(id)` — ask for one, `""` for the default.
- `CurrentAudioOutput()` — what opened.

`device_windows.go` is 40 lines that delegate to the audio package.
`device_other.go` leaves the manager nil, so macOS and Linux show no device row
rather than one that does nothing.

`settings.AudioDevice` keeps the choice. `applyAudioDevice` asks for it at boot,
and clears it if the device has gone. Settings > Playback > Output lists the
system default and each device, and its description says what the output
actually opened and at what format.

## 5. What was verified

### Tests

`go test ./internal/player/`, five runs each:

| Test | Checks | Verdict |
| --- | --- | --- |
| `TestAudioDevicesListed` | every device has an ID and a name, one says it is the default, and the default comes first | PASS |
| `TestSetAudioDeviceRejectsUnknown` | an ID no device has is refused, and the default is accepted | PASS |
| `TestPlayToChosenDevice` | playing to a device asked for opens it, names it, reports it as pinned, and gives the endpoint's format | PASS |
| `TestPlayToSystemDefault` | going back to the default un-pins the output | PASS |
| `TestSwitchDeviceWhilePlaying` | switching mid-song moves playback and keeps it playing | SKIP — one output device on this machine |

`TestPlayToChosenDevice`, from its log:

```
opened "扬声器 (Realtek(R) Audio)" at 48000 Hz, 2 channels, 32 bits, float true
```

### Binary

`musme 1.0.3-dev`, isolated `%APPDATA%`, real library, device pinned through
`settings.json`:

```
DeviceName    扬声器 (Realtek(R) Audio)
DevicePinned  true
DeviceFormat  48000 Hz, 2 channels, 32 bits, float
DeviceOpen    true
DeviceErr     ""
Underruns     0
Position      +1000 ms every second, 19 samples, no gaps
Loopback peak 0.178
```

Position moving exactly 1000 ms per sample with zero underruns is the evidence
that the pinned device holds: a reopen storm from the default-ID poll would show
as stutter here, and it does not.

Stale device ID in `settings.json`:

```
DevicePinned  false
DeviceName    扬声器 (Realtek(R) Audio)
DeviceOpen    true
Underruns     0
```

and `audioDevice` was gone from `settings.json` afterwards: the app fell back to
the default, played, and stopped pointing at a device that is not there.

## 6. What is not verified, and why

| Item | Verdict | Why |
| --- | --- | --- |
| Switching device during playback, in the app | NOT_TESTED | This machine has one active render endpoint (`{ba13f11d-…}`, "扬声器"). The code path is tested and the test skips; there is nothing to switch to. |
| USB hot-plug recovery | NOT_TESTED | No USB audio device to unplug. The code asks `GetState` every 500 ms and falls back, but that path has not run against a real unplug. |
| The default device changing while one is pinned | NOT_TESTED | Needs a second endpoint. The behaviour is deliberate — a pinned device ignores the default — but unexercised. |
| macOS and Linux device choice | NOT_TESTED | Not implemented. Those platforms accept only the system default and show no picker. |

To close the first three, a machine with two outputs and a USB headset is
needed: pick the non-default device in Settings, play, unplug it, and check that
the sound moves to the default, that the metrics show `DevicePinned:false`, and
that `settings.json` no longer names the device.

## 7. Verdict

| Item | Verdict |
| --- | --- |
| Device enumeration | PASS |
| System default option | PASS |
| Explicit device selection | PASS |
| Selection kept across restarts | PASS |
| Safe fallback when the device is gone | PASS |
| Default-device-change handling | PASS by design (pinned devices ignore it); NOT_TESTED |
| Switching during playback | Tested and skipping; NOT_TESTED in the app |
| USB hot-plug recovery | NOT_TESTED |
| Output device error shown | PASS |
| Negotiated rate, channels, sample format obtained | PASS |
| Cross-platform `AudioDeviceManager` interface | PASS |
| WASAPI exclusive mode | Not attempted, as asked |
| Playback still works through the patched backend | PASS — all G1 tests and the loopback check |
