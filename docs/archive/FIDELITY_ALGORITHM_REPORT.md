# Fidelity Algorithm Report

**R3 deliverable.** Analyzer: `0.1.0-r3.4`. Current canonical Windows probe SHA-256: `10ba27654a55fd6653abf35c80c45f99c8689dc8586590ef4d16b58b64ec669f`. Historical pre-rebuild probe SHA-256: `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1`. Evidence root: `C:/Users/wuxi3/Desktop/musme-fidelity-research/r3`.

## Verdict

| Claim | Result | Status |
|---|---|---|
| A replaceable `AudioAnalyzer` implementation exists | `fidelity.AudioAnalyzer` plus `New`, `AnalyzeFile`, scanner, and cache wrappers; current probe executed 233 real-library inputs | PASS for source/API inspection and bounded execution |
| WAV/FLAC integrity, PCM identity, bit depth, loudness, peak, clipping, and spectral measurements are implemented | Current real-library execution produced 210 complete and 22 partial/decode-error FLAC reports plus 1 unsupported report; synthetic/corpus coverage is historical | PASS for bounded execution; coverage limits below |
| Synthetic fixture status/detector gate on the current probe | No current-probe fixture run exists | NOT_TESTED |
| Historical synthetic fixture status/detector gate | Pre-rebuild `c5b80e05…`: 12/12 scored fixtures; exact historical denominators below | PASS, historical only |
| Real-library provenance accuracy is established | No independent labels exist for the local library | NOT_TESTED |
| True Peak is equivalent to FFmpeg's implementation on the current probe | No current-probe meter run exists; historical maximum observed disagreement was 1.180414 dB | NOT_TESTED current; historical FAIL |
| Full FLAC standard conformance is certified | Historical bounded corpus policy only; no current corpus rerun and no certification | NOT_TESTED |
| Fidelity is integrated into the player UI | R3 delivers the analyzer and probe, not R4/R9 integration | NOT_TESTED |
| Race safety is verified | Race execution requires a C compiler, which is unavailable | BLOCKED |

`CLEAN` means “no issue detected by this analyzer on the decoded input.” It is not a purity percentage, proof of lossless provenance, or a guarantee that the release is authentic. `SUSPECT` means a measured warning needs review. `INCONCLUSIVE` means the input was explicitly unsupported or could not support a conclusion. `CORRUPTED` means a structural, frame-count, or MD5 integrity failure was detected.

## Evidence identity and current scope

| Evidence | Binary binding | Status |
|---|---|---|
| Final real-library scan | Canonical `10ba27654a55fd6653abf35c80c45f99c8689dc8586590ef4d16b58b64ec669f` | Current; 233 reports and summary reconcile |
| Synthetic fixtures and FFmpeg/NumPy meter comparisons | Preserved pre-rebuild `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1` | Historical; not rerun on the canonical probe |
| FLAC corpus | JSON summary binds pre-rebuild `c5b80e05…`; the separate text log names `44bccd24…` and is not the same binary-bound run | Historical; log/JSON identity mismatch is disclosed |
| Choon comparison | Separate `choon 0.2.0`, SHA-256 `060890fe0fa3de82ae94bba8c4d1db5e01290ef06edf41cb1314993d252fa725` | Independent fixture evidence; not a musme-probe rerun |

The analyzer version string remained `0.1.0-r3.4` across the rebuild, so the executable SHA-256, not the version alone, is the evidence boundary. Packaged current and historical artifacts are indexed in `delivery/musme-fidelity-r0-r3/evidence/r3/EVIDENCE_INDEX.md`.

## Implementation map

