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

- `mygo.config.ts`: `name: "musme"`, `identifier: "app.musme.player"`, `slug: "musme"`, URL schemes `musme` / `musme-dev`, version now `1.0.2`.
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
- Windows output-device, crossfade, taskbar, floating lyrics, in-playlist search — evaluated but not implemented in this round.

## 5. Rollback

`musme/main` at `ed7eae9` is the untouched 1.0.1 baseline:

```bash
git checkout musme/main
```

To discard the work branch:

```bash
git branch -D musme/pro-lyrics
```

No music files under `C:\Users\wuxi3\Desktop\music` were modified by this branch.
