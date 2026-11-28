# WASAPI Exclusive Validation

**R1 deliverable — documentation only.** This report evaluates the existing evidence in `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1`; it does not report a new device run. The probe emitted digital silence only and did not change endpoint defaults, properties, volume, or routing.

Status vocabulary: **PASS** = demonstrated within the stated scope; **PARTIAL** = material gaps remain; **FAIL** = a stated requirement was not met; **NOT_TESTED** = no execution evidence; **BLOCKED** = a prerequisite prevented execution.

## Scope and verdict

| Question | R1 answer | Status |
|---|---|---|
| Can this endpoint initialize bounded Shared and Exclusive silence streams? | Yes: all 32 primary requests initialized, started, and passed callback checks. | PASS |
| Is every requested Exclusive format delivered exactly? | No. Only S16/S24 at the four tested rates were exact; S32/F32 requests silently fell back. | FAIL |
| Is native format support independently corroborated? | Yes for the exact-success sets by a separate go-wca `IsFormatSupported` query; no stream was initialized by that query. | PASS |
| Is Exclusive integrated into current musme? | No. Source inspection confirms current musme remains WASAPI Shared. | FAIL |
| Is DAC bit-perfectness or audible quality proven? | No. Silence and application-boundary negotiation cannot establish either. | NOT_TESTED |
| Is production/lifecycle safety proven? | No. Only bounded smoke and source review were performed. | PARTIAL |

**Application-boundary evidence cannot prove DAC bit-perfectness. Shared loopback cannot prove Exclusive.** No loopback capture was run in R1.

## Host and method

| Item | Evidence | Status |
|---|---|---|
| Host | Windows amd64; Go `1.27.0` selected by `GOTOOLCHAIN=auto` (host base `1.26.4`). | PASS |
| Render endpoint | One active default device: `扬声器 (Realtek(R) Audio)`. | PASS |
| Endpoint identity | SHA-256 of endpoint ID: `6dcf7fa04b1675de3628430de1f43d8ed26f341bdbc870c8e250384fd8513cae`. | PASS |
| Engine mix | 32-bit IEEE float, stereo, 48,000 Hz; go-wca reports extensible tag `0xfffe`. | PASS |
| Device period | go-wca: default `100000` and minimum `30000` in 100 ns units (10 ms / 3 ms). | PASS |
| Backend identity | gominiaudio `e0269a31f466daeb646817ee1a320c14d984c42e`, checked before and after execution; clone remained clean. | PASS |
| Matrix | S16/S24/S32/F32 × 44.1/48/96/192 kHz × stereo × Shared/Exclusive = 32 requests. | PASS |
| Safety | Every callback cleared its complete output buffer; amplitude zero. No persistent endpoint mutation API was called. | PASS |
| Probe configuration | WASAPI backend, 10 ms requested period, three periods, no pre-silenced output buffer; default SRC flags left unchanged. | PASS |
| Probe thread rule | Context/device operations stayed on an OS-locked thread; the main probe thread slept outside callbacks. | PASS |

Probe source: `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cmd/r1probe/main.go`. It records requested/client/internal formats, period frames, callback counts/frames/bytes/min/max lengths, bad lengths, nonzero buffers, stop callbacks, notifications, and init/start/stop errors.

## Actual gominiaudio stream results

### Shared

| Request | Client format | Native internal format | Result | Status |
|---|---|---|---|---|
| F32 stereo 48 kHz | F32 stereo 48 kHz | F32 stereo 48 kHz | Exact engine-mix match. | PASS |
| Other 15 format/rate combinations | Requested format/rate | F32 stereo 48 kHz | Library conversion and/or resampling above WASAPI; successful start does not prove native Shared support for the request. | PARTIAL |

All 16 Shared attempts initialized, started, and passed callback checks. The 15 non-exact results are expected Shared negotiation behavior, not Exclusive evidence.

### Exclusive