| Area | Implementation | Evidence boundary |
|---|---|---|
| Source recognition | Magic-based `fLaC`, `RIFF`, and `RF64` detection; unsupported containers return `INCONCLUSIVE/NOT_DECODED` | Suffix is not treated as encoding proof |
| WAV | PCM 8/16/24/32-bit and IEEE float 32/64-bit; extensible valid-bit handling; RF64 data size | WAVE_FORMAT_EXTENSIBLE container width and valid bits are kept distinct |
| FLAC | Pinned `github.com/mewkiz/flac`; metadata/frame validation; STREAMINFO and MD5 checks | Legal features outside the declared support boundary are rejected explicitly |
| Canonical PCM hash | SHA-256 over a versioned header plus original-channel interleaved samples; integer PCM is left-aligned signed 32-bit LE, float PCM is float64 LE | Comparable across containers only when rate/channels/sample representation match |
| Effective bit depth | Lowest nonzero sample bit, adjusted for 32-bit left alignment | Measures used precision, not the history of the recording |
| Clipping | Repeated consecutive full-scale rail samples per channel | Not every isolated full-scale sample is counted as clipping |
| Sample peak | Maximum absolute normalized sample | Independent of interpolation |
| True Peak | 4× polyphase, 49-tap Hann-windowed sinc, with state across blocks and an EOF tail flush | Method-specific implementation, following the libebur128 algorithm family |
| Loudness | K-weighting biquads, 400 ms blocks, 100 ms hop, absolute -70 LUFS and relative -10 LU gating, channel-energy sum | Fixture-level comparison against FFmpeg, not a certification |
| LRA | 3 s windows at 100 ms hops, gated 10th-to-95th percentile spread | Not the same metric as sample dynamic range |
| Sample dynamic range | Sample peak minus mean RMS in dB | Never labeled `DR14` |
| Spectrum | 4096-point Hann FFT, at most 512 qualifying non-overlapping blocks; a block must contain at least 4096 frames; 99.9% energy rolloff | Heuristic provenance warnings only; null means no qualifying spectral result, not a negative finding |
| Scanner | Sequential analysis, context cancellation, pause/resume at item, hashing, and decode-progress boundaries, event emission | No mid-file checkpoint resume or OS priority control |
| Cache | Content SHA-256 + clean path + analyzer version; report/identity validation; atomic temporary-file replacement | Cache hits still read the file to establish identity; corrupted and incomplete reports are not accepted |

## Status policy

| Status | Trigger |
|---|---|
| `CORRUPTED` | Invalid container/frame structure, decode error, decoded-frame count mismatch, or FLAC MD5 mismatch |
| `INCONCLUSIVE` | Explicitly unsupported legal input or no decoded conclusion |
| `SUSPECT` | A warning such as clipping, possible bit filling, possible upsampling, possible lossy transcode, or True Peak at/above full scale |
| `CLEAN` | Decoded to end, integrity checks passed, and no warning/error finding |

Provenance remains `UNKNOWN` even when a spectral warning fires. A sharp cutoff can be intentional filtering, a master characteristic, or lossy encoding; it is never sufficient by itself to label a file “fake lossless.”

## Historical synthetic fixture results (pre-rebuild probe)

These results belong to pre-rebuild `c5b80e05…` and are preserved as historical evidence. They do not establish that canonical `10ba2765…` passed the fixture gate.

The generator controls provenance through deterministic filtered noise, tones, explicit bit filling, SoXR upsampling, MP3 encoding, MP3-to-FLAC transcoding, clipping, and truncation. The 15 manifest entries reconcile to 16 analyzer reports because `reference-fullscale-1k.wav` is an intentional meter reference. Twelve entries have complete ground truth; three are unscored generation intermediates.

| Check | Matches / denominator | False positives | False negatives | Status |
|---|---:|---:|---:|---|
| Overall status | 12 / 12 | 0 clean false positives / 5 clean | 0 / 7 non-clean | Historical PASS |
| Effective bit depth | 11 / 11 evaluable | — | — | Historical PASS |
| Bit filling | 12 / 12 | 0 / 10 negative | 0 / 2 positive | Historical PASS |
| Clipping | 12 / 12 | 0 / 10 negative | 0 / 2 positive | Historical PASS |
| Lossy-transcode heuristic | 12 / 12 | 0 / 11 negative | 0 / 1 positive | Historical PASS, narrow evidence |
| Upsampling heuristic | 12 / 12 | 0 / 11 negative | 0 / 1 positive | Historical PASS, narrow evidence |

The one-positive provenance denominators are a feasibility check, not an accuracy estimate. No confidence interval or production accuracy claim is justified.

### WAVE_FORMAT_EXTENSIBLE regression

Source inspection finds the 32-bit-container/24-valid-bit handling and a named regression test. The historical fixture run predates the canonical rebuild; this packaging task did not rerun Go tests. A 32-bit container carrying 24 valid bits is intended to report `pcm-24` and nominal depth 24 while decoding the physical 32-bit container width. A 16-significant-bit variant is intended to report effective depth 16 and bit filling. The regression test exists because the earlier implementation confused `wBitsPerSample` with `wValidBitsPerSample`.

## Historical meter validation and method disagreement

All rows below are pre-rebuild fixture evidence (`c5b80e05…`), not a current-probe FFmpeg comparison.

