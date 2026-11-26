# Hardware test matrix — musme 1.0.3 release candidate

Date: 2026-11-26. Build: `musme 1.0.3-dev`, release branch commit `091eaf3`,
artifact `musme-1.0.3-dev-091eaf3/musme.exe`, SHA-256
`be11f02d5f0fa9f2654b4b0f9cf44b7b5445bf452ddfecd09391d48c1ef605b1`.
Every run used an isolated `APPDATA` / `LOCALAPPDATA`. The installed 1.0.1 was
not overwritten. Evidence JSON and logs are in
`.../spaces/2026_11_25_14-29-56/r0-validation/`.

## 1. Machine and runtime state

| Item | Value |
| --- | --- |
| OS | Microsoft Windows 11 家庭版 中文版, build 26300 |
| CPU | Intel(R) Core(TM) Ultra 9 275HX, 24 logical processors |
| GPU | Intel(R) Graphics, driver 32.0.101.8826 |
| OS sound devices | Realtek High Definition Audio; Intel Smart Sound for USB Audio; Intel Smart Sound for Bluetooth Audio; NVIDIA Virtual Audio Device (Wave Extensible) (WDM); NVIDIA High Definition Audio |
| Active WASAPI render endpoint | `扬声器 (Realtek(R) Audio)`, `{0.0.0.00000000}.{ba13f11d-f9cc-48e3-a7ac-48395c92a7a9}` |
| Other endpoints | Present in registry but not active (`DeviceState` 4/8), or belong to disconnected Bluetooth / NVIDIA paths. No second usable render target. |
| Music library | `C:\Users\wuxi3\Desktop\music`, 300 audio files, read only |
| Window state | Native MyGo window created and visible; no full-screen; media keys and env hooks drove playback; no installer ran |
| Sample method | `Player.Metrics()` once per second, WASAPI `IAudioMeterInformation::GetPeakValue` once per second |

## 2. Device matrix

| Item | Verdict | Evidence |
| --- | --- | --- |
| Output device enumeration | PASS | `TestAudioDevicesListed` prints `扬声器 (Realtek(R) Audio) (default)`; registry shows one state-1 render endpoint |
| System default option | PASS | `baseline-final`: `DevicePinned:false`, `DeviceName:"扬声器 (Realtek(R) Audio)"`, `DeviceErr:""`, 29/29 device-open samples |
| Explicit device selection | PASS | `pinned-final`: settings pinned the active endpoint; `DevicePinned:true`, `DeviceOpen:true`, 48000 Hz / 2 ch / 32-bit float, 0 underruns, loopback peak 0.351, clock ratio 1.000009 |
| Selection persisted across restart | PASS | `pinned-final` started from `settings.json`; the chosen endpoint was already pinned at the first metrics sample |
| Stored stale ID falls back safely | PASS | `stale-final`: fake endpoint ID in settings → `DevicePinned:false`, default device opened, 0 underruns, loopback peak 0.510, and `audioDevice` removed from `settings.json` |
| Unknown ID rejected before pinning | PASS | `TestSetAudioDeviceRejectsUnknown` |
| Default-device-change handling | NOT_TESTED | Needs a second active endpoint; pinned devices ignore default changes by design, but no change could be produced here |
| Switching during playback | NOT_TESTED | `TestSwitchDeviceWhilePlaying` skips: only one output device. `keys-final` proves navigation, not output switching |
| USB DAC / headphone hot-plug | NOT_TESTED | No USB audio endpoint is available to unplug; the Intel USB-audio device is present but not active |
| Live device disappearance while playing | NOT_TESTED | Stale-ID-at-start fallback is PASS; physically removing an active endpoint was not possible |
| System sleep/wake recovery | NOT_TESTED | No sleep/wake cycle was performed; no simulation was treated as hardware proof |
| Output error shown when open fails | PASS | `TestMetricsReportsFailedDevice`; player bar and station page use `OutputErr()` |
| Negotiated format from `GetMixFormat` | PASS | `48000 Hz, 2 channels, 32 bits, float` in every binary run |
| macOS / Linux device choice | NOT_TESTED | Not implemented; those platforms show no picker and accept only the system default |

## 3. What cannot be closed on this machine

The first three NOT_TESTED rows need a machine with at least two active render
endpoints and a USB headset or DAC. The acceptance procedure is:

1. Pin the non-default endpoint in Settings, start playback, and verify
   `DevicePinned:true` with nonzero loopback.
2. Switch to the other endpoint during playback; verify the sound follows and
   position does not stutter.
3. Unplug the pinned endpoint; verify fallback to default, `DevicePinned:false`,
   a cleared `audioDevice`, and no underrun.
4. Change the system default while pinned; verify the pinned device is held.
5. Put the machine to sleep and wake it; verify playback resumes or reports a
   visible error rather than advancing over silence.

Until those steps are run on suitable hardware, this matrix does not claim
them. They are open release gates, not approximations.
