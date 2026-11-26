# musme Design & Experience — UI Regression

**Status:** D0 baseline captured; implementation checks are added per stage.  
**Rule:** A green build or unit suite is not a visual acceptance result. Runtime claims below name the actual view, input and observed state.

## 1. Automated baseline

| Check | Command | Result |
|---|---|---|
| Internal behavior suite | `go test ./internal/...` | PASS — 9 packages |
| MyGo stored-value/goroutine checks | `go tool mygo vet .` | PASS — exit 0, no findings |
| Windows native build | `go tool mygo build -platform windows/amd64 -skip-installer` | PASS — 29,762,560 bytes |
| Baseline binary SHA-256 | `sha256sum build/windows-amd64/musme.exe` | `496e1457175a5d11be8addcd2a7c43755779672e01a0b736e909acd9e85b9549` |

The app suite took 60.300 s in this run. Existing performance and frame-budget evidence remains in `PERFORMANCE_PROFILE.md`; this UI iteration must not silently invalidate it.

## 2. Captured baseline

| Surface | Evidence | State |
|---|---|---|
| Empty library home | `design-evidence/baseline/home-empty.png` | Isolated runtime, no library selected |
| Empty home accessibility tree | `design-evidence/baseline/home-empty-accessibility.txt` | Native labels and controls captured |
| Experimental settings | `design-evidence/baseline/lab.png` | Existing three toggles, light theme |
| Supplied populated home | `musme_design_experience_kit/musme_design_kit/references/home-before.png` | Reference only |
| Supplied Lab | `musme_design_experience_kit/musme_design_kit/references/lab-before.png` | Reference only |

The baseline app was stopped after capture. Runtime configuration was isolated under `%TEMP%/musme-design-baseline.r5ePpd`; the installed application and music files were not intentionally modified.

## 3. Required runtime matrix

Each applicable row needs a screenshot and a written result. **NOT_TESTED** is a valid result; it is never converted to PASS because the code compiles.

| Surface | Light | Dark | 1280×800 | 1440×900 | 1920×1080 | 125% DPI | 150% DPI |
|---|---|---|---|---|---|---|---|
| Home / empty | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Home / populated | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Song list | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Playback stage | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Signal inspector | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Vault / audit | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Command palette | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |
| Lab | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED | NOT_TESTED |

A 200% DPI run is required when the host can emulate it; otherwise record **NOT_TESTED** with the reason.

## 4. Interaction regression

| Behavior | Procedure | Required observation | Status |
|---|---|---|---|
| Navigate home | Click Home from another route | Home renders, player state unchanged | NOT_TESTED |
| Empty library | Open home with no folders | One add/browse action; no invented counts | PARTIAL — baseline captured |
| Continue listening | Play a real track, return home | Real cover/title/progress; continue uses same queue | NOT_TESTED |
| Favorite | Click favorite on current track | Stable track ID stays liked after route change | NOT_TESTED |
| Seek click | Click a point on player progress | Position commits near the clicked fraction | NOT_TESTED |
| Seek drag/cancel | Drag preview, release outside/cancel | Preview may move; committed position does not | NOT_TESTED |
| Keyboard seek | Focus progress, use arrows/Home/End | Position changes by the declared step/bounds | NOT_TESTED |
| Queue | Open queue, choose a track | Current track and player bar update together | NOT_TESTED |
| Volume | Change volume independently | Volume changes without opening device/quality UI | NOT_TESTED |
| Signal truthfulness | Open quality with known and unknown fields | Known values shown; missing values read Unknown | NOT_TESTED |
| Lyrics seek | Click a valid lyric timestamp | Player seeks and current line relocates immediately | NOT_TESTED |
| Lyrics fallback | Use untimed/instrumental lyrics | No invented per-word timing; correct empty/instrumental state | NOT_TESTED |
| Vault filter | Click an audit metric | Filtered list matches the metric definition | NOT_TESTED |
| Command palette | Ctrl+K, type, arrows, Enter, Escape | Real local action runs; Escape restores focus | NOT_TESTED |
| Lab persistence | Toggle, restart isolated app | Value persists and takes effect without touching audio files | NOT_TESTED |
| Lab rollback | Restore defaults | Only documented experimental settings reset | NOT_TESTED |
| Compact width | Resize below 960 px | No page-level horizontal overflow; required controls remain | NOT_TESTED |
| Reduced motion | Enable OS reduce motion | Nonessential movement stops immediately | NOT_TESTED |

