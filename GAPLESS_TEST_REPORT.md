# Gapless Test Report

**Phase R5 — NOT_TESTED / not implemented.** This report defines the acceptance gate for a future gapless implementation. It does not claim that the current player is gapless.

## Current evidence boundary

| Item | Evidence | Status |
|---|---|---|
| Current player has a next-track predecode path | Source contains `internal/player/ahead.go`; R5 did not validate sample-exact continuity through it | PARTIAL |
| Crossfade is a substitute for gapless | It is not; crossfade overlaps material and changes the signal | FAIL |
| Sample-exact next-track transition | No R5 execution evidence | NOT_TESTED |
| MP3/AAC encoder delay and padding compensation | No R5 execution evidence | NOT_TESTED |
| Device-format or sample-rate switch without a gap | No R5 execution evidence | NOT_TESTED |
| Corrupted-next-track recovery | No R5 execution evidence | NOT_TESTED |

## Required implementation behavior

1. Predecode the next track before the current track reaches its boundary.
2. Keep a continuous PCM buffer and preserve exact frame boundaries.
3. Apply codec-specific delay/padding handling for MP3 and AAC.
4. Reconfigure or resample before the boundary when the output format changes.
5. Skip, seek, pause, resume, cancel, and corrupt-next-track events must not leave stale audio queued.
6. Do not enable crossfade implicitly to hide a gapless defect.

## Required test matrix

| Case | Acceptance evidence | Status |
|---|---|---|
| Two contiguous FLAC tracks | No inserted, dropped, or repeated frames at the boundary; PCM hash of the joined signal matches the independently concatenated expectation | NOT_TESTED |
| FLAC tracks with different sample rates or channel counts | Output remains continuous and the transition point is documented | NOT_TESTED |
| MP3 and AAC tracks | Encoder delay/padding is removed according to decoder metadata; no leading or trailing silence beyond the source intent | NOT_TESTED |
| Manual next/previous | Exactly one transition occurs; rapid repeated input cannot duplicate or stale-queue audio | NOT_TESTED |
| Seek near the end | Predecode and seek race cannot emit old-track samples after the seek | NOT_TESTED |
| Pause/resume at the boundary | No unexpected frame loss, repeated frame, or fade artifact | NOT_TESTED |
| Corrupted next track | Current track finishes; error is surfaced; no stuck buffer or crash | NOT_TESTED |
| Device removal or format change | Playback stops or recovers explicitly; no claim of gapless hardware output without device evidence | NOT_TESTED |
| Long-run transition stress | No unbounded queue growth, leaked goroutines, or increasing latency | NOT_TESTED |

## Acceptance rule

R5 may be marked PASS only after automated frame-level tests and a real playback test pass on the retained backend. Until then, the product must not label the player “gapless.”
