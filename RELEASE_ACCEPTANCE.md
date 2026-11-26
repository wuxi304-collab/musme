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

**Verdict: PASS** — 300 tracks indexed, 827 files byte-for-byte untouched at
that snapshot. This is a historical recursive count; the current snapshot is
828 files (810 in the library root plus 18 metadata files). The reconciliation,
the five added LRC sidecars and the post-manifest ReplayGain changes are in
`FILE_INTEGRITY_DIFF.md`.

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

Full evidence in [`PLAYBACK_VALIDATION.md`](PLAYBACK_VALIDATION.md). The chain
became observable: `Player.Metrics()` counts the frames the stream gave the
mixer, the loudest of them, the reads that waited, and whether the output device
opened; `MM_METRICS` and `MM_PLAY` drive and record a real build from a script.

| Item | Verdict | Evidence |
| --- | --- | --- |
| MP3 / FLAC / M4A file open and decoder init | PASS | `TestPlaybackDecodesEachFormat`; binary run: mp3, flac, m4a all `DeviceOpen` |
| PCM submitted to a real device | PASS | `DeviceOpen` true in 347/347 binary samples |
| The device renders it | PASS | loopback peak 0.06–0.41 while playing, 0.000000 while paused |
| Playback state machine | PASS | `TestPlaybackPauseResume`, `PrevNext`, `Seek`, `GoesOnToTheNext` |
| Playback clock vs wall clock | PASS | 1000 ms per second, sample after sample |
| Audio buffer and underruns | PASS | 0 underruns across 347 binary samples and every test |
| Pause / resume | PASS | frames and position frozen, then resumed |
| Seek | PASS | test level, lands within a second and plays on |
| Previous / next | PASS | including wrapping from the first |
| Automatic continuous playback | PASS | test level |
| Lyric timeline sync | PASS | parser and clock; the drawn timeline is G6's |
| Session restore | PASS | test level: loads paused at its position, plays from there |
| Device error surfaced, not hidden | PASS | `OutputErr()` on the player bar and station page |
| **Audible playback** | **NOT_TESTED** | see §2.1 |

### 2.1 Audible playback

The loopback reading proves musme's samples entered the default endpoint's mix
at a nonzero level, and that the mix fell to exactly zero when musme paused. It
cannot prove a speaker was connected, unmuted, or loud enough to hear: a muted
endpoint still meters. Marking this PASS would be claiming a listener's
experience from a meter.

`PLAYBACK_VALIDATION.md` §6 gives the steps that close it: run the build with an
isolated configuration, listen, pause, resume, skip, let a song end, then check
that every line of the metrics file says `DeviceOpen:true`, `DeviceErr:""`, and
`Underruns:0`.

Until someone does that, this gate stays NOT_TESTED and the build stays
`1.0.3-dev`.

---

## 3. G2 — Windows audio output device management

Full evidence and the decision record in
[`AUDIO_DEVICE_REPORT.md`](AUDIO_DEVICE_REPORT.md). MyGo has no device API at
all, so the dependency tree was vendored and the Windows backend patched:
`audio.Devices`, `audio.SetOutputDevice`, `audio.Output`.

| Item | Verdict | Evidence |
| --- | --- | --- |
| Device enumeration | PASS | `TestAudioDevicesListed`; binary lists "扬声器 (Realtek(R) Audio)" |
| System default option | PASS | `TestPlayToSystemDefault` |
| Explicit device selection | PASS | `TestPlayToChosenDevice`; binary `DevicePinned:true` |
| Selection kept across restarts | PASS | binary run from `settings.json` |
| Safe fallback when the device is gone | PASS | stale ID → default, `audioDevice` cleared from settings |
| Default-device-change handling | PASS by design, NOT_TESTED | a pinned device ignores the default; needs two endpoints |
| Switching during playback | NOT_TESTED | one render endpoint on this machine; test skips |
| USB hot-plug recovery | NOT_TESTED | no USB audio device to unplug |
| Output device error shown | PASS | `OutputErr()` on the player bar and station page |
| Negotiated rate, channels, sample format | PASS | `48000 Hz, 2 channels, 32 bits, float` from `GetMixFormat` |
| Cross-platform `AudioDeviceManager` | PASS | `internal/player/device.go`; macOS and Linux show no picker |
| WASAPI exclusive mode | Not attempted | out of scope, as asked |
| Playback unaffected by the patch | PASS | all G1 tests, loopback peak still 0.178 |

