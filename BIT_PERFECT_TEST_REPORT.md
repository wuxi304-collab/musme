# Bit-Perfect Test Report

**R1 deliverable — documentation only.** Evidence source: `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1`. Current application source: `C:/Users/wuxi3/Desktop/musme`. No code, dependency, git, endpoint, or device change was made for this report.

## Executive verdict

| Claim | Verdict | Status |
|---|---|---|
| Bounded WASAPI Shared/Exclusive digital-silence feasibility | All 32 primary and 32 CGO-flag attempts initialized, started, and passed callback checks on one Realtek endpoint. | PASS |
| Requested-format exactness | Shared exact only for F32/48 kHz; Exclusive exact only for S16/S24 at 44.1/48/96/192 kHz. S32/F32 Exclusive requests fell back. | PARTIAL |
| End-to-end musme bit preservation through the DAC | Not measured. | NOT_TESTED |
| Audible quality | Not measured. | NOT_TESTED |
| Overall “bit-perfect” certification | **Not established and must not be claimed.** | NOT_TESTED |

**Application-boundary evidence cannot prove DAC bit-perfectness. Shared loopback cannot prove Exclusive.** R1 contained no loopback capture, no nonzero program material, no musme playback integration run, and no DAC/analyzer capture.

## What “bit-perfect” would require

For this report, a bit-perfect claim means that the intended source samples reach the DAC without unintended sample-value change, resampling, dithering, clipping, mixing, or OS/driver processing. It requires evidence at every relevant boundary; a successful stream start or an all-zero callback proves none of those properties for program audio.

| Boundary | What R1 established | Gap | Status |
|---|---|---|---|
| Source decode | No source decoding was exercised by the isolated probe. | No known source vector or decoded-sample hash. | NOT_TESTED |
| musme engine | Source inspection shows decoder output is `float32`; every player is resampled to stereo 48 kHz and mixed into `[]float32`. | No nonzero end-to-end sample comparison, rounding, dither, gain, or clipping test. | NOT_TESTED |
| Application → backend | Current MyGo pushes F32 stereo 48 kHz into WASAPI Shared with AUTOCONVERT_PCM and SRCQUALITY. | This is not an integer passthrough or Exclusive path. | PASS |
| Backend client → WASAPI native | gominiaudio's requested/client/internal formats were recorded for all 32 requests. | Exact internal format does not prove sample values were preserved. | PARTIAL |
| WASAPI/driver → endpoint | One endpoint and its engine mix/format-query responses were observed. | No driver-processing inventory or raw nonzero render-buffer capture. | NOT_TESTED |
| DAC/analog output | Nothing was captured. | No DAC analyzer, electrical/optical capture, or enhancement-state evidence. | NOT_TESTED |

The current engine boundary is a deliberate compatibility constraint, not evidence of bit preservation. Even when a 48 kHz source needs no rate conversion, float mixing and subsequent Shared conversion have not been shown to preserve source bits exactly.

## Measured backend results

### Silence lifecycle smoke

| Metric | Primary run | CGO-flag run | Status |
|---|---|---|---|
| Backend | gominiaudio `e0269a31f466daeb646817ee1a320c14d984c42e` | Same | PASS |
| Duration per attempt | 250 ms | 50 ms | PASS |
| Attempts | 32 | 32 | PASS |
| Initialized / started | 32 / 32 | 32 / 32 | PASS |
| Callback checks passed | 32 | 32 | PASS |
| Bad-length callbacks | 0 | 0 | PASS |
| Nonzero buffers | 0 | 0 | PASS |
| Observed callback stalls | 0 | 0 | PASS |
| Stop callbacks / notifications | One stop callback and started/stopped notifications per attempt | Same | PASS |

The probe cleared every callback buffer. This validates its own silence-writing and accounting behavior only. “Stall” meant zero callbacks; callback deadlines, WASAPI glitch errors, and device xruns were not instrumented. Sustained real-time safety is therefore **NOT_TESTED**.

### Format exactness