| Request | Native internal result | Exactness interpretation | Status |
|---|---|---|---|
| S16 at 44.1/48/96/192 kHz | Same encoding/rate, stereo | 4/4 exact. | PASS |
| S24 packed at 44.1/48/96/192 kHz | Same encoding/rate, stereo | 4/4 exact. | PASS |
| S32 at 48 kHz | S24 packed at 48 kHz | Silent format fallback; requested S32 was not delivered. | FAIL |
| S32 at 44.1/96/192 kHz | S32 at 48 kHz | Silent rate fallback; requested rates were not delivered. | FAIL |
| F32 at 44.1/48/96/192 kHz | S32 at 48 kHz | Silent encoding and, except at 48 kHz, rate fallback. | FAIL |

These **FAIL** statuses evaluate exact delivery, not whether the probe observed the fallback. The bounded stream lifecycle itself passed; the requested Exclusive S32/F32 exactness requirement did not.

The primary run's 9 exact results comprise one exact Shared request and eight exact Exclusive requests. The other 23 requests were converted or fallback. The CGO-flag smoke reproduced the same 9/23 split.

## Independent go-wca format query

`C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/integrations/go-wca-query/main.go` called `IAudioClient.IsFormatSupported` only. It initialized **zero streams**, so these results establish query responses, not playback.

| Share mode / format | 44.1 kHz | 48 kHz | 96 kHz | 192 kHz | Result | Status |
|---|---|---|---|---|---|---|
| Shared S16/S24/S32/F32 | Unsupported | Supported | Unsupported | Unsupported | Only 48 kHz accepted; closest match reported as 32-bit stereo 48 kHz. | PASS |
| Exclusive S16/S24 | Supported | Supported | Supported | Supported | Eight exact formats corroborated. | PASS |
| Exclusive S32/F32 | `0x88890008` | `0x88890008` | `0x88890008` | `0x88890008` | Requested formats unsupported by the direct query. | PASS |

Reconciliation: the independent query agrees with gominiaudio's **exact** Shared and Exclusive success sets. It does not prove native Exclusive S32 support. gominiaudio's reported S32/48 kHz internal fallback after unsupported S32 requests is a reason to inspect raw stream negotiation in a later implementation, not a reason to advertise S32 support.

## Callback and lifecycle observations

| Observation | Primary run | CGO-flag smoke | Status |
|---|---|---|---|
| Attempts | 32 | 32 | PASS |
| Requested bounded duration | 250 ms each | 50 ms each | PASS |
| Initialized / started | 32 / 32 | 32 / 32 | PASS |
| Callback checks passed | 32 | 32 | PASS |
| Callback stalls | 0 | 0 | PASS |
| Bad-length callbacks | 0 | 0 | PASS |
| Nonzero output buffers | 0 | 0 | PASS |
| Stop callbacks | One per attempt | One per attempt | PASS |
| Notifications | `started`, `stopped` | `started`, `stopped` | PASS |
| Init/start/stop errors | None recorded | None recorded | PASS |
| Per-callback deadline/xrun instrumentation | Not implemented | Not implemented | NOT_TESTED |
| Sustained-load behavior | Not exercised | Not exercised | NOT_TESTED |

“Stall” here means the probe observed no callback at all. The probe did not instrument WASAPI glitch errors, callback deadlines, or device xruns; zero observed stalls is therefore bounded smoke evidence, not a real-time guarantee.

## Build, test, and integration results

