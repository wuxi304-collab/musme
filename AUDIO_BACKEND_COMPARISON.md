# Audio Backend Comparison

**R1 deliverable — documentation only.** Evidence was recorded on 2026-11-28 in `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1`. No code, dependency, git, device-property, or endpoint change was made for this report.

## Decision

**Preserve the current MyGo WASAPI Shared backend.** Do not silently replace it. R1 establishes bounded feasibility and exposes a negotiation hazard; it does not establish audible quality, DAC bit-perfectness, or production longevity. A later replacement should sit behind the narrow contract below, retain the float32-stereo-48 kHz application boundary, and make requested format, negotiated format, and fallback visible.

### Implementation boundary

| Item | Delivered in R1 | Status |
|---|---|---|
| Existing replaceable device-management surface | `internal/player.AudioDeviceManager` already abstracts `Devices`, `SetOutput`, and `Output`; the Windows implementation delegates to MyGo. | PASS |
| Current backend retained | No backend was replaced; MyGo WASAPI Shared remains the active implementation. | PASS |
| Proposed stream-level `AudioBackend` contract | Specified below, but not implemented or wired into the player in R1. | PARTIAL |
| Exclusive adapter, fallback UI, and Hi-Fi Direct behavior | Not implemented; reserved for a later validated phase. | NOT_TESTED |

Status vocabulary: **PASS** = demonstrated within the stated scope; **PARTIAL** = useful evidence with material gaps; **FAIL** = a stated requirement was not met; **NOT_TESTED** = no execution evidence; **BLOCKED** = execution was prevented by a prerequisite.

## Current musme/MyGo boundary

| Item | Actual contract/evidence | Status |
|---|---|---|
| Application mix | Every player is resampled to interleaved `float32`, stereo, 48,000 Hz. The decoder API returns normalized `float32`; mixer/output buffers are `[]float32`. | PASS |
| Windows transport | Vendored MyGo v0.9.0 uses pure-Go `syscall` COM calls, an event-driven WASAPI **Shared** stream, and a dedicated OS-locked output goroutine. | PASS |
| Requested stream format | `WAVEFORMATEXTENSIBLE`, 32-bit float, 2 channels, 48 kHz, front-left/front-right mask. | PASS |
| WASAPI flags | `AUDCLNT_STREAMFLAGS_AUTOCONVERT_PCM` and `AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY` (named `SRCQuality` locally), plus event callback and no-persist flags. | PASS |
| Write model | Preallocated 10 ms mix buffers are pushed with `IAudioRenderClient.GetBuffer`/`ReleaseBuffer`; writes wait for capacity. There is no application audio callback in this backend. | PASS |
| Negotiated/reporting | `audio.Output()` reports endpoint mix format, device ID/name/default/active/pinned state, and device-selection error. It does **not** expose requested/client/native format, share mode, conversion ownership, or fallback reason. | PARTIAL |
| Compatibility surface | `internal/player.AudioDeviceManager` exposes `Devices`, `SetOutput`, and `Output`; `AudioOutput` projects device, endpoint format, pinned state, and error. Public player APIs need not change for a conforming adapter. | PASS |
| Underrun meaning | `internal/player/starved.go` increments `Underruns` when a decoder read or seek waits at least 250 ms. This is a slow-decoder/read counter, **not a WASAPI device-xrun counter**. | PASS |
| Device lifecycle | Current source checks default-device changes and pinned-device presence while writing, then closes/reopens through the output loop. R1 did not execute hot-plug/removal against musme. | PARTIAL |

Source anchors:

