# Audio Engine Performance Report

**Report date:** 2026-11-29

**Scope:** R3 canonical `fidelityprobe.exe` against the local musme index; read-only analysis, not playback

**Analyzer version:** `0.1.0-r3.4`

**Canonical probe SHA-256:** `10ba27654a55fd6653abf35c80c45f99c8689dc8586590ef4d16b58b64ec669f`

**Historical pre-rebuild probe SHA-256:** `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1`

**Probe size:** 4,829,696 bytes

**Current summary:** `C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/results/real-library-validation.json`

**Current raw reports:** `C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/results/real-library-probe.stdout.jsonl`

**Runner:** `C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/tests/run_real_library.py`

## Verdict and scope

| Question | Result | Status |
|---|---|---|
| Did the canonical probe complete the selected real-library scan and reconcile every report? | 233 inputs, 233 reports, and exact path-set reconciliation | PASS |
| Were the 233 scanned files unchanged? | Before/after size, nanosecond mtime, and SHA-256 matched for 233/233; a separate packaging-time audit also matched current files to raw report hash, mtime, and size | PASS for file identity |
| Did every scanned file pass audio integrity? | No: 210 decoded to end, 22 had decode errors, 1 was not decoded | FAIL as a universal-audio-integrity claim |
| Is real-library provenance accuracy known? | No independent ground-truth provenance labels exist | NOT_TESTED |
| Is the measured throughput playback speed or pure decode speed? | No; it includes hashing, decode, measurements, and JSON output in one sequential CLI | NOT_APPLICABLE |
| Was a packaged musme application built? | No; the package contains the independent analyzer probe only | NOT_BUILT |

The read-only/file-identity **PASS applies only to the 233 suffix-selected files that were scanned**. It does not extend to the 69 indexed MP3/M4A files, and it does not turn `SUSPECT`, `CLEAN`, or `CORRUPTED` analyzer statuses into provenance ground truth.

## Method and timing boundary

The runner performs these steps:

1. Hash the canonical probe and reject it unless it equals `10ba2765…`.
2. Read `C:/Users/wuxi3/AppData/Roaming/musme/local/index.json`; require all 302 indexed paths to exist.
3. Select paths by case-insensitive `.wav` or `.flac` suffix, reject duplicate selected paths, and launch one probe process with all selected paths. The probe analyzes them sequentially.
4. Before launch, hash every selected file and record size and nanosecond mtime.
5. Start a psutil sampler thread, then measure `time.perf_counter()` around `process.communicate()`. The sampler targets one memory/CPU/I/O sample every 20 ms and retains peak RSS/VMS plus the last observed CPU and I/O counters.
6. After the timed region, hash every selected file again and compare size, mtime, and SHA-256. Reconcile report paths, report SHA-256, and report nanosecond mtime against the baseline.
7. Write raw stdout/stderr and the JSON summary, then compute counts, durations, percentiles, and aggregate ratios.

The reported **798.4477009000257 s wall time excludes** runner pre-scan full hashing, process creation/launch, sampler-thread startup, stdout parsing and file writes, post-scan full hashing, and summary calculation. It includes the probe's own per-file SHA-256 pass, decode, measurements, and stdout serialization. The sum of per-file internal elapsed times is 798.258 s; the difference is consistent with process-level overhead outside those internal timers.

Per-file elapsed values come from the probe's integer-millisecond `time.Since` result. The runner's percentile function sorts 233 values and uses nearest-rank selection with `round((n-1)*fraction)`, not interpolated percentiles. Per-file realtime factor is `elapsed_seconds / duration_seconds`; partial corrupted files use their decoded-prefix duration.

The runner did not record CPU model, core count, power state, background load, cache temperature, or audio-device state. These are single-host, single-run results, not a hardware-independent benchmark. The binary records Go `1.27.3`, Windows/amd64, `CGO_ENABLED=0`, `-trimpath`, and `GOAMD64=v1`; see package `BUILD_INFO.json`.

## Input and outcome reconciliation

### Index and selection

| Item | Count / bytes | Denominator or interpretation |
|---|---:|---|
| Indexed tracks | 302 | Full local index |
| Indexed FLAC suffix | 233 | Selected as WAV/FLAC candidates |
| Indexed MP3 suffix | 50 | Not scanned |
| Indexed M4A suffix | 19 | Not scanned |
| WAV/FLAC suffix-selected candidates | 233 | All 233 selected paths had `.flac`; suffix is not encoding proof |
| Supported inputs reported by runner | 233 | Selected candidates, not magic-verified FLAC count |
| Unsupported indexed formats not scanned | 69 | 50 MP3 + 19 M4A |
| Selected bytes | 7,886,093,343 | 7.344497 GiB |
| Missing indexed files | 0 | Checked across all 302 indexed paths |

Magic-based analyzer recognition produced 232 `flac` encodings and 1 blank/unsupported encoding. Thus **232 FLAC inputs yielded complete or partial decoded measurements; 1 suffix-selected `.flac` input was unsupported and produced no decode conclusion**.

### Status and integrity

