# AUDIO_ENGINE_STATUS — musme 2.0

**Code:** `internal/player`, `internal/fidelity`, `internal/app/output.go`, `internal/app/ui_signal.go`.
**Status:** the playback core is stable and must be preserved. Professional-audio features are largely NOT_IMPLEMENTED or BLOCKED. No switch was added for a capability that does not exist.

## 1. Preserved core

| Capability | Status | Evidence |
|---|---|---|
| MP3, FLAC, OGG Vorbis, WAV, M4A/AAC, ADTS decode | IMPLEMENTED | `internal/player` tests and real-file decode logs cited in `ARCHITECTURE_AUDIT.md` |
| Queue, next/previous, jump, repeat one/all, shuffle | IMPLEMENTED | player tests |
| Seek with preview/commit split | IMPLEMENTED | `scrub_test.go`, D5 interaction tests |
| Pause/seek fade | IMPLEMENTED | fade tests |
| Read-ahead cache and starved detection | IMPLEMENTED | player cache tests |
| Output device enumeration and persistence | IMPLEMENTED | device tests; Windows audio package patched, see `scripts/patch-mygo-audio.sh` |
| Real playback metrics | IMPLEMENTED | `metrics.go`; unknown values stay unknown |
| Real spectrum bands | IMPLEMENTED | streaming FFT, `Levels()` |
| Remote playback from plugin sources | IMPLEMENTED | `player/remote.go` |

## 2. Signal path model

The UI distinguishes four things and never collapses them:

1. **Source container and declared stream** — what the file or source says.
2. **Decoded PCM** — measured only after local decoding; unknown for remote.
3. **DSP and resampling** — what the app changes. Today: ReplayGain and the pause/seek fade. No PEQ, no AutoEQ, no app-side resampler.
4. **Device output** — the endpoint's negotiated rate, channels and format, reported by the audio layer.

A file extension is never treated as proof of lossless quality. An exclusive-mode label is never treated as proof of bit-perfect output.

## 3. Requested professional features

| Feature | Status | Blocker / note |
|---|---|---|
| `AudioBackend` abstraction | PARTIAL | device selection exists; there is no interface that admits a second backend cleanly |
| Windows device selection | IMPLEMENTED | real enumeration and pinning |
| WASAPI shared | IMPLEMENTED | the current path |
| WASAPI exclusive | BLOCKED | no verified exclusive-mode path in this tree; `WASAPI_EXCLUSIVE_VALIDATION.md` records the earlier investigation |
| Bit-perfect | BLOCKED | requires exclusive mode plus an unmodified PCM path plus a measured loopback or hardware capture; none exists here |
| Gapless | NOT_IMPLEMENTED | end of stream calls `Next`; there is no pre-roll or overlap |
| ReplayGain | PARTIAL | indexed track gain is applied; album gain and peak limiting are not verified |
| PEQ | NOT_IMPLEMENTED | no biquad chain |
| AutoEQ | NOT_IMPLEMENTED | depends on PEQ and a headphone profile model |
| CUE | NOT_IMPLEMENTED | no sheet parser or virtual track model |
| Real waveform | NOT_IMPLEMENTED | no peak cache is generated |
| Fidelity verdicts (CLEAN/SUSPECT/INCONCLUSIVE/CORRUPTED) | PARTIAL | analyzer and evidence documents exist; no 2.0 surface presents them |

## 4. What would prove bit-perfect

A claim requires all of the following, recorded together:

1. the endpoint opened in exclusive mode, with its name and session format;
2. the source's sample rate, bit depth and channel count;
3. the decoded PCM format, before DSP;
4. an empty DSP chain, or a chain explicitly reported;
5. a capture proving the samples sent equal the samples in the file, or the platform's own evidence of an unmodified path;
6. a note on volume control: any software attenuation breaks bit-perfect unless it is bypassed.

Until then the UI must say “Shared” or “Unknown”, never “Bit-perfect”.

## 5. Constraints for the next phase

- Do not add DSP switches before the chain exists.
- Do not resample silently; if the device format differs, report the conversion.
- Keep the audio thread free of UI work.
- Cache waveform peaks only for local files, and compute them off the audio thread.
- CUE support must not mutate files; it creates virtual tracks keyed by sheet plus index.

## 6. Evidence documents

- `AUDIO_ENGINE_ACCEPTANCE.md`
- `AUDIO_ENGINE_PERFORMANCE_REPORT.md`
- `AUDIO_DEVICE_REPORT.md`
- `BIT_PERFECT_TEST_REPORT.md`
- `WASAPI_EXCLUSIVE_VALIDATION.md`
- `GAPLESS_TEST_REPORT.md`
- `SIGNAL_PATH_SPEC.md`
- `DSP_VALIDATION.md`

Those documents predate the current uncommitted tree. Their results are cited as prior evidence, not re-certified here.
