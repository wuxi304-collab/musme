# musme Design & Experience — UI Regression

**Status:** D0 baseline captured; D1–D4 implementation checks are recorded. D5 native/runtime acceptance remains pending.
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
| Navigate home | Click Home from another route | Home renders, player state unchanged | AUTOMATED PASS — compact navigation changes route; native NOT_TESTED |
| Empty library | Open home with no folders | One add/browse action; no invented counts | PARTIAL — baseline captured; D2 not-scanned/no-folder states covered |
| Continue listening | Play a real track, return home | Real cover/title/progress; continue uses same queue | AUTOMATED PASS — real player track/position and Resume/Pause actions; audible/native NOT_TESTED |
| Favorite | Click favorite on current track | Stable track ID stays liked after route change | AUTOMATED PASS — D2 recent card requests its stable ID; native NOT_TESTED |
| Seek click | Click a point on player progress | Position commits near the clicked fraction | NOT_TESTED |
| Seek drag/cancel | Drag preview, release outside/cancel | Preview may move; committed position does not | NOT_TESTED |
| Keyboard seek | Focus progress, use arrows/Home/End | Position changes by the declared step/bounds | NOT_TESTED |
| Queue | Open drawer, jump, right-click, remove/move/clear | Shared current track; invalid current-row edits refused; duplicate enqueue suppressed | AUTOMATED PASS — open/close/focus/backdrop/jump/actions/removal rules, `-count=5`; native gesture NOT_TESTED |
| Volume | Change volume independently | Volume changes without opening device/quality UI | AUTOMATED PASS — Signal/volume exclusivity preserves level; native gesture NOT_TESTED |
| Signal truthfulness | Open quality with known and unknown fields | Known values shown; missing values read Unknown | AUTOMATED PASS — pre-decode, measured, remote and visible-field tests; native DPI/audio NOT_TESTED |
| Output selection | Click Signal → Output Settings | Existing Settings → Playback endpoint selector opens | AUTOMATED PASS — real click sets playback settings route; native window NOT_TESTED |
| Lyrics seek | Click a valid lyric timestamp | Player seeks and current line relocates immediately | NOT_TESTED |
| Lyrics fallback | Edit a word-timed line | Edited line uses line timing; original word timings remain unchanged | AUTOMATED PASS — `TestLyricDraftClearsWordTiming`, `-count=5`; native NOT_TESTED |
| Lyric draft | Edit, preview, audition, undo, apply and discard | Preview leaves player copy untouched; apply/discard remain in memory; audition seeks | AUTOMATED PASS — D3 draft/tools tests, `-count=5`; no file/tag writer |
| Vault filter | Click metric/availability and search | Filtered list matches metric definition; selected evidence follows the row | AUTOMATED PASS — metric/search/availability/evidence tests, `-count=5`; native NOT_TESTED |
| Vault audit | Run, cancel, retry; deliver obsolete completion | Progress visible; cancel stops loading; old completion cannot replace snapshot | AUTOMATED PASS — `TestVaultCancelAndRetry`, `TestVaultRejectsObsoleteAuditCompletion`, `-count=5` |
| Vault export | Export selected JSON report | Stable keys and selected path only; no indexed music mutation | AUTOMATED PASS — `TestVaultExportReport`; local no-write manifest test PASS |
| Command palette | Ctrl+K, type, arrows, Enter, Escape | Real local action runs; one debounce; stale replies rejected | AUTOMATED PASS — Lens command/search/stale/rebuild tests, `-count=5`; native focus restoration NOT_TESTED |
| Lab persistence | Toggle, restart isolated app | Value persists and takes effect without touching audio files | NOT_TESTED |
| Lab rollback | Restore defaults | Only documented experimental settings reset | AUTOMATED PASS — volume/device/offset preserved, `-count=5`; restart persistence NOT_TESTED |
| Compact width | Resize below 960 px | No page-level horizontal overflow; required controls remain | AUTOMATED PASS — 900×700 Home/Signal and 640×800 preview-first Lab; native resize NOT_TESTED |
| Reduced motion | Enable OS reduce motion or Energy Saver | Nonessential stage movement and frame requests stop | AUTOMATED PASS — `TestReducedMotionStopsStageFrames`, `-count=5`; other native surfaces remain D5 |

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