The pinned-device trap was the real work here: `output_windows.go` polls the
default endpoint every 500 ms and reopens on a difference, which would have
dragged a pinned device back to the default twice a second. The poll now splits,
and the binary shows position advancing exactly 1000 ms per second with zero
underruns over 19 samples.

---

## 4. G3 — Stable track identity

Full evidence, the identity model and the migration's rollback in
[`TRACK_ID_MIGRATION.md`](TRACK_ID_MIGRATION.md). A track's ID used to be a hash
of its path; it is now a random 128-bit ID kept in the index, and the path is
only where the bytes happen to be.

| Item | Verdict | Evidence |
| --- | --- | --- |
| Persistent Track UUID, not a path hash | PASS | `TestStableIDs`: 32 hex characters, stable across rescan and restart |
| Logical / recording / file / sample / PCM / fingerprint kept apart | PASS | `identity` struct; `ContentHash`, `PCMHash`, `Fingerprint` reserved and documented as not computed |
| Favourite survives a rename | PASS | `TestLikeSurvivesRename` |
| Playlist survives a move | PASS | `TestPlaylistSurvivesMove`, across folders |
| Logical ID survives a metadata change | PASS | `TestIDSurvivesMetadataChange`; counted as `RecordingVersion` |
| Same-name different recordings stay distinct | PASS | `TestSameNameDifferentRecordingsStayApart` |
| Temporarily offline track keeps its history | PASS | `TestOfflineTrackKeepsHistory`; ghost, `Unavailable` |
| Migration of old path IDs | PASS | `TestMigrationFromPathIDs`; real index: 300 of 300 kept their IDs in 0.52 s |
| Migration failure can be fully rolled back | PASS | `index.json.v2.bak` + `legacyId`; restore-and-reopen half of the same test |
| Existing favourites, playlists, history, session, lyric cache | PASS | All named IDs already, so none needed rewriting; `library.json` untouched |
| No SQLite introduced | PASS | JSON index; the existing persistence was enough |
| Incremental indexing | PASS | Only files whose size, mtime or identity changed are read |
| File-move and rename recovery | PASS | By `FileID` + `RecordingID`, each away track adoptable once |
| No automatic merge of different recordings | PASS | `claim.adopt` refuses unless both match |
| Real music library untouched | PASS | `MUSME_REAL_LIBRARY`: 300 tracks, 827 files, size and mtime unchanged |
| Ghost cap (2000, newest kept) | PASS by inspection | `pruneGhosts`; no test, by choice |

Tests repeated with `-count=5` to rule out flakiness: `ok 1.665s`. Three existing
tests encoded the old contract — a vanished file leaving playlists, likes and
history — and were updated to the requirement that a track whose file is away
keeps its place.

---

## 5. G4 — Plugin security

Full audit, store design and verdicts in
[`SECRET_STORE_REPORT.md`](SECRET_STORE_REPORT.md). A plugin's `storage.json`
and `settings.json` held tokens in plain JSON; they are now sealed at rest,
with a cross-platform store and a migration that needs no change to any plugin
API.

| Item | Verdict | Evidence |
| --- | --- | --- |
| Cross-platform `SecretStore` interface | PASS | `internal/secret.Store`; Windows `dpapi`, elsewhere `plain` |
| Windows DPAPI, no cgo, no new module | PASS | `TestWindowsUsesDPAPI`; real `CryptProtectData` round trip |
| Secrets not in the clear on disk | PASS | `TestStorageSealedAtRest`; token absent from the file |
| Secure migration of old plaintext credentials | PASS | `TestPlainStorageMigratedOnLoad`; sealed at load, value kept |
| Atomic writes | PASS | Existing `.part` + rename preserved |
| Log redaction | PASS with scope | `TestConsoleLogRedactsStoredSecrets`; stored values only |
| Default least privilege | PASS | No permission → no `fetch`, no `spawn`; existing tests, unchanged |
| No external programs without a grant | PASS | Manifest permission and `granted.json` both required |
| No local audio upload | PASS | `TestFetchCannotReadLocalFiles`; `*` still refuses `file:` |
| Update source and integrity | PASS | https + GitHub hosts, redirect check, immutable commit, asset digest when published, git-tree verification for source zipballs |
| Update failure rollback | PASS | Install's rename-out/in, prior install tests |
| Updater gated on a signed feed | PASS | `useUpdater` returns unless `mygo.Updater.Enabled()` |
| Plugin check timestamp honest | PASS | `PluginsChecked` written on completion, not before the request |
| Existing plugins and app behaviour | PASS | All pre-existing plugin and app tests pass unmodified |