| Comparison | Scope | Maximum absolute error | Status |
|---|---|---:|---|
| NumPy 4×/49-tap reference | Independent implementation of the same algorithm | 0.000000 dB | Historical PASS |
| FFmpeg Integrated LUFS | 12 scored fixtures | 0.050473 LU | Historical PASS within 0.2 LU |
| FFmpeg LRA | 12 scored fixtures | 0.019798 LU | Historical PASS within 0.2 LU |
| FFmpeg sample peak | 12 scored fixtures | 0.000265 dB | Historical PASS within 0.2 dB |
| FFmpeg True Peak | 12 scored fixtures | 1.180414 dB | Historical FAIL within 0.2 dB |

FFmpeg's `ebur128=peak=true` resamples to 192 kHz with libswresample; that is not universally the same as a fixed 4× interpolator. The zero same-algorithm NumPy error is useful implementation evidence but is **not algorithm-independent validation**. The disagreement remains visible rather than being hidden by changing tolerances.

## Historical FLAC corpus policy

The pinned `flac-test-files` corpus contains 86 files. The pre-rebuild `c5b80e05…` run passed the declared decode-or-explicit-reject policy 86/86: 66 decoded to end, 9 legal-but-unsupported inputs returned `INCONCLUSIVE/NOT_DECODED`, and 11 faulty inputs were rejected as `CORRUPTED`. This is not a claim that all 86 decoded, not a current-probe rerun, and not full FLAC conformance certification. The separate `flac-conformance.log` names another historical hash (`44bccd24…`), so it is not represented as the log for the `c5b80e05…` JSON. Details are in `FLAC_CONFORMANCE_REPORT.md`.

## Independent choon fixture comparison

choon is evaluated as an independent oracle, not copied into musme. The comparison uses the fixed fixture manifest and choon's own hash-bound executable; it is not a rerun of either musme probe. Its license is **AGPL-3.0-only**; a sidecar or separate process does not automatically remove AGPL obligations.

| Property | Evidence |
|---|---|
| Source pin | `1674dd18b1495ed1fa7012a51fcef3a64843e23d` |
| Version | `choon 0.2.0` |
| Verdict semantics | Only a detected codec-frame grid makes a lossless-format file `likely_transcode` or `mixed_sources`; cutoff-only evidence is weaker |
| Short-input behavior | The 2–8 second fixtures are below choon's 30-second reliable-reading minimum, so most overall verdicts are `inconclusive` |
| Useful independent measurements | Effective bit depth, clipped-sample percentage, integrity problems, and codec-grid evidence remain usable even when the overall verdict is inconclusive |
| Demonstrated transcode detection | The MP3-to-FLAC fixture produced an MP3 grid with 4/4 agreeing segments |
| Demonstrated limitation | The SoXR-upsampled fixture did not receive choon's `upsampled` flag |
| Build provenance | PASS: rebuilt with `cargo build --locked --release` from clean pinned source; executable SHA-256 `060890fe0fa3de82ae94bba8c4d1db5e01290ef06edf41cb1314993d252fa725` |
| Upstream test suite | BLOCKED: `cargo test --locked` stopped before tests because `cmake` is missing for `opusic-sys` |

The clean pinned rebuild and scored run are recorded in
`../musme-fidelity-research/r3/results/choon-run.json`; complete detector results
are in `choon-validation.json` and `choon-validation.csv`.

| Detector | Matches / denominator | False negatives | False positives |
|---|---:|---:|---:|
| Effective bits | 11 / 11 | 0 | 0 |
| Bit filling | 12 / 12 | 0 / 2 | 0 / 10 |
| Clipping | 12 / 12 | 0 / 2 | 0 / 10 |
| Lossy transcode | 12 / 12 | 0 / 1 | 0 / 11 |
| Upsampling | 11 / 12 | 1 / 1 | 0 / 11 |
| Integrity | 12 / 12 | 0 / 1 | 0 / 11 |

Choon's overall result is **FAIL** on this fixture set because it missed the
single synthetic upsampling case. Overall-verdict accuracy is not scored because
most fixtures are shorter than its 30-second analysis minimum.

The reproducible scorer is `r3/tests/run_choon_validation.py`. It requires exact fixture/report/measure reconciliation, rejects duplicate or stale inputs, binds the clean pinned rebuild to the executed binary, and reports positive/negative denominators and both false positives and false negatives. Overall-verdict accuracy is explicitly not scored on these short fixtures.