## 8. D2 Home and Signal verification

| Check | Result | Evidence |
|---|---|---|
| Continue Listening uses current track, clamped progress and shared transport | PASS — `-count=5` | `TestContinueListeningControlsCurrentTrack` |
| Recent card play/favorite/context actions use real track and stable ID | PASS — `-count=5` | `TestHomeRecentCardActions` |
| Local strip reads the real index and opens the real local songs route | PASS — `-count=5` | `TestHomeLocalLibraryUsesIndex`; temporary WAV directory only |
| Required Home/player controls remain reachable at 900×700 | PASS — `-count=5` | `TestHomeNarrowKeepsControlsReachable` |
| Signal hides premature/local-looking measurements for remote playback | PASS — `-count=5` | `TestSignalUnknownBeforeDecoding`, `TestSignalMeasuredPlayback`, `TestSignalRemoteDoesNotClaimLocalOutput` |
| Home Signal, player Signal and volume are mutually exclusive | PASS — `-count=5` | `TestSignalPopoversAreExclusive` |
| Signal fields have nonzero visible geometry | PASS — light/dark/narrow frames inspected | Same UI test plus six `design-evidence/d2/*.png` frames |
| Signal → Settings → Playback route | PASS — real Tester click | `TestSignalPopoversAreExclusive` |
| Home scroll position survives Now Playing; edges follow long content | PASS — `-count=3` | `TestCoveredPageKeepsItsPlace`, `TestScrollEdgesFollowContent` |
| English/Chinese catalog completeness | PASS | `go test ./internal/i18n` |

The first Signal render exposed a zero-height fields scroll caused by `Grow(1).Basis(0)` inside an intrinsically sized popover. The panel now computes explicit available height from its anchor; the UI test checks actual field geometry rather than only the data formatter.

The old long-Home fixtures stopped overflowing when playlists became one horizontal shelf. They now include a real recent-track shelf, preserving the original scroll-position and edge assertions without weakening them.

D2 screenshots are deterministic headless MyGo Tester frames at 1440×900 and 900×700 logical px, using generated test data. They are not native Windows DPI captures and do not prove audible playback, GPU behavior, hot-plug recovery or the D5 runtime matrix.

## 9. D3 lyrics, Lab and motion verification

| Check | Result | Evidence |
|---|---|---|
| Draft preview/apply/discard use only in-memory player lyrics | PASS — `-count=5` | `TestLyricDraftPreviewApplyDiscard` |
| Real draft text input reaches edits and preview without changing player copy | PASS — `-count=5` | `TestLyricDraftTextInputReachesPreview` |
| A stale draft cannot apply or discard over a new track | PASS — `-count=5` | `TestLyricDraftDoesNotCrossTracks` |
| Undo after apply synchronizes draft and playback; an applied edit can be reverted to original | PASS — `-count=5` | `TestLyricDraftUndoRestoresAppliedPlayback`, `TestLyricDraftCanApplyOriginalAfterEdit` |
| Discard and reopen leaves a usable edit map | PASS — `-count=5` | `TestLyricDraftCanEditAfterDiscard` |
| Edited lines clear stale word timing without mutating the source copy | PASS — `-count=5` | `TestLyricDraftClearsWordTiming` |
| Tools open from Lyrics; Edit Current Line opens one modal; Audition seeks | PASS — `-count=5` | `TestLyricToolsOpenAndAudition` |
| Reading size changes real lyric-row geometry; center alignment is applied | PASS — `-count=5` | `TestLyricReadingStyleChangesRendering` |
| Lab Energy Saver disables decorative controls; scoped reset preserves playback/safety settings | PASS — `-count=5` | `TestLabSwitchAndScopedReset` |
| Lab Demo preview and reset are visible in the first screen at 780 and 640 px widths | PASS — geometry assertion and inspected frames | `design-evidence/d3/d3-lab-narrow-{light,dark}.png` |
| OS Reduce Motion and Energy Saver stop pending decorative stage frames | PASS — `-count=5` | `TestReducedMotionStopsStageFrames`; `MOTION_PROFILE.md` |
| Lyrics / Stage / Lab / Draft visual matrix | PASS — 11 deterministic headless frames inspected | `design-evidence/d3/` |
| English/Chinese catalog completeness | PASS | `go test ./internal/i18n` |
| Full internal suite | PASS — 9 packages | `go test ./internal/...`; app 47.683 s in this run |
| MyGo stored-value/goroutine checks | PASS | `go tool mygo vet .` |
| Windows development build | PASS — `1.0.3-dev` | `build/windows-amd64/musme.exe`; SHA-256 `252c6d21952485e409abab3aa383afd7dedc23864dcdb66eea11d794d379e333` |