- `C:/Users/wuxi3/Desktop/musme/go.mod` — MyGo `v0.9.0`.
- `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/audio.go` — 48 kHz/stereo/float decoder and output contract.
- `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/output.go` — preallocated push loop and device lifecycle.
- `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/output_windows.go` — Shared initialization, flags, render writes, and endpoint-mix reporting.
- `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/device.go` and `device_windows.go` — musme's vendored device-selection patch.
- `C:/Users/wuxi3/Desktop/musme/internal/player/device.go`, `device_windows.go`, `metrics.go`, and `starved.go` — compatibility projection and underrun semantics.
- `C:/Users/wuxi3/Desktop/musme/scripts/patch-mygo-audio.sh` — records that the device-selection behavior is a local vendored patch which must survive re-vendoring.

## Measured R1 facts

One active Realtek render endpoint, `扬声器 (Realtek(R) Audio)`, reported a 32-bit float stereo 48 kHz engine mix. The gominiaudio revision was `e0269a31f466daeb646817ee1a320c14d984c42e`.

| Measurement | Result | Status |
|---|---|---|
| Primary gominiaudio matrix | 32/32 Shared/Exclusive requests initialized, started, and passed bounded digital-silence callback checks; no bad-length or nonzero callback buffers. | PASS |
| Shared negotiation | All 16 native internal results were F32 stereo 48 kHz. Only requested F32/48 kHz was exact; the other 15 used conversion/resampling. | PARTIAL |
| Exclusive exact negotiation | S16 and S24 at 44.1/48/96/192 kHz: 8/8 exact. | PASS |
| Exclusive S32/48 kHz | Requested S32/48 kHz silently negotiated S24/48 kHz. | FAIL |
| Exclusive other S32 | S32 at 44.1/96/192 kHz negotiated S32/48 kHz. | FAIL |
| Exclusive F32 | All four rates negotiated S32/48 kHz. | FAIL |
| Exactness gate | 9/32 total requests were exact (1 Shared + 8 Exclusive); 23/32 were converted or fallback. Requested Exclusive S32/F32 exactness was not achieved. | FAIL |
| Independent go-wca query | Shared: all four encodings only at 48 kHz. Exclusive: S16/S24 at all four rates; S32/F32 returned `0x88890008`. This agreed with the exact-success sets, not with a claim of native S32/F32 support. | PASS |
| CGO-flag smoke | 32/32 attempts passed with the same negotiation at 50 ms each. | PASS |
| C compiler implication | `CGO_ENABLED=1` linked no cgo package and therefore did not validate a C compiler. | PARTIAL |
| malgo/miniaudio execution | Builds were blocked because neither gcc nor clang was available. | BLOCKED |

The important defect is semantic, not a startup failure: gominiaudio can return success after selecting a different Exclusive format. A UI must not equate successful `Start` with delivery of the requested encoding/rate.

## Candidate comparison

| Candidate | Identity and license | Fit and strengths | Material limitations / evidence | R1 status |
|---|---|---|---|---|
| **gominiaudio** | `e0269a31f466daeb646817ee1a320c14d984c42e`; BSD-3-Clause | Pure Go, no cgo; Shared and Exclusive; exposes client and internal formats; conversion/resampling; bounded 32-format smoke executed. | Silent Exclusive fallback; Start prefill and Stop synchronization require lifecycle care; callback must not block or allocate; Uninit discards backend-uninit errors; public errors can collapse HRESULTs. Long-run/race/allocation behavior not measured. | PARTIAL |
| **malgo/miniaudio Go binding** | Clone `2e783f135ce0968c10006669ad5def0ac968e59a`; Unlicense | Familiar miniaudio API; internal format getters; conversion/resampling. | Requires cgo, conflicting with MyGo's no-cgo rule and current build model. C callbacks cross a mutex-protected global Go map. Upstream playback examples call blocking `io.ReadFull` in callbacks; examples were not executed. Compiler absent. | BLOCKED |
| **miniaudio C** | `877ea4a7c2601c7b0f2a44e83dfac42e6470fea6`; public domain or MIT No Attribution | Low-level control, data conversion/resampling, explicit native/client state, no third-party runtime dependency. | Needs a C toolchain and a new cgo/C boundary; violates current MyGo no-cgo constraint unless policy changes. Variable callback frame counts; no lifecycle calls from callbacks; device-init concurrency restrictions. Smoke not built or run. | BLOCKED |
| **go-wca** | Clone `58de4ec60c0c252849957ed2d3c57187161cfe9a`; MIT | Pure-Go COM bindings; direct `IsFormatSupported` and HRESULTs; strongest foundation for explicit, fail-closed Exclusive negotiation. | Bindings, not a playback engine: musme must implement buffering, conversion/resampling, events, partial writes, recovery, and lifetime rules. Only a no-stream 32-query format probe ran. Upstream examples contain goroutine/cancellation and partial-buffer hazards. | PARTIAL |
| **Current MyGo** | Pinned app dependency `v0.9.0`, locally patched vendor; MIT | Already integrated; pure Go; stable player/device APIs; exact F32/48 kHz Shared application boundary; explicit endpoint identity/mix reporting; push loop avoids callback I/O. | Shared only; no requested-vs-native/fallback fields; no Exclusive evidence in musme; R1 did not run the current backend itself; hot-plug and long-run behavior remain unproven. | PARTIAL |