| Status | Files | Share of 233 scanned files | Interpretation |
|---|---:|---:|---|
| `SUSPECT` | 161 | 69.10% | One or more analyzer warnings; not proven fake lossless |
| `INCONCLUSIVE` | 1 | 0.43% | Unsupported/no decoded conclusion |
| `CLEAN` | 49 | 21.03% | No issue detected by this analyzer; not provenance proof |
| `CORRUPTED` | 22 | 9.44% | Structural/frame/decode failure detected |
| **Total** | **233** | **100.00%** | Status denominator |

| Integrity | Files | Interpretation |
|---|---:|---|
| `DECODED_TO_END` | 210 | Complete decode; all 210 report FLAC MD5 `MATCH` |
| `DECODE_ERROR` | 22 | Partial decode followed by an error; MD5 remains `PENDING` |
| `NOT_DECODED` | 1 | Unsupported input; no MD5 conclusion |
| **Total** | **233** | Integrity denominator |

The 232 recognized FLAC reports reconcile as 210 complete + 22 partial/decode-error. The remaining report is the unsupported input. File identity passed for all 233, but audio integrity did not.

### Recognized formats

| Rate / channels / nominal bits | Files |
|---|---:|
| 44.1 kHz / 2 / 16 | 155 |
| 44.1 kHz / 2 / 24 | 28 |
| 48 kHz / 2 / 16 | 8 |
| 48 kHz / 2 / 24 | 36 |
| 96 kHz / 2 / 24 | 5 |
| 0 / 0 / 0 | 1 unsupported |
| **Total** | **233** |

### Emitted findings

| Finding code | Emitted findings |
|---|---:|
| `true_peak_near_full_scale` | 192 |
| `sample_clipping` | 47 |
| `true_peak_over_0_dbfs` | 161 |
| `unsupported_or_invalid_source` | 1 |
| `decode_failed` | 22 |

Finding counts are not independent accuracy labels. A file can emit multiple findings. In addition, status finalization returns immediately for an already-`CORRUPTED` report, so clipping and over-full-scale warnings are not appended to those rows even when their numeric measurements are nonzero.

## Duration and throughput

| Duration measure | Seconds | Hours | Status |
|---|---:|---:|---|
| All report durations | 55,089.97956391723 | 15.302772 | Includes partial corrupted decodes |
| Partial duration from 22 `DECODE_ERROR` files | 4,875.361767857143 | 1.354267 | Not complete audio |
| Complete `DECODED_TO_END` duration | 50,214.61779606009 | 13.948505 | 210-file complete-decode subset |
| `NOT_DECODED` duration | 0 | 0 | 1 unsupported file |
| Timed wall | 798.4477009000257 | 0.221791 | 13.307462 minutes |

The summary's **68.99635317606744×** aggregate ratio is:

```text
55,089.97956391723 s decoded/partial report duration
---------------------------------------------------- = 68.99635317606744
798.4477009000257 s timed wall
```

Its numerator includes 4,875.361767857143 s of partial audio from corrupted files. It is therefore an aggregate **decoded/partial-audio processing ratio**, not complete-library playback throughput. For context only, complete-decoded duration divided by the same wall is **62.89030294590015×**; this derived ratio is not a separately timed complete-only run and still includes fixed process overhead.

The ratio is not pure decode throughput: each file is hashed before decoding, true peak/loudness/spectral measurements run on decoded samples, and JSON is serialized. It does not measure playback, DAC output, scanner/cache behavior, concurrent background priority, or interactive UI responsiveness.

## Per-file latency and resource use

| Metric | Value | Interpretation |
|---|---:|---|
| Per-file elapsed p50 | 3.247 s | 233 internal millisecond timings |
| Per-file elapsed p95 | 5.148 s | Same denominator |
| Per-file elapsed max | 8.637 s | Same denominator |
| Per-file realtime-factor p50 | 0.013714673489679403 | Median file processing time / reported duration |
| Per-file realtime-factor p95 | 0.018997145379490626 | Same definition |
| Process CPU | 799.46875 s | Last psutil sample; approximate |
| CPU / wall | 1.0012787927109357 | Approximately one CPU-second per wall-second; not multicore scaling evidence |
| Sampled peak RSS | 52,596,736 bytes | 50.160156 MiB; approximate 20 ms sampling |
| Sampled peak VMS | 57,618,432 bytes | 54.949219 MiB; psutil platform field, approximate |
| Memory samples | 39,058 | Sampling succeeded, but cadence is not a guarantee |
| Process read bytes | 15,745,595,138 | OS process I/O counter; not physical disk bytes |
| Process write bytes | 308,396 | OS process I/O counter |
| Resource sampling complete | `true` | At least one sample and non-null final CPU/I/O values |

RSS/VMS are sampled peaks, not exact maxima. The sampler can miss a short-lived peak and can miss the final interval after process exit. CPU and I/O are last observed values rather than authoritative process-exit accounting. Windows psutil `vms` is the platform's pagefile-usage field, not a portable promise about total reserved address space. Process read bytes are about 14.664228 GiB, close to two passes over the 7.344497 GiB input set, but cache effects mean this must not be described as physical storage traffic.

