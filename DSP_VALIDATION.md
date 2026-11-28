# DSP Validation

**Phase R6 — NOT_TESTED / not implemented.** No Sound Studio DSP chain was added in R0–R3. This document records the current signal-processing boundary and the evidence required before any DSP feature can be accepted.

## Current engine facts

| Item | Current evidence | Status |
|---|---|---|
| Application mix format | Interleaved stereo `float32` at 48,000 Hz | PASS |
| Mixer output | Voices are summed and hard-clamped to `[-1, 1]`; no limiter, dither, or noise shaping is present | PASS |
| Playback volume | Squared gain is applied in the current player path | PASS |
| Existing resampler | Catmull-Rom for step ≤1; normalized 128-phase Kaiser-windowed sinc for step >1 | PASS |
| ReplayGain | Static source gain with preamp and peak cap; not a dynamic limiter | PASS |
| Sound Studio PEQ, shelves, filters, AutoEQ import, channel balance | Not implemented in R0–R3 | NOT_TESTED |
| Pure-mode PCM preservation | Not implemented or validated | NOT_TESTED |

## Required non-destructive design

- DSP settings are metadata and never rewrite source files.
- Pure mode bypasses all processing by default.
- Every control updates a real processing parameter; no decorative sliders.
- ReplayGain Track/Album, preamp, PEQ, shelves, peak filters, channel balance, and resampler quality are independently bypassable.
- Processing reports gain, clipping, True Peak, latency, and bypass state truthfully.
- Heavy DSP never runs on the UI thread or inside an audio callback.

## Required synthetic validation

| Test | Acceptance evidence | Status |
|---|---|---|
| Unity bypass | Bit-identical PCM within the declared bypass boundary | NOT_TESTED |
| Sine sweep | Measured magnitude/phase response matches the configured filter within a declared tolerance | NOT_TESTED |
| PEQ gain and Q | Center frequency, bandwidth, and gain match independent numerical analysis | NOT_TESTED |
| Shelves | Low/high shelf response and transition bandwidth match specification | NOT_TESTED |
| Peak filter | Cut frequency, gain, Q, and stability match specification | NOT_TESTED |
| Channel balance | Left/right gain law is monotonic and preserves polarity | NOT_TESTED |
| ReplayGain Track/Album | Gain calculation matches reference on controlled signals; preamp and peak cap are explicit | NOT_TESTED |
| Limiter/peak protection | Attack, release, gain reduction, and True Peak behavior are measured; no hidden clipping | NOT_TESTED |
| Resampler | Impulse, sweep, aliasing, latency, and passband error are measured at each supported rate | NOT_TESTED |
| Extreme settings | No NaN/Inf, runaway feedback, memory growth, or callback deadline failure | NOT_TESTED |
| Non-destructive guarantee | Source hashes and mtimes remain unchanged after every processing operation | NOT_TESTED |

## Acceptance rule

R6 may be marked PASS only when the implemented controls pass numerical signal tests and real playback testing. A settings UI alone is not DSP validation.
