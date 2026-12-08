# Roadmap — musme / MyGo Music Pro

**Priority order:** stability → lyric correctness → audio output.  
**Constraint:** no full rewrite; keep Go + MyGo native architecture; no Electron, no WebView.

## 1. Delivered in this round — 1.0.2

| Item | Status | Evidence |
|---|---|---|
| Git baseline and rollback branch | **PASS** | `musme/main` `ed7eae9`; `musme/pro-lyrics` `5fb3ba4` |
| Full source audit | **PASS** | `docs/archive/ARCHITECTURE_AUDIT.md` |
| Upstream and fork diff | **PASS** | `docs/archive/UPSTREAM_DIFF.md` |
| Issues #181, #177, #176, #159, #168, #165, #163, #157 triage | **PASS** | `docs/archive/ISSUES_REVIEW.md` |
| Local lyric matching + word-level timeline | **PASS** | `internal/lyrics/timed.go`, `timed_test.go` |
| Bilingual / enhanced LRC / TTML | **PASS** | `lyrics.go`, `ttml.go`, tests |
| Windows test-helper URL fix | **PASS** | `player_test.go` now uses `music.FileURL` |
| Real-library decode evidence | **PASS** | MP3/FLAC/M4A decode test |
| Native Windows build | **PASS** | `musme.exe` 28.1 MB |
| `go test ./internal/...` | **PASS** | all packages ok |
| Audible playback through UI | **NOT_TESTED** | no confirmed playing state in automation |

## 2. P0 — next

### 2.1 Windows output device enumeration and selection

**Status:** **NOT_TESTED / not implemented**.  
**Why:** no local device API exists; `audio.NewPlayer` uses the system default (`player.go:110,711`).

Plan:

1. Add a Windows WASAPI device-list module using already-present `purego`.
2. Keep shared mode as default; exclusive mode opt-in only.
3. Expose device list in Settings with current format and safe fallback.
4. Recreate endpoint on device-change notification; resume from saved position.
5. Validate on speaker, headphone and device-removal scenarios.

Acceptance: output device changes audibly; no crash on removal; session resumes; tests pass.

### 2.2 Device/playback state recovery

**Status:** **PARTIAL** (remote source heuristics exist; local device recovery absent).  
Plan: unified playback state machine with `Idle/Loading/Playing/Paused/Interrupted/Failed`, endpoint retry with backoff, and a user-visible recovery state.

### 2.3 Stable track IDs and incremental index

**Status:** **PASS** for stable IDs (1.0.3) — see `docs/TRACK_ID_MIGRATION.md`.
A track's ID is random and kept in `local/index.json`; a renamed or moved file
is followed by its bytes (`FileID` + `RecordingID`), a file that is away stays
as an unlisted ghost, and version 2 indexes migrate with a backup and
`legacyId`. The tests are in `internal/local/identity_test.go`.

Since: a file back exactly as it left (same size and modification time, as
from a re-plugged drive or a backup) stays listed again with its likes —
`TestTrackBackUnchangedIsListedAgain`; it used to stay a ghost for good.

Still open: the index is rescanned as a whole rather than updated
incrementally, and a re-encoded file is a new track (no acoustic
fingerprint). The original plan is in `docs/archive/LIBRARY_AUDIT.md`.

## 3. P1 — professional audio

| Feature | Current status | Plan |
|---|---|---|
| Gapless | **FAIL / not implemented** | Pre-decode next track and hand off at decoder end |
| Crossfade | **FAIL / not implemented** | Opt-in overlap with tested curve/duration |
| Signal chain | **NOT_TESTED** | ReplayGain → optional PEQ/AutoEQ → limiter; pure bypass |
| WASAPI exclusive | **NOT_TESTED** | Opt-in, never default |
| ReplayGain UI | **PASS** source; UI detail **PARTIAL** | Show gain/peak/active state in Now Playing |

## 4. P1 — library management

| Feature | Current status | Plan |
|---|---|---|
| SQLite index | **NOT_TESTED** | Replace/augment JSON index with stable schema and migrations |
| CUE virtual tracks | **NOT_TESTED** | Only from verified CUE; no fabricated track names |
| Quality analysis | **PARTIAL** / V4 external audit | Local worker with diff preview, backup and audit log |
| Multi-source metadata | **NOT_TESTED** | Metadata-only, opt-in, no audio upload |
| Local AI worker | **PARTIAL** speech only | Generalize to local analysis jobs |

## 5. P1/P2 — UI and performance

- Keep native MyGo components only.
- Adopt Apple Music-like spacing/typography and restrained audio-tool language.
- Improve library, playback stage, lyrics, settings, audio-detail and mini player.
- Keep all animations degradable; no continuous refresh while idle.
- Add runtime FPS/GPU HUD behind a dev flag.
- Keep `app/perf_test.go` frame budgets green before every UI change.

Status: source-level optimizations **PASS**; runtime FPS/GPU **NOT_TESTED**.

## 6. P2 — issues not implemented this round

| Issue | Plan |
|---|---|
| #168 cross-source timed lyrics | Opt-in catalog fallback with metadata-only requests, strict matching, timeouts, separate hit/miss cache; security review required |
| #165 floating lyrics | Separate always-on-top native window, opt-in, no desktop capture |
| #163 Windows taskbar controls | Thumbnail toolbar with play/pause/prev/next and progress state |
| #157 in-playlist search | Per-playlist filter over loaded track IDs |

## 7. Security work

| Item | Status | Next |
|---|---|---|
| Plaintext plugin credentials | **FAIL** | Migrate to OS credential store |
| Updater code path dormant | **PARTIAL** | Remove or explicitly document |
| Dependency license notice | **PARTIAL** | Add THIRD-PARTY/NOTICE file |
| Plugin process permission | **PARTIAL** | Show exact command/args before grant |
| Telemetry / audio upload | **PASS** | Keep invariants in CI checks |

## 8. Definition of done for later rounds

- `go test ./internal/...` **PASS**.
- Windows build **PASS**.
- Audible playback **PASS** on at least one real device.
- Device removal/switch recovery **PASS**.
- Lyric fixtures for QRC, enhanced LRC, TTML, bilingual and explicit-end LRC **PASS**.
- No fabricated lyrics, covers, metadata or CUE tracks.
- No music file modified without diff preview, backup, audit log and rollback.
- Every report item marked `PASS`, `PARTIAL`, `FAIL` or `NOT_TESTED`.

## 1.0.3-dev status (2026-11-26)

G0–G6 were executed in order, each committed and tested on its own:
`fefb40f` (G0 baseline), `12149cd` (G1 playback), `c945fb4` (G2 devices),
`05891e4` (G3 identity), `02d35cb` (G4 secrets), `d83ae3e` (G5 performance),
`a87a538` (G6 lyrics). The ledger is `docs/archive/RELEASE_ACCEPTANCE.md`.

Next gate, in order of priority:

1. **Audible playback — NOT_TESTED.** Follow `docs/archive/PLAYBACK_VALIDATION.md` §6 on a machine with a connected, unmuted output. Nothing else may promote this build to `1.0.3`.
2. Output switching and USB hot-plug — NOT_TESTED on a machine with two endpoints (`docs/archive/AUDIO_DEVICE_REPORT.md` §6).
3. GPU counters — NOT_TESTED (`docs/archive/PERFORMANCE_PROFILE.md` §10).

Version remains `1.0.3-dev`. The installed 1.0.1 was not overwritten.
