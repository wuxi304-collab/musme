# Signal Path Specification

**R4 specification only; the full Fidelity/Signal integration is not implemented in R0-R3.** This document separates what the current application can establish from what a later real signal-path view must measure. It does not authorize static or simulated values to appear as live state.

## State vocabulary

| State | Meaning |
|---|---|
| `VERIFIED` | Established by a measurement or exact runtime value at the named boundary |
| `UNKNOWN` | The value is unavailable, unsupported, stale, or not measured |
| `NOT_APPLICABLE` | The stage does not apply to the current route, such as local DSP during remote playback |

A format match alone is not sample-value verification. A successful stream start is not DAC verification. `0` may be shown only for a counter that was actually initialized and measured; unknown device xruns remain `UNKNOWN`.

## Current local playback path

| Stage | Current implementation | Evidence state |
|---|---|---|
| Source container/declared quality | Source metadata or filename extension; not proof of encoding | `UNKNOWN` for actual encoding |
| Decode | MyGo decoders produce interleaved stereo `float32` at the source rate | `VERIFIED` after nonzero decode |
| Channel mapping | Local player requires stereo; more-channel decoder behavior depends on the codec | `PARTIAL` |
| Player resampling | Every voice targets stereo 48 kHz. Step ≤1 uses Catmull-Rom; step >1 uses normalized 128-phase Kaiser-windowed sinc | `VERIFIED` by source inspection |
| ReplayGain/normalization | Static source gain plus +4 dB preamp, capped by source peak; enabled by settings | `VERIFIED` configuration; not measured ReplayGain compliance |
| Playback volume | User volume squared, then applied as player gain | `VERIFIED` configuration |
| Fades | Cosine level ramp; pause 180 ms, resume 260 ms; MyGo gain ramp 5 ms | `VERIFIED` by source inspection |
| Mixer | Float32 voice sum into stereo; hard clamp to [-1, 1] | `VERIFIED` by source inspection |
| Limiter/dither/noise shaping | None in the current mixer | `NOT_APPLICABLE` |
| Output boundary | Interleaved float32 stereo, 48,000 Hz | `VERIFIED` by source inspection |
| Windows backend | MyGo WASAPI Shared, event-driven push writes of 480 frames (10 ms) | `VERIFIED` by source inspection |
| Shared conversion flags | `AUDCLNT_STREAMFLAGS_AUTOCONVERT_PCM` and `AUDCLNT_STREAMFLAGS_SRCQUALITY` | `VERIFIED`; conversion may occur above WASAPI |
| Endpoint mix format | Reported separately from the application format | `VERIFIED` when output is open |
| Requested/client/native Exclusive format | No Exclusive stream in current musme | `NOT_APPLICABLE` |
| Driver/DAC processing and electrical output | No capture or analyzer evidence | `UNKNOWN` |
| Buffer health | Decoder starvation is timed at 250 ms; no device-xrun API is used | Decoder stalls `VERIFIED`; device xruns `UNKNOWN` |

Current source anchors:

- `internal/player/player.go`: player creation, gain, loading, and output lifecycle.
- `internal/player/fade.go`: fade envelopes.
- `internal/player/decoded.go`: stereo decoder boundary.
- `internal/player/starved.go`: decoder `Read`/`SetPosition` starvation measurement.
- `internal/player/metrics.go`: decoded frames, decoder stalls, peak, device identity, endpoint mix format, and output error.
- `internal/player/device.go` and `internal/player/device_windows.go`: output-device abstraction and Windows reporting.
- Pinned MyGo `audio/mixer.go`, `audio/resample.go`, `audio/output.go`, and `audio/output_windows.go`: resampling, mixing, push loop, and Shared WASAPI flags.

## Required live fields

The later view must expose the following without turning Home into a metrics dashboard.

| Display field | Runtime source | Required unknown behavior |
|---|---|---|
| Source Encoding | Analyzer/decoder-established codec, not suffix alone | `UNKNOWN` |
| Source Sample Rate | Decoder/container measurement | `UNKNOWN` |
| Source Bit Depth | Container valid-bit/nominal-bit measurement | `UNKNOWN` |
| Decoded PCM Format | Decoder sample type, rate, channels | `UNKNOWN` before decode |
| Channel Mapping | Decoder channel map and player downmix policy | `UNKNOWN` if not exposed |
| Resampler | Actual selected stage and rate ratio | `UNKNOWN` if backend-owned |
| DSP Chain | Ordered enabled processors | Empty/`NOT_APPLICABLE`, never a fake chain |
| Software Gain | Actual volume² × normalization × fade, in dB | `UNKNOWN` if not measurable |
| Audio Backend | Active backend identity and transport | `UNKNOWN` before open |
| Negotiated Output Format | Requested, client, native, and endpoint-mix formats kept separate | Each missing layer `UNKNOWN` |
| Output Device | Endpoint ID hash/name and pinned/default state | `UNKNOWN` before open |
| Buffer Status | Queue depth, short fills, decoder stalls, backend errors | Device xruns `UNKNOWN` without device evidence |

## Required backend semantics

A later adapter must report at least:

```text
requested format
client format
native/internal format
endpoint mix format
share mode
fallback/conversion owner
stream lifecycle state
last backend error
short-fill count
decoder-starvation count
device-xrun count or UNKNOWN
```

Exact-mode rules:

1. Compare requested and actual encoding, rate, and channel count before starting and after negotiation.
2. Exclusive mismatch fails closed or enters an explicitly user-approved Shared fallback.
3. A fallback clears any bit-perfect/exact label and states what changed.
4. Shared loopback is not evidence for Exclusive or DAC integrity.
5. Device removal, default change, reopen, and stale callbacks produce explicit state transitions.
6. Lifecycle calls are serialized; COM stays on an OS-locked thread; callbacks do no allocation, blocking, I/O, logging, decoding, or UI work.

These are target requirements, not claims about an implemented adapter.

## Current Signal view gaps

The existing Signal popover is useful playback diagnostics but is not the completed R4 view:

- “Source container” can be extension-derived and must not be relabeled verified encoding.
- “Negotiated format” currently reflects endpoint mix information; requested/client/native layers are not separately exposed.
- Equal source and endpoint rates do not prove that no conversion occurred: the application still targets 48 kHz and Shared conversion remains possible.
- “Underruns” currently means decoder calls lasting at least 250 ms, not WASAPI device xruns.
- Source bit depth, channel mapping, actual DSP order, software gain in dB, queue depth, short fills, and fallback reason are not yet exposed as a complete verified chain.
- Remote playback must mark local decoder/DSP/output stages `NOT_APPLICABLE`, not zero.

## Acceptance gates for R4

| Gate | Acceptance | Current status |
|---|---|---|
| Every displayed value has a runtime producer and certainty state | No constants impersonate live measurements | NOT_TESTED |
| Requested/client/native/endpoint formats remain distinct | Exact and fallback routes render truthfully | NOT_TESTED |
| Decoder stalls and device xruns use separate labels | Unknown xrun count never appears as zero | PARTIAL: model documented, UI wording remains ambiguous |
| No bit-perfect label on Shared or unverified routes | Label absent or explicitly rejected | PARTIAL: current UI exposes Shared, but no full certification gate exists |
| Device loss/reopen and output error states | Correct identity and visible error/fallback | NOT_TESTED |
| Light/dark, DPI, Reduced Motion, economy mode | No animation or layout regression | NOT_TESTED |

R4 implementation and UI acceptance remain future work; no R4 screenshot or completion claim is included in the R0-R3 package.
