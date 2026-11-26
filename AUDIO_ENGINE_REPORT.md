# Audio Engine Report — musme / MyGo Music Pro

**Status:** **PASS** for source audit and real-file decode; **PARTIAL** for playback validation; **NOT_TESTED** for audible output and device routing.

## 1. Current audio path

```text
Track
  → player.PlayQueue / Next / Prev / Jump
  → loadSkipping
  → source.Stream(id, quality)
  → openStream (header detection)
  → decoder: MP3 / FLAC / MP4-AAC-ALAC / OGG / WAV / ADTS
  → watched stream / position / end callback
  → audio.NewPlayer
  → system default audio device
```

Source evidence:

- Queue and navigation: `internal/player/player.go:182-220,401-441`.
- Load pipeline: `player.go:663-739`.
- Stream/type detection: `player/stream.go:337-361`.
- Decoder implementations: `player/decoded.go`, `player/ogg.go`, `player/wav.go`, `player/adts.go`.
- Output: `player.go:110` (`audio.SetLatency(audio.LatencyPlayback)`), `player.go:711` (`audio.NewPlayer`).
- Fades: `player/fade.go`, used on pause/seek in `player.go:443-532,717-732`.
- Prefetch: `player/ahead.go:44-76`.
- Disk cache: `player/cache.go`.
- Starvation detection: `player/starved.go`.
- ReplayGain: read in `local/scan.go:523-552`, applied in `player.go:558-567`, toggle in `app/settings.go:70-72`.

## 2. What is actually implemented

| Capability | Status | Evidence |
|---|---|---|
| Local MP3 / FLAC / M4A / OGG / WAV / AAC decode | **PASS** | `openStream` switch and decoder files; real decode test below |
| Playback queue, shuffle, repeat, next/prev | **PASS** | `player.go:182-220,359-441`; unit tests |
| Prefetch and disk cache | **PASS** | `player/ahead.go`, `player/cache.go` |
| Pause/seek fades | **PASS** | `player/fade.go`, `player.go:443-532` |
| ReplayGain tag reading and gain math | **PASS** | `local/scan.go:523-552`, `player.go:558-567` |
| System media keys / tray state | **PASS** | `player.go:111-162`, `app/tray.go` |
| Local output device enumeration/selection | **FAIL in baseline → PASS in 1.0.3-dev** | Baseline: no device API, only `audio.NewPlayer`; 1.0.3 patches the vendored backend (`AUDIO_DEVICE_REPORT.md`) |
| Gapless | **FAIL / not implemented** | `ended()` → `Next()` (`player.go:164-180`) |
| Crossfade | **FAIL / not implemented** | `fader` is pause/seek only |
| WASAPI exclusive mode | **NOT_TESTED / not implemented** | No code path found |
| PEQ / AutoEQ | **NOT_TESTED / not implemented** | No DSP chain found |
| CUE virtual tracks | **NOT_TESTED / not implemented** | No CUE parser in player source |
| SQLite index | **NOT_TESTED / not implemented** | Index is JSON (`local/index.json`) |
| Local AI analysis worker | **PARTIAL** | Local transcription exists (`internal/speech`, `app/captions.go`), not a general audio-analysis worker |

## 3. Real-library decode evidence

Opt-in test: `internal/player/real_library_manual_test.go`.

Command:

```bash
MUSME_REAL_LIBRARY="C:/Users/wuxi3/Desktop/music" \
  go test ./internal/player -run TestRealLibraryDecodeEvidence -count=1 -v
```

Result: **PASS**.

| File | Result |
|---|---|
| `Raney Shockne, Elizaveta, Nick Stoubis - Sera.mp3` | 4096 samples, 44100 Hz, stereo |
| `DOUDOU - 嗵嗵.flac` | 2048 samples, 48000 Hz, stereo |
| `Beyond - 海阔天空.m4a` | 2048 samples, 44100 Hz, stereo |

No source audio file was written, moved, re-encoded or deleted.

## 4. Playback validation

Native Windows build succeeded:

```text
√ Compiled windows/amd64  2.9s
√ Built musme 1.0.2 in 3.5s
musme.exe 28.1 MB
```

An isolated runtime was launched with a redirected `%APPDATA%`. Evidence:

- Warm start to visible window: **0.21 s**.
- Library scan created `index.json` with **300** entries and cached covers.
- Search UI successfully found the test track `Sera` with cover, artists and album text.
- Idle CPU over a 5-second sample: **0%**.
- No audio-device error appeared in the UI during these tests.

However, an actual audible playback session could not be established through available UI automation: media-key simulation did not visibly start the player bar, and double-click/context-click attempts did not produce a confirmed playing state. Therefore:

- Audible output: **NOT_TESTED**.
- Audio device routing: **NOT_TESTED**.
- Playback CPU/latency/buffer under load: **NOT_TESTED**.

This is reported honestly; no success is claimed.

## 5. Professional audio architecture plan — design only

### Phase A — Output device layer

1. Introduce a native `output.Device` abstraction on Windows using WASAPI enumeration.
2. Keep shared-mode as the safe default; expose exclusive mode behind an explicit setting.
3. Recreate the output endpoint on device-change notifications and resume from the saved position.
4. Add a settings page with device list, current sample rate/bit depth and fallback behavior.

**Priority:** P0. **Status:** planned, **NOT_TESTED**.

### Phase B — Signal chain

1. Define a pure float DSP chain: input → ReplayGain → optional PEQ/AutoEQ → limiter → output.
2. Add a “pure” mode that bypasses every sample-changing DSP.
3. Display measured gain/peak and whether a transform is active.
4. Ensure all DSP is offline-testable with fixtures.

**Priority:** P1. **Status:** planned.

### Phase C — Seamless transitions

1. Pre-decode the next track into a ring buffer.
2. Implement gapless by scheduling buffer handoff at the decoder end.
3. Add crossfade as an opt-in overlapping output with testable curve and duration.
4. Keep current pause/seek fades unchanged.

**Priority:** P1. **Status:** planned.

### Phase D — Library/audio analysis

1. CUE virtual tracks from verified CUE files only.
2. SQLite index with stable content-derived IDs and incremental scans.
3. Loudness/spectrum analysis as a local worker; write tags only with diff preview and backup.

**Priority:** P2. **Status:** planned.

## 6. Acceptance criteria for future implementation

- `go test ./internal/...` stays **PASS**.
- Audible playback verified on at least one Windows output device.
- Device removal/switch recovery verified with saved position.
- Pure mode verified to change no audio samples.
- Gapless/crossfade verified with generated silence/click fixtures.
- All audio-file modifications remain opt-in, backed up, audited and reversible.

## 1.0.3 follow-up (2026-11-26)

The PARTIAL and NOT_TESTED items above are closed as far as this machine can
close them: `PLAYBACK_VALIDATION.md` records decoded frames, peaks, clock,
underruns, device state and the endpoint's loopback meter for mp3, flac and
m4a, with 13 Chinese-named tracks in a row and a 90-second run at 3.99 M
frames without an underrun. `AUDIO_DEVICE_REPORT.md` records the device
enumeration, selection, persistence, fallback and format reporting added to
the vendored backend.

The remaining honest gap is the same: samples reaching the endpoint's mix are
not proof that a speaker was connected, unmuted and audible. **Audible
playback stays NOT_TESTED**, with manual steps in `PLAYBACK_VALIDATION.md` §6.
Switching output mid-song and USB hot-plug are also NOT_TESTED here: this
machine has one render endpoint.