## Measurement denominators and known gaps

| Measurement | Result | Denominator and caveat |
|---|---|---|
| Effective bits below nominal | 0 | 0 / 232; the 1 unsupported file is excluded, and partial corrupted decodes are included |
| Bit-fill flagged | 0 | 0 / 232; same partial-decode inclusion |
| Files with nonzero clipped-sample count | 49 | 49 / 233 raw numeric counts |
| Emitted `sample_clipping` findings | 47 | 47 findings; 2 nonzero counts are on `CORRUPTED/DECODE_ERROR` rows that finalize before clipping warnings are appended |
| Numeric True Peak at/above 0 dBFS | 174 | Raw report measurements; corrupted-row finalization suppresses some warning findings |
| Emitted `true_peak_over_0_dbfs` findings | 161 | Emitted-finding count, not the numeric-measurement denominator |
| Upsampling heuristic flagged | 0 | 0 / 1 evaluated; only 1 of 5 eligible 96 kHz rows has a spectral result |
| Lossy-transcode heuristic flagged | 0 | 0 / 107 evaluated; 120 of 227 eligible ≤48 kHz rows have no spectral result |
| Spectral rolloff present | 108 | 108 / 233 overall: 107 low-rate + 1 of 5 high-rate rows |

Four of the five 96 kHz rows lack a spectral result and therefore lack an upsampling verdict. The analyzer only accumulates a 4096-point spectrum from blocks containing at least 4096 frames, up to 512 qualifying blocks. A null result means “not evaluated,” not “negative.” Likewise, the 107-file lossy denominator is a coverage-limited heuristic subset, not the whole lossy-capable library. No provenance false-positive/false-negative rate can be inferred from 0 flags in these subsets.

## Accuracy, playback, and lifecycle limits

- **Real-library FP/FN: NOT_TESTED.** There are no independent provenance labels. `SUSPECT` count 161 is not a false-positive count, and `CLEAN` count 49 is not an accuracy percentage.
- **Scope integrity:** 233/233 scanned files were unchanged and reconciled. The 69 unscanned MP3/M4A files were only checked for existence by the runner, not analyzed or before/after-hashed by this run.
- **Historical evidence:** synthetic fixture, FFmpeg/NumPy, and FLAC corpus results belong to pre-rebuild `c5b80e05…` (and the separate FLAC log's `44bccd24…`), not canonical `10ba2765…`. They are not used as current-probe performance or accuracy evidence.
- **Not playback:** no audio device, DAC, driver, exclusive/shared mode, audible output, gapless transition, or signal-path measurement was exercised.
- **Not pure decode:** hashing, loudness, true peak, spectrum, and serialization are included.
- **Not concurrency:** one sequential probe process; no playback contention, cache-hit run, scanner pause/resume run, low-priority scheduling, or race detector.
- **Not an allocation profile:** sampled process memory cannot attribute allocations or establish real-time safety.
- **Single run:** no repeated timing distribution, cold/warm-cache isolation, confidence interval, or before/after performance comparison is claimed.

## Evidence and verification

Current evidence packaged under `delivery/musme-fidelity-r0-r3/`:

- `bin/fidelityprobe.exe` — canonical probe.
- `evidence/r3/real-library-validation.json` — current summary.
- `evidence/r3/real-library-probe.stdout.jsonl` — 233 current raw reports; SHA-256 `240dc973b29c11f4e3065f2bedc92ebfbbc9744908410cbbece7d9e34fc806fa`.
- `evidence/r3/real-library-probe.stderr` — empty current stderr.
- `evidence/r3/real-library-rebuild-run.log` — current summary log.
- `evidence/r3/run_real_library.py` — exact runner copy; SHA-256 `926b190a3e8594e03da3966b294e6d498be6a1b4885fccaf0017acd71e076011`.
- `BUILD_INFO.json`, `evidence/r3/EVIDENCE_INDEX.md`, and `SHA256SUMS` — identity, provenance classification, and package integrity.

The runner is archival evidence, not a portable package entry point: it hard-codes the original research, index, and probe paths and requires Python plus psutil. Rerunning it writes the canonical research outputs and takes roughly the measured probe wall plus two full pre/post hashing passes. It was not rerun during packaging.

Verification performed for this report:

- Recomputed status, integrity, format, finding, duration, clipping, and spectral counts from all 233 raw JSONL rows and reconciled them to `real-library-validation.json`.
- Verified canonical/current probe SHA-256, summary SHA-256, raw stdout SHA-256, runner SHA-256, artifact existence, and sizes.
- Rehashed all 233 current library files against raw report SHA-256 and checked report size and nanosecond mtime: 233/233 matched, 0 mismatches.
- Ran `go version -m` on the canonical probe and `fidelityprobe.exe -version`; no rebuild was performed.
- Compared report mirrors byte-for-byte and checked package Markdown for stale current-probe hashes, unscoped historical PASS claims, missing performance evidence, and accidental musme-application claims.
- Generated and verified package `SHA256SUMS` after all package files were final.

No whole-repository Go build/test was run, no Go source/test/module file was edited, and no Git state was changed.