## Current real-library regression

The local index contains 302 tracks: 233 FLAC, 50 MP3, and 19 M4A. The runner suffix-selected 233 WAV/FLAC candidates; all 233 had a `.flac` suffix. The 69 MP3/M4A files were not scanned. Magic-based recognition then identified 232 FLAC inputs that produced complete or partial measurements and 1 unsupported input.

The canonical `10ba2765…` run produced 210 `DECODED_TO_END`, 22 `DECODE_ERROR`, and 1 `NOT_DECODED` result. Status counts were 161 `SUSPECT`, 1 `INCONCLUSIVE`, 49 `CLEAN`, and 22 `CORRUPTED`. Before/after size, nanosecond mtime, and SHA-256 were unchanged for all 233 scanned inputs; a separate packaging-time audit also matched all 233 current files to their raw report hash, mtime, and size. This is file-identity/read-only evidence, not a claim that all 233 audio files passed integrity.

No independent provenance labels exist for the real library. Its status, integrity, format, finding, and resource counts are regression/performance evidence only; they cannot produce a false-positive or false-negative accuracy claim. Effective-bit/bit-fill denominators include partial corrupted decodes, clipping findings differ from raw nonzero counts, and spectral heuristic coverage is incomplete. See `AUDIO_ENGINE_PERFORMANCE_REPORT.md` for exact denominators and caveats.

## Independent-review regressions

Two read-only review passes found concrete defects in the first R3 implementation. R3.4 source contains the following resolutions and named regression tests. They were inspected, not rerun in this packaging task; the historical fixture pass is not carried forward as current-probe evidence.

| Reviewed defect | R3.4 resolution | Regression evidence |
|---|---|---|
| Cache hashed one file version and could store a report decoded from another | Analyzer hashes and decodes the same open descriptor; cache wrappers also require report SHA/path/version/required-field consistency | `TestCachesRejectReportForDifferentBytes`, `TestFileCacheRejectsIncompleteReports` |
| Legal FLAC frames with zero BPS did not hash samples for MD5 | Zero frame BPS is replaced with STREAMINFO depth before hashing | `TestFLACHashUsesStreamInfoBitDepth` |
| Paused scanner could finish progressless items | Pause is checked before every item; hashing now emits progress | `TestScannerPauseBlocksProgresslessItems` |
| Recognized but unsupported WAV codecs were marked corrupt | Codec support is checked before PCM-specific validation and returns `INCONCLUSIVE` | `TestUnsupportedWAVEncodingIsInconclusive`, `TestUnsupportedCompressedWAVIsInconclusive` |
| Nonzero extensible-WAV padding could mask bit filling and alter PCM identity | Reserved low bits must be zero; violations are decode errors | `TestRejectsNonzeroExtensibleWAVPadding` |
| LRA used disjoint 3-second windows | Windows now advance every 100 ms | `TestLoudnessRangeUsesOverlappingWindows` |
| RIFF extent and chunks after `data` were not validated | Declared RIFF/RF64 extent and all contained chunks are parsed and bounded | `TestRejectsDeclaredRIFFExtentPastEOF`, `TestRejectsMalformedTrailingWAVChunk` |
| RF64 sentinel data length was bounds-checked before substitution | Sentinel is replaced from `ds64` before the generic extent check | `TestAcceptsValidRF64WAV` |
| File cache could persist transient corrupted reports | Only complete `CLEAN`/`SUSPECT` reports are cached | `TestFileCacheDoesNotPersistCorruptedReports` |
| 8-bit PCM conversion was questioned in review | Code inspection shows bipolar conversion is correct; a direct regression test fixes the contract | `TestUnsigned8BitPCMUsesBipolarZero` |

## Deliberate limits

| Area | Status |
|---|---|
| MP3/AAC/M4A/DSD and other container decoding in the musme analyzer | NOT_TESTED / unsupported |
| Codec-grid identification in the musme analyzer | NOT_IMPLEMENTED; spectral warnings only |
| Current-probe synthetic fixture and FLAC corpus reruns | NOT_TESTED; preserved results are historical |
| Real-library provenance accuracy | NOT_TESTED |
| Long-duration and hostile-file fuzzing | NOT_TESTED |
| Allocation profiling and playback-priority interference | NOT_TESTED; sampled process memory is not allocation profiling |
| Race detection | BLOCKED by missing C compiler |
| UI, signal-path, Gapless, DSP, Wave, and Master-version integration | Future phases; not implemented here |
