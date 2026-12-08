# Real Library Audit — musme / MyGo Music Pro

**Library:** `C:/Users/wuxi3/Desktop/music`  
**Status:** **PASS** for read-only inventory and decode; **PARTIAL** for runtime UI association; **FAIL** for rename-stable IDs.  
**Redline:** no music file, cover, lyric or tag was changed by this round.

## 1. Re-scanned inventory

Evidence: `library.json`, `manifest.json`, `lyrics_status.json`, `cover_audit.json`, `quality_report.json`, `duplicates.json`, `pending_review.json` under `music/.workbuddy-ai`.

| Item | Count | Status |
|---|---:|---|
| Audio files | 300 | **PASS** |
| FLAC | 231 | **PASS** |
| MP3 | 50 | **PASS** |
| M4A | 19 | **PASS** |
| Sidecar JPG | 296 | **PASS** |
| Sidecar LRC | 209 | **PASS** |
| Embedded cover | 299 | **PASS** |
| Embedded == sidecar cover | 296 | **PASS** |
| Decode failures | 0 | **PASS** |
| fpcalc failures | 0 | **PASS** |
| Loudness failures | 0 | **PASS** |
| Suspected lossy FLAC | 6 | **PARTIAL** — spectrum only, not a verdict |
| Identical Chromaprint match | 1 pair | **PARTIAL** — retained, not deleted |
| Long compilations | 3 | **PARTIAL** — no fabricated CUE |
| Pending manual review items | 109 missing lyrics + 11 review + 1 cover + 6 lossy + 3 CUE + 1 filename | **PARTIAL** |

Lyrics status:

| Status | Count |
|---|---:|
| SYNCED | 185 |
| MISSING | 86 |
| REVIEW | 11 |
| PLAIN | 12 |
| INSTRUMENTAL | 6 |

## 2. Coverage matrix

| Requirement | Fixture / evidence | Status |
|---|---|---|
| FLAC | `2Cellos - Viva La Vida.flac`, `DOUDOU - 嗵嗵.flac` | **PASS** |
| MP3 | `AJR - Burn the House Down.mp3`, `Raney Shockne, Elizaveta, Nick Stoubis - Sera.mp3` | **PASS** |
| M4A | `Beyond - 海阔天空.m4a`, long compilations up to ~4.4 h | **PASS** |
| Chinese filenames | 193 files | **PASS** |
| Foreign filenames | 107 files | **PASS** |
| Multi-artist | 49 comma-named files; tag split intentionally excludes commas | **PARTIAL** |
| Live | `Beyond - 光辉岁月 (Live).flac`, `伍佰 & China Blue - 孤星泪 (Live).mp3` | **PASS** |
| Remix | `拾光里 - 一直下雨的星期天 (拾光里Remix).flac`, `Thimlife, Bibiane Z - Home (Blaze U Remix).flac` | **PASS** |
| Instrumental | `音诗小筑 - 新鸳鸯蝴蝶梦 古筝纯音乐.mp3`, `2Cellos - Viva La Vida.flac` with “纯音乐，无歌词” | **PASS** |
| Long compilations | 3 M4A files, 10,157 s and 15,887 s among them | **PASS** inventory, **NOT_TESTED** full playback |
| Sidecar LRC | `林俊杰 - 江南.lrc`, `李克勤 - 护花使者.lrc`, enhanced `DOUDOU - 嗵嗵.lrc` | **PASS** |
| Enhanced LRC | `DOUDOU - 嗵嗵.lrc` | **PASS** parser regression test |
| Embedded tags | Chinese and Latin tag fallback in `scan.go:399-489` | **PASS** |
| ReplayGain tags | `-8.60 dB` style tags parsed and applied | **PASS** |

`walk()` accepts `.mp3 .flac .ogg .wav .m4a .aac` (`local/scan.go:245-249`) and skips dotfiles/dotfolders (`scan.go:229-235`), so `.workbuddy-ai` is excluded from the player’s scan.

## 3. Runtime association evidence

An isolated runtime was launched with a redirected `%APPDATA%`; the installed musme data was not touched.

- `index.json` was built with **300** track entries.
- `covers/` cache was populated.
- The search UI found `Sera` with cover art, artist string `Raney Shockne, Elizaveta, Nick Stoubis` and album `Dragon Age: Inquisition - The Bard Songs`.
- Real-file decode test passed for MP3/FLAC/M4A (`AUDIO_ENGINE_REPORT.md`).

| Validation | Status |
|---|---|
| File import/index | **PASS** |
| Cover matching | **PASS** in practice (embedded covers resolve 299/300) |
| Sidecar cover filename matcher | **PARTIAL** — `cover|folder|front|album` names only (`scan.go:270-282`), library uses `Artist - Title.jpg` |
| Embedded tags | **PASS** |
| External LRC | **PASS** static path; rendering **PARTIAL** |
| Playback queue/favorites/session resume | **PARTIAL** static source; runtime **NOT_TESTED** |
| Audible playback | **NOT_TESTED** |
| Rename association integrity | **FAIL** — path-based IDs (`catalog.go:82-85,129`) |

## 4. Rename robustness finding

`local.makeID("track", path)` derives track identity from the absolute path. Likes, playlists, recent plays and session queue entries store these IDs. Renaming `任素汐 - 亲爱的你啊.flac` or moving a file creates a new ID and breaks those associations.

Proposed fix (not implemented in this round):

1. Derive a content/tag-stable ID: ISRC/MusicBrainz ID when present; otherwise a normalized `artist + title + album + duration` hash with a path fallback.
2. Store aliases from old path IDs to the new stable ID.
3. Bump `indexVersion` and migrate `library.json` / `session.json`.
4. Add a regression test that renames a file and asserts like/playlist/session survival.

## 5. Duplicate and quality handling

- `任素汐 (副本2) - 亲爱的你啊.flac` and `任素汐 - 亲爱的你啊.flac` share an exact Chromaprint fingerprint. Both remain on disk; no deletion.
- Six FLAC files are suspected lossy-to-lossless based on spectrum screening. They remain **suspected**, not confirmed.
- Three long compilations were silence-gap scanned but no CUE file was generated because track boundaries and names could not be verified.

## 6. Redline confirmation

| Redline | Status |
|---|---|
| No audio deletion | **PASS** |
| No re-encoding | **PASS** |
| No lossy→lossless conversion | **PASS** |
| No fabricated lyrics/covers/metadata | **PASS** |
| No unconfirmed duplicate deletion | **PASS** |
| Flat root structure preserved | **PASS** |
| No unauthorized upload | **PASS** |
| All runtime tests used redirected app data | **PASS** |

## 1.0.3 follow-up (2026-11-26)

The **FAIL** for rename-stable IDs above is now **PASS**: track IDs are random
and persistent, with a non-destructive migration of the real version 2 index
(300 of 300 tracks kept the IDs their likes and playlists named) and ghost
entries for files that are away. See `TRACK_ID_MIGRATION.md`.

The library itself was only read. The read-only scan at that point found the
same 300 audio files (50 mp3, 231 flac, 19 m4a) and 827 files unchanged in size
and modification time; no file was moved, renamed, re-encoded or re-tagged.
Every runtime test in G0–G6 used an isolated data directory. The 827 figure is
a historical recursive snapshot (810 root files plus 17 metadata files); the
current recursive count is 828. `FILE_INTEGRITY_DIFF.md` reconciles the counts
and lists the five lyrics sidecars added after the 20:08 manifest.