The first D3 frame pass exposed two evidence/layout defects: the dark narrow Lab frame overwrote the light filename, and the 640 px Lab preview fell below the first screen. The generator now writes distinct narrow light/dark files, and the compact layout places the Demo preview and scoped reset before the controls. The draft frame also uses the real edit path so its difference preview is populated.

D3 screenshots are headless MyGo Tester output at 1180×780, 1000×800, 900×700 and 640×800 logical px with synthetic data. They do not prove native DPI, GPU behavior, audible playback, hot-plug recovery or persistence across an app restart. The draft never writes a lyrics sidecar or audio tag.

## 10. D4 Vault, Lens and queue verification

| Check | Result | Evidence |
|---|---|---|
| Vault distinguishes measured zero from not scanned; unscanned cards cannot filter | PASS — `-count=5` | `TestVaultMetricsShowZeroAndUnknown`, `TestVaultUnscannedMetricDoesNotFilter` |
| Vault metric, availability and text filters use real snapshot fields | PASS — `-count=5` | `TestVaultMetricFilterAndEvidence`, `TestVaultSearchFiltersTracks`, `TestVaultAvailabilityFilters` |
| Vault duplicate zero is unknown without complete RecordingID + FileID coverage | PASS — `-count=5` | `TestVaultDuplicateZeroRequiresCompleteIdentity`; positive counts disclose incomplete coverage |
| Vault unreadable lyrics are errors, not missing lyrics | PASS — `-count=5` | `TestVaultUnreadableLyricsAreNotMissing`; public player lyric contract unchanged |
| Vault progress, cancel, retry and stale completion | PASS — `-count=5` | `TestVaultCancelAndRetry`, `TestVaultRejectsObsoleteAuditCompletion` |
| Vault export has stable JSON keys and selected-path write only | PASS | `TestVaultExportReport`; `0o600` output in `exportVault` |
| Vault never changes source catalog or library files | PASS — `-count=5` | `TestVaultSnapshotDoesNotWrite`, including before/after SHA-256 manifests |
| Compact Vault filters remain inside 760 px and clickable after scrolling | PASS — `-count=5` | `TestVaultCompactFiltersRemainReachable`; measured bounds and real clicks |
| Lens app shortcut, focus and real keyboard command | PASS — `-count=5` | `TestLensShortcutAndFocus`, compact `TestLensKeyboardExecutesRealCommand` |
| Lens source results play; unavailable results do not | PASS — `-count=5` | `TestLensSearchPlaysSourceResult`, `TestLensDisabledResultAndUnicodeMatch` |
| Lens rejects old query/closed/source replies and keeps one debounce across rebuilds | PASS — `-count=5` | `TestLensRejectsStaleSearchResults`, `TestLensRebuildKeepsSinglePendingSearch` |
| Lens Escape/backdrop dismissal cancels its pending search | PASS — `-count=5` | `TestLensDismissalCancelsPendingSearch` |
| Lens track context menu adds to the real queue once | PASS — `-count=5` | `TestLensResultAddsToQueue` |
| Queue drawer closes by button/Escape/backdrop and restores focus | PASS — `-count=5` | `TestQueueDrawerOpensAndCloses`, `TestQueueDrawerRestoresFocus`, `TestQueueDrawerBackdropCloses` |
| Queue row focus follows stable track identity through reorder/removal | PASS — `-count=5` | `TestQueueDrawerFocusFollowsTrack`; per-build queue snapshot prevents duplicate row keys |
| Queue actions preserve current audio and enforce row rules | PASS — `-count=5` | `TestQueueDrawerContextActions`, `TestQueueDrawerRemovalRules`; seven player queue tests |
| Clear Upcoming preserves played history for Previous | PASS — `-count=5` | `TestClearUpcomingKeepsHistoryAndCurrentTrack` |
| Duplicate enqueue/play-next still saves radio termination | PASS — `-count=5` | `TestDuplicateQueueEditSavesRadioTermination` |
| Every real queue edit ends radio continuation | PASS — `-count=5` | `TestQueueEditsEndRadio` |
| Compact queue actions and long titles stay inside the drawer | PASS — `-count=5` | `TestQueueDrawerClearUpcoming`, `TestQueueDrawerLongTitleStaysInsideCompactDrawer` |
| English/Chinese catalog completeness | PASS | `go test ./internal/i18n` |
| Full internal suite | PASS — 9 packages | `go test ./internal/...`; app 46.191 s in this run |
| MyGo stored-value/goroutine checks | PASS | `go tool mygo vet .` |
| Windows development build | PASS — `1.0.3-dev`, 30,115,328 bytes | `build/windows-amd64/musme.exe`; SHA-256 `c4b51672854acd5e1b1bc02a01a3bf2b1506780dbabdc725ac164c087abaa0d2` |
| D4 visual matrix | PASS — 12 deterministic headless frames regenerated and inspected | `design-evidence/d4/`; Vault/Lens/queue in light/dark at 1440×900 and 760×800 |