## 5. Layout and accessibility gates

For every changed surface, verify all of the following rather than judging the screenshot alone:

1. Measure the native window's logical width/height and DPI; do not infer CSS pixels from a bitmap.
2. Assert no horizontal page overflow at 1280, 960 and below 960 logical px.
3. Measure required control hit boxes; minimum target is 40×40 logical px unless the platform control is larger.
4. Tab through the surface. Focus must be visible, ordered and never trapped.
5. Check long titles, missing covers, zero results, offline tracks, unknown signal fields and error states.
6. Stop animations before acceptance screenshots and assert the surface is fully opaque/visible.
7. Confirm no decorative/runtime tool element is present in the saved screenshot.
8. Re-open transient surfaces after navigation to catch stale handles, duplicate timers and lost focus.

## 6. Performance regression

| Scenario | Method | Baseline | Required |
|---|---|---|---|
| Idle home | Frame stats plus process CPU after settle | No frames over 8 ms after first frame in prior profile | No sustained idle frame loop |
| Playback | Real WASAPI run with `MM_METRICS` | 0 underruns over prior 90 s run | No new underrun attributable to UI |
| Animated drawer | `MYGO_FRAME_STATS=1` during open/close | No design-iteration baseline yet | Active frames bounded; stop after transition |
| Hidden/minimized | Frame stats while hidden | Existing idle termination | No continuous UI animation frames |
| Cover-heavy home | Load real library and scroll | Existing 64 MB artwork cap | No cap regression or unbounded growth |

Target: active 60 Hz work p95 ≤16.7 ms on this machine, with startup frames reported separately. If GPU counters are unavailable, GPU utilization stays **NOT_TESTED**.

## 7. D1 theme and shell verification

| Check | Result | Evidence |
|---|---|---|
| Copper/Graphite light and dark palette | PASS | `TestDesignThemePreferences`, `-count=5` |
| Desktop text scale and high contrast | PASS — 1.5× text, stronger border/focus, product accent retained | Automated test |
| Opaque Windows sidebar | PASS | Native `design-evidence/d1/1-home.png`; pixel assertion in `TestSidebarOpaque` |
| Compact navigation below 960 logical px | PASS — Plugins click changes route | `TestCompactNavigationAndPlayerTargets`, `-count=5` |
| Required player targets at 900 logical px | PASS — play/progress/lyrics/queue/volume at least 40×40 | Same test; progress hit height corrected from 14 to 40 |
| Internal suite | PASS — 9 packages | `go test ./internal/...` |
| MyGo vet | PASS | `go tool mygo vet .` |
| Windows build | PASS — `1.0.3-dev` | `go tool mygo build -platform windows/amd64 -skip-installer` |

D1 native capture was taken at the host's 125% display scaling (1457×965 bitmap). It is visual evidence for the shell, not a substitute for the D5 DPI matrix. The first D1 capture exposed a black Windows sidebar material; the explicit opaque sidebar fill fixed it and the fresh capture was inspected. GPU, audible playback and hot-plug behavior remain **NOT_TESTED**.

## 8. Test authorship rules

Follow `AGENTS.md`: tests cover behavior that can break, not labels or static row order. UI tests use `ui.NewTester`, `newTestApp`, real model actions and accessibility labels. New UI tests run with `-count=5`; a flaky test is fixed or removed, not retried into a green result.
