# musme Design & Experience — Motion Profile

**Status:** D1–D5 implemented. Headless geometry, interaction and measured native 125% Stage checks pass; GPU, audible playback, 150/200% DPI and hot-plug remain NOT_TESTED.

## 1. Timing tokens

| Motion | Duration | Purpose |
|---|---:|---|
| Hover / tint | 120 ms | Immediate pointer feedback without delaying the action |
| Selection / state | 160 ms | Confirms a changed native control or route |
| Drawer / overlay | 220 ms | Spatial open/close transition; reversible |
| Cover-to-stage | 320 ms | Connects the player-bar cover to Now Playing |
| Lyric line glide | Playback-derived | Keeps the active line readable; not a decorative loop |

These are design targets for the existing native MyGo animations, not a claim that every platform paints at 60 Hz.

## 2. Mandatory stop conditions

`internal/app/ui_kit.go:124` treats either the desktop `ReduceMotion` preference or the persisted Energy Saver setting as reduced motion. Energy Saver is a user setting; the OS preference remains mandatory and cannot be disabled by Lab.

When reduced motion is active:

- Fog does not move or request decorative frames.
- Progress smoke and stage sparks are not drawn.
- Cover-to-stage morphs use the direct/reduced path.
- The D4 queue drawer uses its direct native path without the 220 ms enter/exit transition.
- The stage does not schedule repeated spring, glow, drift or spark frames.
- Playback, seeking, lyric-clock offset, text edits and transport remain operational.

Paused playback also stops stage sparks and progress smoke. Synthetic Lab previews never call the audio engine.

## 3. Frame scheduling

The lyrics pane asks for a frame when the next timed line begins. The stage uses `stageNextFrame` (`internal/app/ui_stage.go:171`) only while playing and not reduced:

- Active word spring/fill/glow requests animation frames.
- Drift is sampled a few times per second.
- A quiet gap waits for the next word or a bounded 250 ms refresh.
- Reduced motion skips this decorative scheduler entirely.

`TestReducedMotionStopsStageFrames` verifies that both the OS preference and Energy Saver leave no pending decorative stage frames after settling. Existing `TestNowPlayingFrameBudget` remains the normal-motion budget gate.

## 4. D3 verification

| Check | Result | Evidence |
|---|---|---|
| OS Reduce Motion stops stage frames | PASS — `-count=5` | `TestReducedMotionStopsStageFrames` |
| Energy Saver stops stage frames | PASS — `-count=5` | Same test |
| Energy Saver disables decorative Lab switches | PASS — `-count=5` | `TestLabSwitchAndScopedReset` |
| Reading size changes rendered lyric geometry | PASS — `-count=5` | `TestLyricReadingStyleChangesRendering` |
| Lyrics, Stage and Lab visual states | PASS — 11 headless frames inspected | `design-evidence/d3/` |
| Full internal suite | PASS — 9 packages | `go test ./internal/...` |
| MyGo vet | PASS | `go tool mygo vet .` |
| Windows development build | PASS — `1.0.3-dev` | SHA-256 `252c6d21952485e409abab3aa383afd7dedc23864dcdb66eea11d794d379e333` |

## 5. D4 overlay verification

The queue drawer uses the same 220 ms native enter/exit transition in normal motion and bypasses it when `reducedMotion` is true. Its open/close, Escape/backdrop, focus restoration and compact-control tests pass with `-count=5`; `TestQueueDrawerRestoresFocus` advances beyond the transition before checking restored focus. Lens has no decorative transition and cancels pending search work on every close path.

## 6. D5 native Stage verification

The Stage was opened with Ctrl+L immediately when each native window appeared. Sampling began after the opening transition, with the normal 60 Hz cap, one copied real song and a clearly identified temporary synthetic timed LRC.

| Build | Window | Sampled frames | p50 | p95 | Max | Playback |
|---|---|---:|---:|---:|---:|---|
| Baseline | 1180×780 physical / 944×624 logical, 120 DPI | 7,212 | 0.5 ms | 1.1 ms | 8.6 ms | 43/43 device-open, 0 underruns |
| Current | 1180×780 physical / 944×624 logical, 120 DPI | 7,104 | 0.5 ms | 1.1 ms | 7.9 ms | 43/43 device-open, 0 underruns |

The current native screenshot and accessibility tree showed the real track, active transport, Stage controls and a changing synthetic lyric line. An earlier current run that did not open Stage was retained as rejected evidence and is not counted. Raw verification is in `design-evidence/d5/verification.txt`.

Native GPU work, audible playback, display scaling beyond 125%, hot-plug behavior and hidden-window motion remain **NOT_TESTED**. The 48-image D5 matrix is deterministic headless MyGo Tester output at logical sizes, not a native Windows DPI matrix.
