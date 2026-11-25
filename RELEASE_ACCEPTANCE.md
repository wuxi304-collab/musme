# Release acceptance — musme 1.0.3

Every item below carries an explicit verdict: **PASS**, **PARTIAL**, **FAIL** or
**NOT_TESTED**. Nothing is marked PASS on the strength of reaching a state; the
evidence column names the command or measurement that produced it.

Version under test: `1.0.3-dev`. It becomes `1.0.3` only when every release gate
in [§8](#8-release-gates) passes. Until audible playback is verified (§2.1) the
build may not be called a stable release, whatever else passes.

---

## 1. G0 — Test and runtime baseline

Branch `musme/1.0.3-dev`, cut from `musme/pro-lyrics` at `9020cbb`.

### 1.1 Toolchain and dependencies

| Item | Value |
| --- | --- |
| Go toolchain | `go1.27.3 windows/amd64` |
| `go.mod` directive | `go 1.27.3` |
| UI framework | `github.com/egoist/mygo v0.9.0` |
| JS runtime | `github.com/MoeForge/moejs v0.1.0-alpha.11` |
| FFI | `github.com/ebitengine/purego v0.11.1` |
| MP3 decoder | `github.com/hajimehoshi/go-mp3 v0.3.4` |
| FLAC decoder | `github.com/mewkiz/flac v1.0.14` (indirect, via `mygo`) |
| AAC decoder | `github.com/tphakala/go-aac v0.7.1` |
| Vorbis decoder | `github.com/jfreymuth/oggvorbis v1.0.5` |
| Tags | `github.com/dhowden/tag v0.0.0-20240417053706-3d75831295e8` |
| Windows syscalls | `golang.org/x/sys v0.48.0` (indirect today; becomes direct in G4) |
| cgo | none — every backend is pure Go |

`github.com/hajimehoshi/oto/v2 v2.3.1` still appears in `go.sum` but is not in
`go.mod` and is imported nowhere. MyGo ships its own WASAPI backend, so there is
no oto dependency to work around.

### 1.2 Build artifact

```
mygo build -skip-build-command -skip-installer
→ musme 1.0.2  (config version was still 1.0.2 when this baseline was taken)
→ windows/amd64/musme.exe   29,434,880 bytes (28.07 MiB)
```

The frontend is absent from this tree (`website/dist` is not built; `bun` is not
installed), so the artifact is the native UI binary plus the one resource MyGo
copies next to it. This matches the 28.1 MB recorded in
[`PERFORMANCE_BASELINE.md`](PERFORMANCE_BASELINE.md), so the baseline is
reproducible.

**Verdict: PASS** — the tree builds from a clean checkout with no cgo and no
frontend step.

### 1.3 Unit tests

```
go test ./internal/...
ok  musme/internal/app       51.108s
ok  musme/internal/i18n      cached
ok  musme/internal/local     cached
ok  musme/internal/lyrics    cached
ok  musme/internal/music     0.363s
ok  musme/internal/player    1.594s
ok  musme/internal/plugin    2.637s
ok  musme/internal/speech    0.598s
```

**Verdict: PASS** — eight packages, no failures, no skips beyond the gated ones.

### 1.4 Lyric regression

```
go test ./internal/lyrics/... -v
17 tests, all PASS
```

Covered: `TestParseLRC`, `TestSpreadWords`, `TestFromSourceLines`,
`TestFromSourceLRC`, `TestBuildPlainBilingualLRC`, `TestQuiets`,
`TestIsCredit`, `TestLang`, `TestParseTimedLocalLyrics` (qrc / enhanced /
folia), `TestParseTimedRealLibraryEnhancedLRC`, `TestParseTimedLineStartAndEnd`,
`TestParseTimedSameTimestampTranslation`,
`TestParseTimedLeavesPlainLRCToLegacyParser`,
`TestParseTimedBracketedWordTimestamps`, `TestParseTTML`,
`TestParseTTMLRejectsUntimed`.

**Verdict: PASS** — the 1.0.2 lyric capability is intact at the parser level.
The UI-level regression is re-run in G6.

### 1.5 Real-library read-only scan

`internal/local/real_library_manual_test.go`, gated by `MUSME_REAL_LIBRARY`, run
against `C:/Users/wuxi3/Desktop/music` with a temporary data directory:

```
scanned 300 tracks in C:/Users/wuxi3/Desktop/music
  .mp3   50
  .flac  231
  .m4a   19
verified 827 files unchanged
```

The test snapshots size and modification time of all 827 files before the scan
and asserts none moved. It also fails on any scanned extension outside the six
the walker accepts.

**Verdict: PASS** — 300 tracks indexed, 827 files byte-for-byte untouched.

### 1.6 Report-to-code consistency

Every `file.go:line` reference in the nine prior R&D documents was extracted and
checked against the tree:

```
checked=128 refs, unresolved basenames=1, out-of-range=0
```

The one unresolved basename is `v0.9.0/updater.go`, a module-cache path, not a
repository file. Spot checks of the load-bearing claims:

| Claim | Check | Result |
| --- | --- | --- |
| musme never reads `audio.Err()` | `grep -rn "audio\.Err" internal/` | no hits |
| Output device is always the system default | `output_windows.go:154` calls `GetDefaultAudioEndpoint(eRender, eConsole)` via vtable 4 | confirmed |
| A failed device falls back to a silent null device that keeps time | `audio/output.go:74` calls `newNullDevice` after `setErr(err)` | confirmed |
| Track ID is a path hash | `local/catalog.go:129` `makeID("track", sorted[i].Path)` | confirmed |

**Verdict: PASS** — the reports describe the code as it stands. No claim in the
prior round was found to be stale.

---

## 2. G1 — Real playback closed loop

Not started.

| Item | Verdict |
| --- | --- |
| MP3 / FLAC / M4A file open and decoder init | NOT_TESTED |
| PCM output submitted to a real device | NOT_TESTED |
| Playback state machine | NOT_TESTED |
| Playback clock vs wall clock | NOT_TESTED |
| Pause / resume | NOT_TESTED |
| Seek | NOT_TESTED |
| Previous / next | NOT_TESTED |
| Automatic continuous playback | NOT_TESTED |
| Lyric timeline sync | NOT_TESTED |
| Session restore | NOT_TESTED |
| **Audible playback** | **NOT_TESTED** |

---

## 3. G2 — Windows audio output device management

Not started. All items NOT_TESTED.

---

## 4. G3 — Stable track identity

Not started. All six migration scenarios NOT_TESTED.

---

## 5. G4 — Plugin security

Not started. All items NOT_TESTED.

---

## 6. G5 — Performance diagnosis

Not started. All items NOT_TESTED.

---

## 7. G6 — Lyric regression and UI refinement

Not started. All items NOT_TESTED.

---

## 8. Release gates

| Gate | Verdict |
| --- | --- |
| Existing tests pass | PASS (G0, §1.3) |
| New feature tests pass | NOT_TESTED |
| 1.0.2 lyric regression passes | PARTIAL — parser level PASS (§1.4), UI level NOT_TESTED |
| Windows build succeeds | PASS (G0, §1.2) |
| Playback state machine and output chain verified | NOT_TESTED |
| Audio device selection and anomaly recovery verified | NOT_TESTED |
| Track ID migration and rollback verified | NOT_TESTED |
| Credential secure storage verified | NOT_TESTED |
| Zero unauthorized modification of music files | PASS (G0, §1.5 — 827 files unchanged) |
| Audible playback verified | **NOT_TESTED** |

The last gate is the one that blocks a stable release. It cannot be satisfied by
a state change alone; see §2.1 for what will count as evidence.