### Selection rationale

| Option | R1 judgment | Status |
|---|---|---|
| Keep MyGo Shared as default | Lowest integration risk and matches the engine's F32/48 kHz boundary. Preserve it. | PASS |
| Adopt gominiaudio unchanged | Rejected: successful fallback would be easy to misreport as exact Exclusive output. | FAIL |
| Adopt malgo or miniaudio C now | Rejected for R1: no compiler/runtime evidence and a direct conflict with the no-cgo baseline. | BLOCKED |
| Implement go-wca Exclusive now | Not justified by a query alone. It is a candidate for a separately validated exact-mode adapter. | NOT_TESTED |
| Prototype behind an adapter | Reasonable next step, with current MyGo retained as the default and rollback path. | PARTIAL |

## Proposed narrow replaceable `AudioBackend` contract (document only)

The contract deliberately keeps the engine boundary **interleaved float32 stereo, 48 kHz**. Encoding/rate changes belong to the backend's requested/client/native negotiation, not to player APIs.

```go
type Encoding uint8
const (
    EncodingS16 Encoding = iota
    EncodingS24Packed
    EncodingS24In32
    EncodingS32
    EncodingF32
)

type SampleFormat struct {
    Encoding Encoding
    Channels int
    Rate     int
}

type DeviceIdentity struct {
    ID, Name string
    Default  bool
    Active   bool
}

type ShareMode uint8
const (
    ShareShared ShareMode = iota
    ShareExclusive
)

type StreamRequest struct {
    DeviceID       string // empty = system default
    Requested      SampleFormat
    ShareMode      ShareMode
    PeriodFrames   int
    Conversion     ConversionPolicy // None, Backend, or WASAPI
    Fallback       FallbackPolicy   // FailClosed or ExplicitShared
}

type Negotiated struct {
    Client        SampleFormat // format delivered to Start/Write or Render
    Native        SampleFormat // format initialized at WASAPI
    EndpointMix   SampleFormat // reported engine mix; not Exclusive proof
    ShareMode     ShareMode
    PeriodFrames  int
    Converted     bool
    Resampled     bool
    ConversionBy  ConversionOwner
}

type Fallback struct {
    Reason     FallbackReason
    Requested  StreamRequest
    Negotiated Negotiated
    HRESULT    uint32
    Detail     string
}

type StreamStatus struct {
    Backend      string
    State        StreamState // Opening, Ready, Running, Stopped, Failed, Closed
    Device       DeviceIdentity
    Requested    SampleFormat
    Negotiated   Negotiated
    Fallback     *Fallback     // nil only when no fallback occurred
    Callbacks    uint64
    Frames       uint64
    Starved      uint64        // application could not fill a callback
    DeviceXruns  *uint64       // nil unless the device actually reports xruns
    LastError    error
}

// Render runs on the real-time audio thread. dst contains exactly frames
// interleaved float32 stereo frames at 48 kHz. It returns frames filled;
// a short fill is padded with silence and counted as Starved.
type RenderFunc func(dst []float32, frames int) int

type AudioBackend interface {
    Name() string
    Capabilities() Capabilities
    Devices() ([]DeviceIdentity, error)
    Open(StreamRequest) (Stream, error)
}

type Stream interface {
    Start(RenderFunc) error // non-nil for callback transport; nil for push
    Write([]float32) (int, error) // push transport only; partial writes explicit
    Stop() error                 // idempotent; waits for callback exit
    Close() error                // after Stop; releases all native resources
    Status() StreamStatus        // concurrency-safe immutable snapshot
}
```

