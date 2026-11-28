# Audio Engine Acceptance

**Assessment date:** 2026-11-28

**Scope executed:** R0, R1, R3

**R3 analyzer:** `0.1.0-r3.4`

**Current canonical Windows probe SHA-256:** `10ba27654a55fd6653abf35c80c45f99c8689dc8586590ef4d16b58b64ec669f`

**Historical pre-rebuild probe SHA-256:** `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1`

**Overall result:** **PARTIAL**

Current-probe acceptance is bound to the final 233-file real-library run. Synthetic-fixture and FLAC-corpus results were produced by the preserved pre-rebuild probe and remain **historical**; they were not rerun against `10ba2765…`. The shared `0.1.0-r3.4` version string does not make the two binaries interchangeable.

`PASS` means the stated, bounded requirement was demonstrated. `PARTIAL` means useful evidence exists but material gaps remain. `FAIL` means a stated requirement was not met. `NOT_TESTED` means no execution evidence exists. `BLOCKED` means a prerequisite prevented execution.

## Phase acceptance

| Phase | Delivered evidence | Result | Status |
|---|---|---|---|
| R0 repository research | 25 pinned repositories audited for entry points, licenses, releases, maintenance, Windows/build constraints, and test evidence | No dependency was added and no unreviewed code was copied | PASS |
| R1 audio-backend validation | Current MyGo boundary audit; 32-request gominiaudio Shared/Exclusive silence matrix; 32-request CGO-flag repeat; independent go-wca format query; malgo/miniaudio build attempts | Stream-level `AudioBackend` is documented but not implemented; current MyGo Shared backend is retained | PARTIAL |
| R2 Hi-Fi Direct | No Exclusive product path, native-rate preference, fallback UI, or DAC validation was implemented | Reserved for a later validated phase | NOT_TESTED |
| R3 musme Fidelity | Replaceable analyzer, WAV/FLAC decoding and integrity checks, canonical PCM hash, bit-depth/peak/loudness/spectral metrics, scanner, cache, canonical Windows probe, historical synthetic/corpus gates, and final real-library run | Current synthetic/corpus gates were not rerun; real-library provenance accuracy is not measurable without independent labels; historical cross-method True Peak equivalence failed; race testing is blocked | PARTIAL |
| R4 Signal Path | Live-field and certainty specification only | Existing Signal popover is not the completed R4 implementation | NOT_TESTED |
| R5 Gapless | Acceptance plan only | No sample-exact gapless implementation or test run | NOT_TESTED |
| R6 Sound Studio | Current DSP boundary and validation plan only | No non-destructive DSP chain was implemented | NOT_TESTED |
| R7 Wave | No waveform cache, zoom, loop, marker, or spectrum integration was implemented | Future phase | NOT_TESTED |
| R8 Master versions | Entity model and non-destructive comparison specification only | No association database or preferred-version workflow | NOT_TESTED |
| R9 UI integration | No Fidelity/Signal/Sound Studio/Wave/Master UI was added | R0–R3 made no UI change; screenshots are `NOT_APPLICABLE` | NOT_TESTED |

## R1 acceptance detail

| Requirement | Evidence | Status |
|---|---|---|
| Audit actual PCM, mixer, resampling, clock, volume, and device behavior | Source-level audit recorded in `AUDIO_BACKEND_COMPARISON.md` and `SIGNAL_PATH_SPEC.md` | PASS |
| Independently build and run a Windows gominiaudio smoke probe | 32/32 primary and 32/32 CGO-flag attempts initialized, started, and passed bounded silence callback checks | PASS |
| Detect silent Exclusive fallback | S32/F32 Exclusive requests were not delivered exactly; only 9/32 total requests were exact | FAIL |
| Compare malgo/miniaudio | Builds blocked by absent gcc/clang; no migration recommendation | BLOCKED |
| Establish a replaceable stream-level `AudioBackend` | Contract documented; not implemented or wired into the player | PARTIAL |
| Prove bit-perfect output or audible quality | No nonzero end-to-end, driver, DAC, or listening evidence | NOT_TESTED |

