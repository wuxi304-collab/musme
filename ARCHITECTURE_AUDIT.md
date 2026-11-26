# Architecture Audit — musme / MyGo Music Pro

**Date:** 2026-11-25  
**Repository:** `repos/musme-src`  
**Baseline:** `ed7eae9 musme baseline: 1.0.1 with library audit panel` on `musme/main`  
**Work branch:** `musme/pro-lyrics` → `5fb3ba4`  
**Upstream:** `a717245` (`v0.1.26`) on `https://github.com/egoist/mygo-music.git`  
**Status:** **PASS** for source-level audit; **PARTIAL** for runtime reporting

## 1. Method

This audit uses actual source files, repository history, executed tests, a native Windows build, and an isolated runtime launch. It does **not** infer implementation from README claims. Every implementation status below is tied to a file and line range where possible.

Commands used include:

```bash
git status --short --branch
git remote -v
git diff --stat upstream/main HEAD
go test ./internal/...
go tool mygo build -platform windows/amd64 -skip-installer -o ../mygo-pro-build
```

## 2. Actual module map

```mermaid
flowchart TD
    M[main.go] --> A[internal/app.Run]
    A --> S[makeSources]
    S --> L[internal/local.New]
    S --> P[internal/plugin.Discover]
    A --> PL[internal/player.New]
    A --> C[newArtCache / songCache]
    A --> B[boot → restoreSession]
    B --> PL

    L --> LS[local/scan.go: walk, readTags, index.json]
    L --> LC[local/catalog.go: immutable catalog, path-based IDs]
    L --> LL[local.Lyrics → ParseTimed / ParseTTML / legacy LRC]

    PL --> PQ[PlayQueue / Next / Prev / Jump]
    PQ --> LSK[loadSkipping]
    LSK --> DEC[openStream → MP3 / FLAC / MP4 / OGG / WAV / ADTS]
    DEC --> OUT[audio.NewPlayer → system default device]
    LSK --> PC[player.Cache / ahead prefetch / starved detection]
    LSK --> LG[loadLyrics → lyrics.FromSource]
    LSK --> GAIN[normGain / ReplayGain]

    P --> VM[moejs runtime / vm.ask]
    VM --> API[music.Source methods]
    API --> PERM[network / process / headers permissions]

    A --> UI[ui_*.go native MyGo views]
    UI --> POST[app.post → main-thread state]
```

## 3. Module boundaries and call chains

### Startup — **PASS**

`main.go:9-12` → `internal/app/app.go:324-455`.

Implemented sequence:

1. Single-instance lock (`app.go:329`).
2. Settings load (`app.go:341`) and i18n (`app.go:343`).
3. Source creation (`app.go:348` → `app.go:232-257`).
4. Artwork and song caches (`app.go:351-358`).
5. Player creation and media-key registration (`app.go:352`, `player.go:112-126`).
6. Window, menu, tray, session restore (`app.go:365-383`, `sources.go:181-184`, `session.go:73-95`).
7. Quit saves settings and session (`app.go:423-428`).

### Library import and indexing — **PASS**, with path-ID debt

`local.New` (`local.go:78-87`) loads `library.json`; `loadIndex` loads `index.json` with `indexVersion=2` (`local/scan.go:34,51-63`). `Rescan` (`scan.go:83-107`) runs a cancellable goroutine with a generation counter. `scan` (`scan.go:117-172`) walks folders, reuses unchanged entries by `(size, mod, cover)`, reads tags with GBK/Latin-1 fallback (`scan.go:399-489`), extracts ReplayGain (`scan.go:523-552`), deduplicates embedded covers by SHA-256 (`scan.go:557-572`), and swaps catalogs atomically (`scan.go:176-190`).

Stable IDs are `sha256(kind + "\0" + key)[:8]` (`catalog.go:82-85`). Track keys are still **absolute paths** (`catalog.go:129`), so rename/move invalidates likes, playlists, recent entries and session queue IDs. This is tracked as P1 technical debt.

### Playback, decode and output — **PARTIAL**

`PlayQueue/Next/Prev` (`player.go:182-220,401-430`) → `loadSkipping` (`player.go:663-739`) → `open` (`player.go:825-875`) → `openStream` (`player/stream.go:337-361`) → `audio.NewPlayer` (`player.go:711`).

Decoders present: go-mp3, MyGo FLAC/MP4/AAC, Ogg Vorbis, WAV, ADTS. Output uses `audio.NewPlayer` with the system default device only (`player.go:110,711`). There is no local output-device API in this source. Remote/PlaybackRemote devices exist only for plugin sources (`music.go:282-287`, `player/remote.go`).

ReplayGain is implemented as tag reading (`local/scan.go:523-552`) plus gain calculation (`player.go:558-567`) and a settings toggle. Gapless and crossfade are not implemented; `ended()` simply calls `Next()` (`player.go:164-180`), and `fader` is for pause/seek only (`player.go:69,464,483,605`).

