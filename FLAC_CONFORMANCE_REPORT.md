# FLAC Conformance Report

**R3 deliverable — historical corpus evidence.** Analyzer version string: `0.1.0-r3.4`. Current canonical Windows probe SHA-256: `10ba27654a55fd6653abf35c80c45f99c8689dc8586590ef4d16b58b64ec669f`. Historical pre-rebuild probe SHA-256: `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1`. Corpus: `ietf-wg-cellar/flac-test-files` at `aa7b0c6cf32994c106ae517a08134c28a96ff5b2`.

## Evidence boundary

The 86-file result below belongs to the preserved pre-rebuild `c5b80e05…` executable, as recorded in `flac-conformance.json`. It was **not rerun** against canonical `10ba2765…`. The current probe's final execution evidence is the separate 233-file real-library scan; that scan is not a FLAC conformance corpus.

The text artifact `flac-conformance.log` is also historical, but its embedded summary names SHA-256 `44bccd24c35ee42eff88d7a036946b245963009bdc8eca5623347c5c1f19eac2`, not `c5b80e05…`. No binary with that latter hash is preserved in the delivery. The log and JSON therefore must not be presented as one hash-bound run, even though both report the same 86/86 outcome counts.

## Historical verdict

| Claim | Result | Status |
|---|---|---|
| The declared decode-or-explicit-reject harness policy passed on all 86 corpus files with pre-rebuild `c5b80e05…` | 86/86, with no crash, timeout, or process failure recorded in the JSON | PASS, historical only |
| The same corpus policy passed on current canonical `10ba2765…` | No run exists | NOT_TESTED |
| Every historical corpus file decoded to the end | 66 decoded; 9 were explicitly unsupported | FAIL as a universal-decode claim |
| Every faulty historical corpus file was rejected as corrupt without decoding to the end | 11/11 | PASS, historical only |
| This is full FLAC standard conformance certification | The corpus and analyzer support are bounded; no such certification was performed | NOT_TESTED |
| All FLAC decoders were compared | No; only this analyzer/probe was exercised | NOT_TESTED |

**“86 passed” means the historical harness policy passed. It does not mean 86 files decoded, and it is not a current-probe pass.** Legal but unsupported inputs return `INCONCLUSIVE/NOT_DECODED`; they are not mislabeled as corruption.

## Historical corpus outcomes

| Group | Files | Harness passed | Actual outcome |
|---|---:|---:|---|
| subset | 64 | 64 | 64 decoded to end; all 64 reported FLAC MD5 `MATCH` |
| uncommon | 11 | 11 | 2 decoded to end with MD5 `MATCH`; 9 explicitly unsupported |
| faulty | 11 | 11 | 11 rejected as `CORRUPTED`, none decoded to end |
| **Total** | **86** | **86** | **66 decoded, 9 unsupported, 11 corrupt-rejected** |

The two decoded uncommon files were blocksize 65535 and Rice partition order 15.

### Explicitly unsupported uncommon files

| File | Reason |
|---|---|
| changing samplerate | Mid-stream format change |
| increasing number of channels | Mid-stream channel-count change |
| decreasing number of channels | Mid-stream channel-count change |
| changing bitdepth | Mid-stream format change |
| 32 bps audio | 32-bit FLAC outside the current decoder support boundary |
| samplerate 768 kHz | Rate above the current 655,350 Hz support boundary |
| 15 bit per sample | Unsupported 15-bit FLAC |
| file starting at frame header | No valid `fLaC` signature/container start |
| file starting with unparsable data | No valid `fLaC` signature/container start |

The four mid-stream changes were initially capable of causing unsafe behavior or silent acceptance. Current source validates channel/rate/bit-depth before buffer writes: first-frame disagreement is corruption; a later format change is explicit unsupported input. This source inspection is not a substitute for a current corpus rerun.

## Historical acceptance policy

For `subset` and `uncommon`, the historical harness passed a file when either:

1. it reached `DECODED_TO_END` with `CLEAN` or `SUSPECT`; or
2. it returned `INCONCLUSIVE/NOT_DECODED` with an informational unsupported/decode finding.

For `faulty`, a file passed only when it returned `CORRUPTED` and did not reach `DECODED_TO_END`. Process failure, timeout, panic, missing report, or silent successful decode failed the harness.

This policy tests the analyzer's handling of the supplied corpus. It is deliberately weaker than a claim that every legal FLAC feature is implemented.

## Validations exercised or inspected

- `fLaC` signature and mandatory first 34-byte STREAMINFO.
- STREAMINFO maximum block size, minimum/maximum encoded frame size, sample rate, bit depth, channels, and total sample count against decoded frames.
- Frame channel-count validation before sample-buffer writes.
- Mid-stream format changes return explicit unsupported status.
- VorbisComment vendor/tag lengths and counts remain inside metadata-block boundaries.
- Legal UTF-8 Vorbis comment values are accepted; field names remain restricted ASCII.
- Frame-byte accounting excludes buffered read-ahead.
- FLAC MD5 is compared when present; absent MD5 remains `UNSET`, not a fabricated match.
- Truncation and malformed metadata return corruption rather than a clean shorter file.

## Evidence and reproduction boundary

Historical raw evidence in the research tree:

- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/results/flac-conformance.json` — summary binds `c5b80e05…`.
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/results/flac-conformance.log` — separate historical log naming `44bccd24…`.

Packaged copies are under `delivery/musme-fidelity-r0-r3/evidence/r3/historical/` and are classified in `EVIDENCE_INDEX.md`.

The historical runner was `r3/tests/run_conformance.py`. Its command pattern was:

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath \
  -o "C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/results/fidelityprobe.exe" \
  ./cmd/fidelityprobe
python "C:/Users/wuxi3/Desktop/musme-fidelity-research/r3/tests/run_conformance.py"
```

Those commands are a record of the historical method, **not commands executed in this packaging task**. Running them in the canonical research tree would overwrite preserved evidence. A future current-probe conformance run must use an isolated output directory, record the new executable SHA-256, corpus HEAD, toolchain, and raw output, and must not be described as a rerun of the historical result unless the historical binary is used.

The runner records each file's SHA-256, exit code, status, integrity, frame count, MD5 status, findings, and elapsed time. Its JSON summary binds the corpus commit, analyzer version, and probe SHA-256.

## Limits

| Area | Result | Status |
|---|---|---|
| Historical corpus policy | Passed as declared on `c5b80e05…` | PASS, historical only |
| Current canonical corpus policy | Not run on `10ba2765…` | NOT_TESTED |
| Decode coverage beyond the corpus | Not measured | NOT_TESTED |
| Full FLAC specification and all legal feature combinations | Not certified | NOT_TESTED |
| Long-run, allocation, and hostile-file fuzzing | Not completed | NOT_TESTED |
| Race detection | A C compiler is required by the race runtime and is unavailable in this environment | BLOCKED |
| Comparison with libFLAC CLI or other decoders | Not performed in this gate | NOT_TESTED |