The current `internal/player.AudioDeviceManager` is already a replaceable device-management surface. It must not be misreported as the missing stream-level backend implementation.

## R3 acceptance detail

| Requirement | Evidence | Status |
|---|---|---|
| Replaceable `AudioAnalyzer` | `internal/fidelity` source exposes `AudioAnalyzer`, `New`, `AnalyzeFile`, scanner, and cache wrappers; the canonical probe exercised the analyzer on 233 files | PASS for source/API inspection and bounded execution |
| WAV/FLAC integrity and measurements | Current probe: 233 suffix-selected files examined; 232 recognized FLAC produced complete or partial measurements, 1 was unsupported; 210 decoded to end, 22 had decode errors | PASS for scan execution only; not 233 audio-integrity passes |
| Synthetic status/detector gate on current probe | No current-probe fixture run exists | NOT_TESTED |
| Historical synthetic status/detector accuracy | Pre-rebuild `c5b80e05…`: 12/12 scored fixtures; 0 clean false positives / 5; 0 non-clean false negatives / 7; detector denominators are reported individually | PASS, historical only |
| FLAC corpus policy on current probe | No current-probe corpus run exists | NOT_TESTED |
| Historical FLAC corpus policy | Pre-rebuild `c5b80e05…`: 86/86 passed the declared decode-or-explicit-reject policy: 66 decoded, 9 explicitly unsupported, 11 corrupt rejected | PASS, historical only |
| Real-library read-only regression | Canonical `10ba2765…`: 233/233 report paths, SHA-256, nanosecond mtime, and size reconcile; before/after snapshots were unchanged; final measurements are in `AUDIO_ENGINE_PERFORMANCE_REPORT.md` | PASS for execution and file identity only |
| Real-library provenance false-positive/false-negative accuracy | No independent provenance labels exist for the local library | NOT_TESTED |
| Historical FFmpeg LUFS/sample peak/LRA agreement | Pre-rebuild fixture evidence: within 0.2 on 12 scored fixtures | PASS, historical only |
| FFmpeg True Peak equivalence on current probe | No current-probe meter comparison exists; historical maximum disagreement was 1.180414 dB and the methods differ | NOT_TESTED current; historical FAIL |
| Choon independent comparison | Separate pinned choon executable on the fixed fixture set: effective bits 11/11, bit fill 12/12, clipping 12/12, lossy 12/12, integrity 12/12, upsampling 11/12 | FAIL on that independent fixture gate; not a current musme-probe rerun |
| Choon upstream test suite | `cargo test --locked` stopped before tests because `cmake` is missing for `opusic-sys` | BLOCKED |
| Race safety | Race runtime requires a C compiler, which is unavailable | BLOCKED |
| Background pause/cancel/resume/cache/low priority | Pause/cancel and cache implemented; resume is item-granular; OS-level low priority is not implemented | PARTIAL |

`CLEAN` is not a purity percentage or proof of authentic lossless provenance. Spectral cutoff alone never establishes “fake lossless.”

## Deliverables

