# PERFORMANCE_COMPARISON — musme 2.0

**Rule:** no speed-up is claimed without a measurement made in this pass. This pass changed data recording and tokens, not the render hot path, so it claims no performance improvement.

## 1. What was measured in this pass

| Item | Result |
|---|---|
| `go test ./internal/...` wall time | 81.7 s for `internal/app`, under 17 s for `internal/player`; other packages under 3 s |
| Windows build time | 3.8 s (MyGo, windows/amd64, `-skip-installer`) |
| Binary size | 29.7 MB |
| Binary SHA-256 | `e196eee8d228f8c09191504fff665d205c3b9ecd9564f1492f2016a813396325` |
| App launch | not measured in this pass |
| Idle CPU / GPU | not measured |
| Memory after scan | not measured |
| Frame budget of 2.0 surfaces | not measured |
| Audio underruns | not measured |

The new work is O(tracks) once per scan (provenance string per entry) and O(tracks) per Vault snapshot (five counters). It does not run per frame. No claim beyond that is made.

## 2. Earlier baselines (cited, not re-run)

| Document | What it records |
|---|---|
| `PERFORMANCE_BASELINE.md` | pre-redesign cold/warm start and idle figures |
| `PERFORMANCE_PROFILE.md` | DPI and interaction profile from the design iteration |
| `AUDIO_ENGINE_PERFORMANCE_REPORT.md` | decode/output timing from the audio iteration |
| `design-evidence/d5/performance-results.md` | same-machine D5 comparison |
| `design-evidence/d5/stage-*-summary.json` | active Stage frame timing |

Those figures belong to earlier trees. They are useful as a reference point only; the current tree includes uncommitted work that predates this pass.

## 3. What must be measured for 2.0 acceptance

1. **Cold start** to first visible frame and to first interactive frame, 5 runs, median and p95.
2. **Warm start** after a completed scan, 5 runs.
3. **Idle** CPU, GPU and private bytes for 10 minutes with nothing playing.
4. **Playback** CPU and private bytes for 30 minutes, with and without the stage open.
5. **Frame budget** of Home, Stage, Vault and queue drawer at 100/125/150/200%, active and idle.
6. **Scan cost** for a fixed library, cold and incremental, including cover extraction.
7. **Enrichment cost** per 100 tracks, with cache hit and miss separated.
8. **Audio** underrun count over a 30-minute session, shared mode.

Each measurement needs the same machine, build, library and window size as its comparison point, or it is not a comparison.

## 4. Known risks

- The Vault snapshot now does slightly more work per track; it already calls `os.Stat` and reads lyrics, so the added counters are negligible, but the claim is reasoning, not a measurement.
- The first scan after this change re-reads files that have no recorded cover provenance. That is a one-time increase in scan time, not a steady-state cost.
- Tokens are constants; they do not change runtime cost.
- No new frame loop, timer or background service was added.

## 5. Prohibited claims

- “Faster start-up” without the cold-start matrix.
- “Lower memory” without idle and playback private bytes.
- “Smoother” without frame-time p95 and p99 at the same DPI.
- “Bit-perfect” or “gapless” in any performance table; neither is implemented.