macOS and Linux keep plain envelopes: the interface is there, a keychain is
not. DPAPI blobs do not roam to another machine or user, so a moved profile
means signing in again. Neither claim is dressed up as a PASS for a store those
systems do not have.

---

## 6. G5 — Performance diagnosis

Full measurements, the pprof reading and the rejected optimizations are in
[`PERFORMANCE_PROFILE.md`](PERFORMANCE_PROFILE.md). Instrumentation was added;
no product behaviour was changed, and no forced GC or smaller audio buffer was
used to improve a number.

| Item | Verdict | Evidence |
| --- | --- | --- |
| Cold and warm startup | PASS | 0.216 s cold, 0.305 s warm to a visible window |
| Go heap and private working set | PASS | transient startup peak, 8–13 MB heap in steady playback |
| Native UI resources | PASS for the sampled runs | 97–102 threads, 648–758 handles |
| Cover cache and lyric rendering | PASS | art tests; parse 99 µs, build 113 µs, line lookup 420 ns |
| Playback CPU | PASS | 5.45 s CPU over 90 s including startup; 0 underruns |
| UI frame budget, measured live | PASS | no frame over 8 ms after the first two |
| Goroutine leaks | PASS | 3 → 3 over six more songs; 8 → 6 over 90 s of playback |
| Long-play memory growth | PASS | no upward heap trend over 90 s, 3.99 M decoded frames |
| Default configuration and 300 files | PASS | real library, read only, isolated data directory |
| Synthetic large-library index | PASS | 10,000 tracks open in 34 ms; catalog build 29 ms |
| pprof bottleneck requiring a change | None found | time is in native message-loop and WASAPI calls, not Go code |
| GPU utilisation | NOT_TESTED | no GPU counter sampled; the frame log is the evidence |
| pprof, runtime metrics, Windows counters | PASS | `MUSME_PPROF`, `MM_METRICS`, `Get-Process` |

---

## 7. G6 — Lyric regression and UI refinement

The drawn lyric timeline and the new view details are in
[`PLAYBACK_VALIDATION.md`](PLAYBACK_VALIDATION.md) §8. The old entry points are
wrappers over the new ones, so a source that only knows `Build` or `FromSource`
gets the same lines as before.

| Item | Verdict | Evidence |
| --- | --- | --- |
| QRC, Folia, enhanced LRC, bracketed word timestamps | PASS | `TestEveryOldShapeStillReads`, four subtests |
| Explicit line-end timestamps | PASS | `TestEveryOldShapeStillReads/explicit_line_end` |
| TTML | PASS | `TestEveryOldShapeStillReads/TTML`; pre-existing TTML tests |
| Plain bilingual LRC | PASS | `TestPlainBilingualInfo`, `TestBuildPlainBilingualLRC` |
| 1.0.2 entry points unchanged | PASS | `TestInfoWrappersKeepTheOldLines` |
| Lyric source shown | PASS | `TestLyricsSourceAndFormat`; caption in the native UI frame |
| Lyric format shown | PASS | Meta carries QRC, TTML, Enhanced LRC, LRC with translation |
| Global time offset | PASS | `TestLyricOffsetShiftsWords`; Settings → Playback, kept across restarts |
| Match failure reason | PASS | `TestPlayerLyricsFailureReason`, `TestLyricReasonShown`; localized |
| Original/translation toggle | PASS | `TestLyricToggleSwitchesView`, clicked in a rendered pane |
| Parse exception log | PASS | `TestMalformedLyricsAreReported`; reason from the XML decoder |
| Native UI language kept | PASS | Caption and pill button use existing styles; no global redesign |
| Live lyric frame screenshot | PASS | `MM_FRAMES` → `lyrics-info.png`, inspected |

---

## 8. Release gates

