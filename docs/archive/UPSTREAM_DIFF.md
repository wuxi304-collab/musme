# Upstream Diff Report — musme vs egoist/mygo-music

**Status:** **PASS** for diff/audit; no upstream code was overwritten.

## 1. Repository baseline

```text
local baseline:   ed7eae9 musme baseline: 1.0.1 with library audit panel
work branch:      musme/pro-lyrics
head:             5fb3ba4 Add opt-in real-library decode evidence test
upstream/main:    a717245 Fix the plugins page's copy breaking the website build
latest tag:       v0.1.26
```

Commands:

```bash
git init -q
git config user.name "musme local dev"
git config user.email "musme@localhost"
git remote add upstream https://github.com/egoist/mygo-music.git
git fetch upstream --tags
git diff --stat upstream/main HEAD
git diff --stat ed7eae9 HEAD
```

## 2. Diff size

| Comparison | Result |
|---|---|
| Baseline `ed7eae9` → `HEAD` | 13 files, 768 insertions, 12 deletions |
| `upstream/main a717245` → `HEAD` | 118 files, 1036 insertions, 208 deletions |
| Upstream latest release vs main | One website file difference only |

The larger upstream diff is mostly the deliberate fork rebrand, custom icon, module path change and the earlier 1.0.1 library-audit panel. It is not a rewrite of the MyGo native architecture.

## 3. Change categories

### A. Fork identity — **PASS**

- `mygo.config.ts`: `name: "musme"`, `identifier: "app.musme.player"`, `slug: "musme"`, URL schemes `musme` / `musme-dev`, version now `1.0.3-dev` (it was `1.0.2` when this diff was first recorded).
- `main.go`, plugin identity strings and data paths use `musme`.
- `resources/icon.png`: custom violet icon with white `m`, replacing the upstream icon.
- `README.md`: title and description now identify musme as a fork; no WebView claim removed.
- Upstream `updates` block remains absent from config.

### B. UI/theme — **PASS**

- `internal/app/ui_kit.go`: accent color changed from red to violet (`ui.Oklch(0.7, 0.17, 302)` and matching dark/light variants).
- Settings gained the “资料库审计 / Library Audit” section in 1.0.1, which opens the local V4 audit report.

### C. 1.0.2 lyric work — **PASS**

| File | Change |
|---|---|
| `internal/lyrics/timed.go` | Adapted QRC / enhanced LRC / explicit line-end parser from JourunJ fork. Uses `musme/internal/music`. |
| `internal/lyrics/timed_test.go` | Parser tests plus a real enhanced-LRC fixture copied from the user’s library. |
| `internal/lyrics/ttml.go` | New TTML parser for timed `<p>` and `<span>`. |
| `internal/lyrics/ttml_test.go` | Clock-format and word-timing tests. |
| `internal/lyrics/lyrics.go` | Plain same-time bilingual LRC rows are merged into line + translation. |
| `internal/local/local.go` | Sidecar search extended to `.qrc/.QRC/.ttml/.TTML`; timed parse results preferred. |
| `internal/local/local_test.go` | Integration tests for enhanced LRC, QRC, TTML and bilingual sidecars. |

### D. Test/portability fixes — **PASS**

- `internal/player/player_test.go`: test helper now uses `music.FileURL(path)` instead of hand-building `file://<drive>:...`, fixing a Windows-only test failure.
- `internal/player/real_library_manual_test.go`: opt-in, env-gated decode evidence test for real MP3/FLAC/M4A files. It skips unless `MUSME_REAL_LIBRARY` is set.

## 4. What was deliberately not taken from upstream/forks