| Check | Evidence/result | Status |
|---|---|---|
| Probe tests | `go test -count=5 ./cmd/r1probe` passed. Tests distinguish fallback from exactness, detect bad/nonzero callback buffers, and preserve backend result codes. | PASS |
| Probe vet | `go vet ./...` passed. | PASS |
| go-wca tests | `go test -count=5 ./...` passed; tests cover the 40-byte `WAVEFORMATEXTENSIBLE` layout and numeric HRESULT retention. | PASS |
| go-wca vet | `go vet ./...` passed. | PASS |
| Upstream gominiaudio tests | Passed with `-skip '^TestWASAPIExclusive'`; the skipped upstream test emits an audible tone. The full suite was not run. | PARTIAL |
| Upstream gominiaudio vet | Passed. | PASS |
| amd64 no-cgo build/run | Passed; executable dependency list contained no `runtime/cgo`. | PASS |
| `CGO_ENABLED=1` build/run | Passed, but dependency list still contained no cgo package. This does not prove a C compiler works. | PARTIAL |
| Windows arm64 no-cgo cross-build | Passed. | PASS |
| arm64 runtime | Not executed. | NOT_TESTED |
| go-wca playback stream | No playback stream implemented; query only. | NOT_TESTED |
| malgo bounded silence | CGO build/test/vet/run blocked: gcc and clang absent. | BLOCKED |
| miniaudio C bounded silence | CGO build/test/vet/run blocked: gcc and clang absent. | BLOCKED |
| CGO-disabled malgo/miniaudio | Failed as expected because their Go files/API require cgo. | PASS |

## Explicitly unvalidated areas

| Area | R1 state | Status |
|---|---|---|
| Hot-plug, removal, disable, reroute, recovery | No device was added, removed, disabled, or rerouted. | NOT_TESTED |
| Long-duration stability | Only 250 ms primary and 50 ms CGO-flag attempts. | NOT_TESTED |
| Race detection | Not run. | NOT_TESTED |
| Callback allocation profiling | Not run. | NOT_TESTED |
| Fault injection / underrun stress | Not run. | NOT_TESTED |
| Audible quality | No audible material used. | NOT_TESTED |
| DAC output / DAC bit-perfectness | No DAC capture or analyzer used. | NOT_TESTED |
| Shared loopback capture | Not run; even if run in Shared, it could not prove Exclusive. | NOT_TESTED |
| Nonzero sample fidelity through musme | R1 probe was isolated from the musme player/mixer. | NOT_TESTED |

## Exact commands

These are the commands recorded in `commands.txt`, `run.sh`, and `run-integrations.sh`. They were **not** rerun for this documentation-only task.

Identity checks:

```sh
git -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" rev-parse HEAD
git -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" status --short
```

Isolated primary environment and runner:

```sh
export GOPATH="C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cache/gopath"
export GOMODCACHE="C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cache/gomod"
export GOCACHE="C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cache/gobuild"
export GOTMPDIR="C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cache/tmp"
export TEMP="C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cache/tmp"
export TMP="C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/cache/tmp"
export GOENV=off
export GOTOOLCHAIN=auto
export CGO_ENABLED=0
export GOOS=windows
export GOARCH=amd64
export GOTELEMETRY=off
cd "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1"
bash run.sh
```

`run.sh` executed:

```sh
go version
go env GOTOOLCHAIN
gofmt -w cmd/r1probe/*.go
go mod tidy
go test -count=5 ./cmd/r1probe
go vet ./...
go build -trimpath -o bin/r1probe.exe ./cmd/r1probe
go version -m bin/r1probe.exe
bin/r1probe.exe -duration 250ms -out results/r1-probe.json
```

Backend checks, CGO-flag smoke, arm64 cross-build, and integrations:

```sh
go -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" test -count=1 -skip '^TestWASAPIExclusive' ./...
go -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" vet ./...
go list -deps ./cmd/r1probe
CGO_ENABLED=1 go build -trimpath -o bin/r1probe-cgo.exe ./cmd/r1probe
go env CC CGO_ENABLED
bin/r1probe-cgo.exe -duration 50ms -out results/r1-probe-cgo-smoke.json
CGO_ENABLED=0 GOARCH=arm64 go build -trimpath -o bin/r1probe-arm64.exe ./cmd/r1probe
go version -m bin/r1probe-cgo.exe
CGO_ENABLED=1 go list -deps ./cmd/r1probe
bash run-integrations.sh
(cd integrations/miniaudio-smoke && CGO_ENABLED=1 go build -trimpath -o ../../bin/miniaudiosmoke.exe .)
```

`run-integrations.sh` executed the go-wca chain below, then equivalent malgo/miniaudio chains expected to fail without a compiler:

```sh
command -v gcc
command -v clang
cd "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/integrations/go-wca-query"
gofmt -w *.go && go mod tidy && go test -count=5 ./... && go vet ./... && go build -trimpath -o ../../bin/wcaquery.exe .
"C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/bin/wcaquery.exe" -out "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/wca-format-query.json"
```

Logs: `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/logs/build-test-probe.log`, `cgo-run-arm64.log`, `validation-cgo-deps.log`, `cgo-compiler-details.log`, and `integrations-final.log`.

## Artifact SHA-256 manifest

Hashes below were computed from the existing files during this documentation task.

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
| `run.sh` | `da04b6c434e3b18cfa00e9775d362b2949e40765af7edbb5953f4da564d4eee8` | PASS |
| `run-integrations.sh` | `903a6e5783b692ed8a2ac807759bf455612899a9949dad1e70bccb11a8c81d5f` | PASS |
| `commands.txt` | `d3d77d496cbcc6af8756dde070d220bf31ca743bfdc810d2b773514feeacce52` | PASS |
| `bin/r1probe.exe` | `7a125192ea5bfd3459de11918f4b4f63ba81b8a998924dd0f0ca1fbd1e70bb17` | PASS |
| `bin/r1probe-cgo.exe` | `5959d9c98401500f9fd6f6eb1df10ce2b27b15629577b3f3785949b9773c7df7` | PASS |
| `bin/r1probe-arm64.exe` | `92b6bae5dd897ba7f4e2747bfffbb63ab71aa74278c87e9a7e2d3e59ac16582c` | PASS |
| `bin/wcaquery.exe` | `d886e9407abe51d68ea08f0c88c20ca1f950e6d811db472de3260db81bb753ca` | PASS |

Current musme source anchors hashed for traceability:

| File | SHA-256 | Status |
|---|---|---|
| `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/output_windows.go` | `d4fbd5785ae220933dce3b021678f6f524ff271489cc9a5d5fab7e255a5b53f6` | PASS |
| `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/output.go` | `029290fa1e0866b70a4ff2a2379486287d48ccfb594848b26e955c2ec11e73fe` | PASS |
| `C:/Users/wuxi3/Desktop/musme/vendor/github.com/egoist/mygo/audio/device.go` | `88690cf269a3673d7ea1486afc516f48b70d3c8ad8a76bcbe72a4ee0881e5b11` | PASS |
| `C:/Users/wuxi3/Desktop/musme/internal/player/device.go` | `2b8668749033a40dcaa3c166fd4f7d02d9cc7b63fd51530d527bb973360d9b67` | PASS |
| `C:/Users/wuxi3/Desktop/musme/internal/player/metrics.go` | `856729e7bdc3b5b0209b94c90d43ddf459d3251aaa5ffb09dafe806cd1274757` | PASS |
| `C:/Users/wuxi3/Desktop/musme/internal/player/starved.go` | `1b6c79fbdf3e084a80b957784481e4f867e1b4de3c4dae46279b1ccf30d1a09e` | PASS |

## Required next gates before any Exclusive rollout

| Gate | Required evidence | Current status |
|---|---|---|
| Exact negotiation | Requested/client/native formats and share mode checked before start; any mismatch is rejected or explicitly reported. | PARTIAL |
| Real stream, nonzero vectors | Known S16/S24 vectors at all supported rates, captured at the raw Exclusive render boundary with byte hashes and expected rounding/dither policy. | NOT_TESTED |
| Current musme integration | Adapter parity for device choice, seeking, stop/restart, latency, error display, and fallback visibility. | NOT_TESTED |
| Device lifecycle | Removal, default change, pinned-device loss, interruption, and recovery without stale callbacks or leaked COM objects. | NOT_TESTED |
| Sustained safety | Long-run load, race checks, callback allocation profile, deadline/xrun instrumentation, and fault injection. | NOT_TESTED |
| DAC claim | Independent DAC/analyzer evidence with enhancements and OS processing disabled. Application or Shared-loopback evidence is insufficient. | NOT_TESTED |

Until those gates pass, retain the current Shared backend and do not label an Exclusive attempt “bit-perfect.”