| Mode/request | Observed native result | Bit-perfect relevance | Status |
|---|---|---|---|
| Shared F32 stereo 48 kHz | F32 stereo 48 kHz | Exact application-boundary format; still Shared and not DAC proof. | PASS |
| Shared other 15 requests | F32 stereo 48 kHz | Conversion/resampling occurred above WASAPI. | PASS |
| Exclusive S16, four rates | Requested S16/rate | Exact encoding/rate negotiation; nonzero fidelity untested. | PASS |
| Exclusive S24 packed, four rates | Requested S24/rate | Exact encoding/rate negotiation; nonzero fidelity untested. | PASS |
| Exclusive S32/48 kHz | S24/48 kHz | Requested 32-bit integer samples were not delivered exactly. | FAIL |
| Exclusive S32 at other three rates | S32/48 kHz | Requested rate was not delivered; resampling occurred. | FAIL |
| Exclusive F32, four rates | S32/48 kHz | Encoding changed; three rates also resampled. | FAIL |
| Exactness across full matrix | 9 exact, 23 converted/fallback | An exact-format product gate would reject the 23 non-exact results unless explicitly reported. | PARTIAL |

Independent go-wca `IsFormatSupported` results corroborated the exact-success sets: Shared only at 48 kHz for S16/S24/S32/F32; Exclusive S16/S24 at all four rates; Exclusive S32/F32 unsupported with `0x88890008`. That query initialized no stream and proves no sample fidelity.

### CGO and alternative backends

| Check | Result | Status |
|---|---|---|
| gominiaudio no-cgo amd64 | Built and ran; no linked cgo dependency. | PASS |
| gominiaudio `CGO_ENABLED=1` | Built and ran with identical negotiation, but linked no cgo package; C compiler support was not proven. | PARTIAL |
| Windows arm64 no-cgo | Cross-build passed; runtime not tested. | PARTIAL |
| malgo | Build/test/vet/run blocked by absent gcc/clang. | BLOCKED |
| miniaudio C | Build/test/vet/run blocked by absent gcc/clang. | BLOCKED |
| go-wca playback | Only the no-stream format query ran. | NOT_TESTED |

## Current musme underruns are not device xruns

`C:/Users/wuxi3/Desktop/musme/internal/player/starved.go` defines `starvedAfter` as 250 ms and increments the underrun counter when a decoder `Read` or `SetPosition` call waits that long. `C:/Users/wuxi3/Desktop/musme/internal/player/metrics.go` exposes this as `Metrics.Underruns`.

| Interpretation | Evidence | Status |
|---|---|---|
| Current underrun counter measures slow decoder reads/seeks | Source directly times stream calls and increments on waits of at least 250 ms. | PASS |
| Current underrun counter measures WASAPI device xruns | It does not call or inspect a device-xrun/glitch API. | FAIL |
| R1 measured current musme decoder starvation | R1 used an isolated silence probe, not musme playback. | NOT_TESTED |

A future status model must keep application starvation, backend short fills, and actual device-reported xruns as separate counters. Unknown device-xrun counts must remain unknown rather than being displayed as zero.

## Why silence is insufficient

| Limitation | Consequence | Status |
|---|---|---|
| All samples were zero | Cannot detect truncation, rounding, dither, byte-order, channel-swap, clipping, or low-bit loss for nonzero audio. | NOT_TESTED |
| Exact format is not exact bytes | Matching S16/S24 encoding and rate does not show the values written to the native buffer. | NOT_TESTED |
| Shared mode converts to engine mix | Successful Shared playback cannot validate an Exclusive stream or a bit-perfect route. | NOT_TESTED |
| Shared loopback observes the shared mix | It cannot prove Exclusive even if added later; no loopback was run in R1. | NOT_TESTED |
| Endpoint support is not DAC behavior | Drivers, enhancements, volume, and DAC processing may still alter output. | NOT_TESTED |
| One endpoint and short duration | No cross-device, hot-plug, long-run, race, or allocation-safety generalization. | NOT_TESTED |

## Required tests before any bit-perfect label

All items below are future gates; none is satisfied by the R1 silence artifacts.