### Lyrics — **PASS after 1.0.2 change**

`local.Lyrics` (`local.go:537-...`) now tries `.lrc/.LRC/.qrc/.QRC/.ttml/.TTML`, prefers timed parse results, keeps the first plain sidecar as fallback, then checks embedded tags. Parsers:

- `internal/lyrics/lyrics.go` — legacy LRC and translation matching.
- `internal/lyrics/timed.go` — QRC, enhanced LRC/Folia, explicit line-end LRC.
- `internal/lyrics/ttml.go` — TTML `<p>` lines and optional timed `<span>` words.

`lyrics.FromSource` consumes `music.Lyrics.Lines` with `Words`/`Translation` (`music.go:258-280`, `lyrics.go:66-107`).

### Plugins — **PASS**

`plugin.Discover` (`plugin.go:318-339`) → `Load` (`plugin.go:189-260`) → lazy `running/start` (`plugin.go:421-487`) with a moejs runtime, 256 MB limit, and stuck-restart. Calls are JSON over `vm.ask` (`plugin.go:536-577`). Permissions are enforced in `webOptions` (`plugin.go:492-508`), `Programs.Allows` (`plugin.go:94-123`) and headers handling.

### UI and state — **PASS**

All app state is main-thread-only (`app.go:54-56`); goroutines re-enter through `post` (`app.go:178-192`). Settings are JSON at 0600 (`app/settings.go:97-132`); session is atomic at 30-second cadence and paused means no work (`app/session.go:18-95`). Cover cache is an LRU with single-flight loads, pixel budgets and release timers (`app/artwork.go:38-106,189-363`).

## 4. Tests and evidence

- `go test ./internal/...` — **PASS**. The previous `TestPrevSkipsBack` failure was a Windows test-helper URL bug: it built `file://C:/...` manually, losing the drive letter in `PathOf`. It now uses `music.FileURL(path)`.
- Focused lyric tests — **PASS** (`mygo-pro-lyric-tests.txt`).
- Real-library decode evidence — **PASS** for MP3, FLAC and M4A (`mygo-pro-real-decode-log.txt`).
- Native Windows build — **PASS** (`musme.exe`, 28.1 MB, 3.5 s).
- Runtime launch — **PARTIAL**. Warm start to visible window measured 0.21 s; library scan produced 300-index entries and 296+ cover cache files. Audible playback was not established through UI automation, so playback state is **NOT_TESTED** rather than claimed.

## 5. Technical debt, prioritized

1. **P1 — Path-based track IDs** (`local/catalog.go:82-85,129`): rename loses likes/playlists/history. Needs content/tag-derived ID plus migration and index version bump.
2. **P1 — No local audio output-device selection** (`player.go:110,711`): system default only.
3. **P1 — Remote recovery is heuristic** (`player/remote.go:17-35`): fixed grace/settle/drift/failure constants, no reselection.
4. **P2 — Lyric provenance ambiguity**: first sidecar wins; 1500 ms nearest-time translation matching (`lyrics.go:131`) can mismatch.
5. **P2 — No gapless/crossfade** (`player.go:164-180,603-613`).
6. **P2 — Version/identity drift**: `mygo.config.ts` now says 1.0.2; upstream CHANGELOG ends at 0.1.26. This is intentional for the fork but must be maintained.
7. **P3 — Missing dedicated cache/settings/tray tests**.
8. **P3 — Taskbar integration is tray + media keys only**; no thumbnail toolbar.
9. **P3 — In-playlist search absent**; global search only.
10. **P3 — Memory/idle budgets are constants** requiring ongoing regression discipline.

## 6. Rollback

```bash
git checkout musme/main
git branch -D musme/pro-lyrics   # only if the work is to be discarded
```

The baseline commit `ed7eae9` restores musme 1.0.1 exactly. No music-library file was changed by this work branch.

## 1.0.3 follow-up (2026-11-26)

The branch `musme/1.0.3-dev` adds four layers without changing the Go + MyGo
native architecture: playback observability (`internal/player/metrics.go`), a
cross-platform device manager (`internal/player/device.go`), a persistent
random track identity (`internal/local/identity.go`) and a platform secret
store (`internal/secret`). MyGo's Windows audio package is vendored and four
files patched to allow explicit device selection; the patch is replayable from
`scripts/patch-mygo-audio.sh`. No Electron, WebView, cgo or SQLite was added.

`TRACK_ID_MIGRATION.md` supersedes this document's finding that a track ID is
a path hash. `SECRET_STORE_REPORT.md` supersedes the finding that plugin
credentials are plaintext. `RELEASE_ACCEPTANCE.md` holds the stage-by-stage
verdicts for G0–G6.