- JourunJ fork’s README rewrite — not relevant to musme identity.
- Chinnsenn cross-source lyric catalog fallback (issue #168) — network/privacy/scope risk; documented in `ROADMAP.md`, not merged.
- Crossfade, taskbar, floating lyrics and in-playlist search remain out of scope. Windows output-device selection was implemented later in `1.0.3-dev`; see §5.

## 5. 1.0.3-dev follow-up (2026-11-26)

**Status: PASS** for the fork audit. No upstream code was overwritten, and no
new upstream fetch was performed during closeout; the diff sizes in §2 still
describe the earlier audit, not a fresh upstream comparison.

The work was cut from `musme/pro-lyrics` at `9020cbb` and kept in seven
independent code commits:

| Commit | Scope |
| --- | --- |
| `fefb40f` | G0 baseline and report/code consistency |
| `12149cd` | G1 playback-chain observability and output-error UI |
| `c945fb4` | G2 Windows output-device management |
| `05891e4` | G3 stable track identity and migration |
| `02d35cb` | G4 plugin secret store and permission hardening |
| `d83ae3e` | G5 performance instrumentation and evidence |
| `a87a538` | G6 lyric metadata, offset, toggle and UI regression |

New deliberate divergence from upstream:

| Area | Change | Verdict |
| --- | --- | --- |
| `vendor/github.com/egoist/mygo/audio/*` | Four vendored backend files patched through `go mod vendor`; device enumeration, pinned selection, status and mix-format reporting. `scripts/patch-mygo-audio.sh` replays the patches. WASAPI exclusive mode is still not used. | PASS |
| `internal/player/` | `Metrics()`, frame/peak/underrun counters, `AudioDeviceManager`, `MM_METRICS`, `MM_PLAY`, pprof hook. | PASS |
| `internal/local/` | Random 128-bit `TrackID`, separate recording/file identities, ghost tracks, v3 index, 300/300 migration from path IDs. | PASS |
| `internal/secret/`, `internal/plugin/`, `internal/app/updates.go` | Windows DPAPI store, plaintext migration, sealed plugin files, log redaction, fetch/installer source checks, updater gating. | PASS |
| `internal/lyrics/`, `internal/app/lyric_ui.go` | `*Info` parsers keep every 1.0.2 entry point; source/format/reason, global offset and original/translation toggle added without a UI redesign. | PASS |

Evidence lives in `PLAYBACK_VALIDATION.md`, `AUDIO_DEVICE_REPORT.md`,
`TRACK_ID_MIGRATION.md`, `SECRET_STORE_REPORT.md`, `PERFORMANCE_PROFILE.md` and
`RELEASE_ACCEPTANCE.md`. The native Go/MyGo architecture is unchanged: there is
no Electron, WebView, cgo or SQLite. Audible playback and output switching on a
second device remain **NOT_TESTED**, so no stable `1.0.3` release is claimed.

## 6. Rollback

`musme/main` at `ed7eae9` remains the untouched 1.0.1 baseline. The 1.0.3 work
is isolated on `musme/1.0.3-dev`; its last code commit is `a87a538`. The final
documentation/acceptance commit is documentation-only and does not alter the
binary.

To return to the 1.0.1 baseline:

```bash
git switch musme/main
```

To discard the 1.0.3 work branch:

```bash
git switch musme/pro-lyrics
git branch -D musme/1.0.3-dev
```

No music files under `C:\Users\wuxi3\Desktop\music` were modified by this branch.

## 7. R0 vendored decoder fixes (2026-11-26)

R0's full-library decode pass found two defects in the vendored MyGo decoders,
both local divergences from upstream:

| File | Fix | Evidence |
| --- | --- | --- |
| `vendor/github.com/egoist/mygo/audio/flac/flac.go` | Parenthesize the ID3 syncsafe size before adding the 10-byte header; stop at `STREAMINFO` sample count so trailing bytes return `io.EOF`. | `TestFLACID3TagSize`, `TestFLACTrailingBytes`, 300/300 real-library decode |
| `vendor/github.com/egoist/mygo/audio/aac/aac.go` | Parenthesize the ID3 syncsafe size before adding the 10-byte header. | `TestADTSID3TagSize` |

The first defect made `Alan Walker - Faded.flac` fail with
`flac: not a FLAC file`: the decoder computed ID3 offset 210766 instead of
210774 because `<<` binds tighter than `+` and `|` binds looser. The second
made `CHROMANCE - Wrap Me In Plastic.flac` return an invalid-sync-code error
after all 8,540,979 declared frames had decoded.

`scripts/patch-mygo-audio.sh` now replays these files too, so a future
`go mod vendor` does not silently drop the fixes. Verifying the replay exposed
that the stored `device.go.patch` was older than the vendored implementation
and would have removed the stale-device fallback; it has been refreshed to the
current file and the script is now idempotent. No upstream fetch was made, and
no claim is made that upstream has accepted these changes. Full evidence is in
`FILE_INTEGRITY_DIFF.md`; audible playback remains **NOT_TESTED**.