| Gate | Test and acceptance evidence | Status |
|---|---|---|
| Deterministic application vectors | Feed known nonzero S16/S24/F32 vectors through decode, resample, mixer, and backend at unity; compare expected float/integer values and hashes with an explicit rounding/dither policy. | NOT_TESTED |
| Exact-mode negotiation | Assert requested = client = native encoding/rate/channels and Exclusive mode before start. Reject S32/F32 fallback on this endpoint unless an explicitly reported user-approved fallback is selected. | NOT_TESTED |
| Raw Exclusive render fidelity | Capture the exact bytes passed to the Exclusive render buffer before release; compare against independently generated expected vectors at 44.1/48/96/192 kHz. A Shared loopback is not a substitute. | NOT_TESTED |
| musme integration parity | Exercise device choice, play/pause, seek, stop/restart, latency changes, default/pinned device loss, and visible fallback/error state through the existing player APIs. | NOT_TESTED |
| Runtime safety | Long-run load, race detection, callback allocation profiling, deadline/glitch/xrun instrumentation, short-fill handling, and fault injection. | NOT_TESTED |
| Hot-plug/removal | Add/remove/disable/reroute endpoints and verify cleanup, reopen, no stale callbacks, and correct device identity. | NOT_TESTED |
| DAC verification | Capture the DAC's digital/analog output with suitable hardware while OS enhancements, volume changes, and other processing are disabled; compare against the expected source. | NOT_TESTED |
| Audible review | Controlled listening comparison after technical gates pass; silence cannot substitute for listening. | NOT_TESTED |

## Evidence integrity and exact commands

Primary artifacts and SHA-256 hashes:

| Artifact (under `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/`) | SHA-256 | Status |
|---|---|---|
| `results/r1-findings.json` | `853c25d22eab373d00db0b039f03a068d4f6dd973ca691c54ccdf488bb60cd63` | PASS |
| `results/r1-probe.json` | `b8552cf8d2cc7327ec2357597202d05cf06c94db2f90830ddaa025b185031c1d` | PASS |
| `results/r1-probe-cgo-smoke.json` | `7fc61cd551bfb5389c997466e85bd1d2d898e71e5969c518b67daf4a08d312c7` | PASS |
| `results/wca-format-query.json` | `dabe5a689bb02a16b5679e28baf13fd5d9bd8731ae3c2e783100aaca3c60fe45` | PASS |
| `cmd/r1probe/main.go` | `c12800cb11adcedc4cbd6963417978585210a31d8d66e685211a1d550bfc7a94` | PASS |
| `cmd/r1probe/main_test.go` | `af4538d94adf1b921825c30db539a72c29f21438bc02d6c7c2a40e5415546d5a` | PASS |
| `integrations/go-wca-query/main.go` | `a682910896b0577d4e0ddee55475520a7dc99de5e2fe151b8b8bd4dc2d0086f4` | PASS |
| `integrations/go-wca-query/main_test.go` | `8b2c8be6650b723c495eea10f01ee91442077aea38a4438e46ceb0dfea5d65fb` | PASS |

Key executed commands, reproduced from the R1 records:

```sh
cd "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1"
go test -count=5 ./cmd/r1probe
go vet ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o bin/r1probe.exe ./cmd/r1probe
bin/r1probe.exe -duration 250ms -out results/r1-probe.json
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -trimpath -o bin/r1probe-cgo.exe ./cmd/r1probe
bin/r1probe-cgo.exe -duration 50ms -out results/r1-probe-cgo-smoke.json
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -o bin/r1probe-arm64.exe ./cmd/r1probe
go -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" test -count=1 -skip '^TestWASAPIExclusive' ./...
go -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" vet ./...
cd "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/integrations/go-wca-query"
go test -count=5 ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -o ../../bin/wcaquery.exe .
"C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/bin/wcaquery.exe" -out "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/wca-format-query.json"
```

The full isolated environment and exact integration-failure commands are in `C:/Users/wuxi3/Desktop/musme/WASAPI_EXCLUSIVE_VALIDATION.md` and `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/commands.txt`. The documentation task did not rerun the probes.

Hash verification command used for the manifest:

```sh
sha256sum "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/r1-findings.json" "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/r1-probe.json" "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/r1-probe-cgo-smoke.json" "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/wca-format-query.json"
```

## Final disposition

| Decision | Rationale | Status |
|---|---|---|
| Retain current MyGo WASAPI Shared backend | The retention decision matches the F32 stereo 48 kHz engine boundary and preserves existing device/player behavior; this is not a production-readiness certification. | PASS |
| Do not silently migrate to another backend | R1 exposes silent Exclusive fallback and lacks integration, longevity, and audible/DAC evidence. | PASS |
| Do not advertise Exclusive S32/F32 on this endpoint | Both actual exactness results and independent queries reject that claim. | FAIL |
| Treat gominiaudio/go-wca as future adapter candidates only | They require explicit negotiation, fallback, stream-fidelity, and lifecycle validation first. | PARTIAL |
| Use the phrase “bit-perfect” | Not permitted on current evidence; limit wording to measured facts such as “Exclusive S24/48 kHz exact-format silence stream passed bounded callback checks.” | NOT_TESTED |