| Gate | Verdict |
| --- | --- |
| Existing tests pass | PASS (G0, §1.3; final re-run §9.1) |
| New feature tests pass | PASS (§2–§7; final re-run §9.1) |
| 1.0.2 lyric regression passes | PASS (parser §1.4, UI §7, final re-run §9.1) |
| Windows build succeeds | PASS (final independent artifact §9.3) |
| Playback state machine and output chain verified | PASS (§2) |
| Audio device selection and anomaly recovery verified | PARTIAL — selection, persistence and fallback PASS; switching, hot-plug and default-change NOT_TESTED (§3) |
| Track ID migration and rollback verified | PASS (§4 — 300/300 on the real index, rollback tested) |
| Credential secure storage verified | PASS (§5 — DPAPI round trip, migration, redaction) |
| Zero unauthorized modification of music files | PASS (G0, §1.5 — 827 files unchanged; G1 ran read-only too) |
| Audible playback verified | **NOT_TESTED** (§2.1) |

The last gate is the one that blocks a stable release. It cannot be satisfied by
a state change alone; see §2.1 for what will count as evidence.

---

## 9. Final closeout (2026-11-26)

All work below was run against code commit `a87a538cc36298182323cadbdacb81a3946cdd3e`
(`a87a538`). The closeout documentation commit that follows is documentation-only
and does not change the binary.

### 9.1 Full test re-run

`APPDATA` and `LOCALAPPDATA` were redirected to
`.tmp/1.0.3-final-config/AppData/{Roaming,Local}` so no installed musme profile
was touched.

```text
go -C <repo> test ./internal/...
ok  musme/internal/app       53.373s
ok  musme/internal/i18n       0.386s
ok  musme/internal/local      4.625s
ok  musme/internal/lyrics     0.251s
ok  musme/internal/music      0.478s
ok  musme/internal/player    15.031s
ok  musme/internal/plugin     3.514s
ok  musme/internal/secret     0.214s
ok  musme/internal/speech     0.862s
```

**Verdict: PASS** — nine packages, no failures, no skips.

### 9.2 Cross-platform build

```text
GOOS=darwin  GOARCH=amd64 go -C <repo> build ./...
GOOS=linux   GOARCH=amd64 go -C <repo> build ./...
CROSS_OK
```

**Verdict: PASS** — the native source still compiles for both non-Windows
targets. Device selection correctly stays Windows-only.

### 9.3 Independent Windows test artifact

```text
go -C <repo> tool mygo build -skip-build-command -skip-installer
√ Compiled windows/amd64 4.9s
√ Built musme 1.0.3-dev in 7.9s
  build/windows-amd64/musme.exe  28.4 MB
```

Copied unchanged to:

```text
C:\Users\wuxi3\WorkBuddy AI\spaces\2026_11_25_14-29-56\artifacts\musme-1.0.3-dev-a87a538\
  musme.exe      29,752,320 bytes (28.37 MiB)
  icon.png          687,043 bytes
  .mygo-files            19 bytes
  SHA256SUMS
```

`musme.exe` SHA-256:

```text
3419243332991a55745d196e688900a19a48400c6ee65eb312c6d193f810cef8
```

The artifact was not installed. The installed 1.0.1 was not overwritten and no
music file was modified.

**Verdict: PASS** — a reproducible, independently stored `1.0.3-dev` Windows
test build exists for the final code commit.

### 9.4 Documentation closeout

The nine earlier R&D documents were updated (`ARCHITECTURE_AUDIT.md`,
`AUDIO_ENGINE_REPORT.md`, `CHANGELOG.md`, `ISSUES_REVIEW.md`,
`LIBRARY_AUDIT.md`, `PERFORMANCE_BASELINE.md`, `ROADMAP.md`,
`SECURITY_AUDIT.md`, `UPSTREAM_DIFF.md`). The six new reports named in the
brief are present: `PLAYBACK_VALIDATION.md`, `AUDIO_DEVICE_REPORT.md`,
`TRACK_ID_MIGRATION.md`, `SECRET_STORE_REPORT.md`, `PERFORMANCE_PROFILE.md`
and this file.

**Verdict: PASS** — every requested document exists and every uncertain result
keeps an explicit verdict instead of being rounded up.

### 9.5 Release decision

**Verdict: `1.0.3-dev`, not a stable release.** Audible playback is still
**NOT_TESTED** (§2.1); output switching and USB hot-plug are **NOT_TESTED**
(§3), GPU utilisation is **NOT_TESTED** (§6), and plugin publisher signatures
are **NOT_IMPLEMENTED**. Source-zipball integrity is now **PASS** by git-tree
verification (§5, `PLUGIN_SUPPLY_CHAIN_REPORT.md`). Those are honest open
gates, not hidden failures.