### Required semantics

1. **Compatibility:** a `MyGoBackend` adapter implements the existing push loop unchanged and projects `Status` into the existing `AudioOutput`/`Metrics` fields. Existing `Devices`, `SetOutput`, player controls, seeking, latency, and error display remain behavior-compatible. New fields are additive.
2. **Truthful negotiation:** requested, client, native, and endpoint-mix formats are distinct. `Open` either returns a fully described session or an error. A backend must detect silent fallback before `Start`; fallback is never represented as exact.
3. **Fail closed for exact mode:** an Exclusive exactness request may accept only an exact native encoding/rate/channel match. Unsupported S32/F32, conversion, resampling, or a Shared result is an error unless the user explicitly selected `ExplicitShared`; that fallback must be surfaced with its reason.
4. **Device identity:** retain stable endpoint ID, display name, default/active/pinned state, and the requested ID even when the opened device differs. Device fallback is distinct from format fallback.
5. **Lifecycle:** calls are serialized by the owner; `Stop` drains/synchronizes according to the backend and guarantees no callback after return; `Close` follows `Stop`; reopening creates a new session. Never call `Start`, `Stop`, `Close`, or device enumeration from a callback.
6. **Threading:** COM initialization/open/close stays on one OS-locked thread/COM apartment. `Write` may wait for device capacity but never runs on the UI thread. `Status` is safe from application goroutines. Callback code performs no allocation, blocking I/O, decoder read, logging, UI work, or backend lifecycle call; buffers and ring storage are preallocated.
7. **Transport:** a session declares callback or push transport. `Write` on a callback session and a non-nil `RenderFunc` on a push session return `ErrWrongTransport`; the adapter must not run both pumps.
8. **Observability:** preserve numeric HRESULT/backend result, conversion/resampling ownership, callback/frame/short-fill counts, and last error. Do not label decoder starvation as a device xrun. Unknown device-xrun counts remain unknown, not zero.
9. **Realtime safety gate:** no backend is called bit-perfect or real-time-safe until callback allocation, race, deadline, and sustained-load tests pass.

## R1 outcome by backend

| Backend | R1 outcome | Status |
|---|---|---|
| Current MyGo | Retain as the compatibility default; production/lifecycle readiness remains only partially evidenced. | PARTIAL |
| gominiaudio | Feasible pure-Go comparison/prototype backend only after explicit negotiation/fallback handling. | PARTIAL |
| go-wca | Useful direct-query evidence; playback integration remains a separate implementation and validation task. | PARTIAL |
| malgo | Runtime evaluation blocked by missing C compiler; no migration recommendation. | BLOCKED |
| miniaudio C | Runtime evaluation blocked by missing C compiler; no migration recommendation. | BLOCKED |
| DAC bit-perfectness | Not established by any candidate or by application-boundary evidence. | NOT_TESTED |

See `WASAPI_EXCLUSIVE_VALIDATION.md` for the matrix, commands, and artifact hashes, and `BIT_PERFECT_TEST_REPORT.md` for the limits of the bit-perfect claim.