The first D4 Vault render crowded metric labels, values and detail into one line. Cards now use a fixed vertical hierarchy, and the batch preview calls the metadata count “issues” rather than falsely calling it completion. The final review also disabled unscanned metric cards, made incomplete duplicate identity conservative, preserved lyric read errors, kept Previous history when clearing upcoming rows, and saved radio termination even when a duplicate queue edit adds no row.

Queue rows and buttons use separate stable key namespaces. Each drawer build snapshots queue order and track values before assigning list keys, because a native menu action can mutate the player while MyGo is laying out the list; reading the live order during key lookup produced duplicate keys in the five-repeat regression. Focus now follows the song through reorder and removal, and Enter activates that same song.

Lens stops its pending debounce on query change, explicit close, Escape and backdrop dismissal, and rejects stale replies by generation, query, open state and active-library identity. `music.Source.Search` has no context parameter, so an already-running four-kind search cannot be aborted; this is a documented limitation, not a cancellation claim. Searches remain serial to avoid changing source concurrency behavior without evidence.

D4 screenshots are headless MyGo Tester output at 1440×900 and 760×800 logical px with synthetic data. They do not prove native Windows DPI, focus behavior under the real window manager, GPU, audible playback, hot-plug recovery or restart persistence. Those items remain D5/NOT_TESTED.

## 11. Test authorship rules

Follow `AGENTS.md`: tests cover behavior that can break, not labels or static row order. UI tests use `ui.NewTester`, `newTestApp`, real model actions and accessibility labels. New UI tests run with `-count=5`; a flaky test is fixed or removed, not retried into a green result.