| Deliverable | Result | Status |
|---|---|---|
| `REPO_RESEARCH.md` | 25-repository audit and selection boundaries | PASS |
| `AUDIO_BACKEND_COMPARISON.md` | Backend comparison and proposed stream contract | PASS |
| `WASAPI_EXCLUSIVE_VALIDATION.md` | Bounded Shared/Exclusive matrix and exact-command evidence | PASS |
| `BIT_PERFECT_TEST_REPORT.md` | Explicit limits of bit-perfect claims | PASS |
| `FIDELITY_ALGORITHM_REPORT.md` | Current-probe scope, historical fixture/oracle results, and review-regression inventory | PASS as a scoped report |
| `FLAC_CONFORMANCE_REPORT.md` | Historical bounded corpus policy and unsupported/corrupt interpretation; current corpus rerun explicitly absent | PASS as a historical report |
| `SIGNAL_PATH_SPEC.md` | R4 specification only | PASS as specification |
| `GAPLESS_TEST_REPORT.md` | R5 acceptance plan; no execution claim | NOT_TESTED |
| `DSP_VALIDATION.md` | R6 validation plan; no execution claim | NOT_TESTED |
| `MASTER_VERSION_SPEC.md` | R8 entity and non-destructive rules | PASS as specification |
| `AUDIO_ENGINE_PERFORMANCE_REPORT.md` | Real-library measurement methodology, results, and limits | PASS as measurement report |
| `AUDIO_ENGINE_ACCEPTANCE.md` | This acceptance record | PASS |
| Independent Windows analyzer probe | `bin/fidelityprobe.exe` is the canonical `10ba2765…` binary, with build metadata and SHA-256 manifest; no packaged musme application was built | PASS |
| `SHA256SUMS` | Package integrity manifest | PASS |
| Key UI screenshots | No R0–R3 UI change | NOT_APPLICABLE |

## Security, license, and resource constraints

| Constraint | R0–R3 disposition | Status |
|---|---|---|
| 禁止上传本地音频 | No local audio was uploaded; analysis stayed local | PASS |
| 默认不使用收费API | No paid API was used | PASS |
| 第三方CLI及依赖必须锁定版本、校验来源和完整性 | Choon was rebuilt from a clean pinned commit with locked dependencies and hash-bound outputs; external tools were not bundled into musme | PASS |
| 原始文件零非授权修改 | Real-library validation compares size, mtime, and SHA-256 before and after; source files are opened read-only | PASS |
| 音频播放优先级高于后台扫描及可视化 | No player integration or concurrent playback-priority test was performed | NOT_TESTED |
| 不为了降低资源数字而牺牲播放稳定性 | No playback path was changed | PASS |
| 不得盲目引入所有依赖 | No new module or dependency version was introduced; the already-vendored `github.com/mewkiz/flac v1.0.14` was reclassified from indirect to direct for the analyzer | PASS |
| 不得未经许可证审核复制代码 | No third-party source was copied into musme; license boundaries are documented | PASS |
| 不得绕过商业音乐平台访问限制 | No platform restriction was bypassed | PASS |
| 不伪造纯度百分比 | No purity percentage is reported | PASS |
| 不根据频谱截止直接断定假无损 | Provenance remains `UNKNOWN`; warnings are heuristic | PASS |
| 禁止用Crossfade冒充Gapless | R5 remains explicitly unimplemented and untested | PASS |
| 禁止静默重采样后继续显示Bit-perfect | R1 documents fallback and forbids the label; R2 is not implemented | PASS |
| 不得虚报可听播放、硬件输出、真实无损、性能提升或算法准确率 | Reports separate measured facts, bounded tests, failures, and unknowns | PASS |

## Rollback boundaries

R0 and R1 are independent documentation commits and do not alter runtime behavior:

```sh
git revert 8f23a64  # R1 backend validation reports
git revert 3887fe7  # R0 repository research
```

R3 source, scoped specifications, and reports are isolated in the commit containing this acceptance record. Identify that commit with `git log -- internal/fidelity cmd/fidelityprobe` and revert only that commit if rollback is required; do not use broad reset, checkout, or clean commands. The independent delivery package remains outside the repository.

A fresh `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOAMD64=v1 go build -trimpath` of `./cmd/fidelityprobe` reproduced the canonical `10ba2765…` bytes exactly during final verification. This does not turn the historical synthetic/corpus results into current-probe evidence.

## Final disposition

Proceed with the retained MyGo Shared backend and the isolated R3 analyzer as research/engineering evidence. Do **not** advertise Hi-Fi Direct, bit-perfect output, gapless playback, Sound Studio, Wave, Master versions, real-library provenance accuracy, or production-ready race/lifecycle safety on the strength of R0–R3.
