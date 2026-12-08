# File Integrity Diff — Real Music Library

**Status: PASS** for the claim that R0 did not modify the library. Historical
changes before R0 are documented here rather than folded into a single
"unchanged" number.

## 1. Scope and clocks

| Item | Value |
| --- | --- |
| Library root | `C:\Users\wuxi3\Desktop\music` |
| Historical manifest | `.workbuddy-ai/manifest.json` |
| Manifest generated | `2026-11-25T20:08:10+0800` |
| Manifest file count | 805 |
| Current root file count | 810 |
| Current `.workbuddy-ai` file count | 18 |
| Current recursive snapshot count | 828 |
| R0 evidence | `r0-validation/file_integrity_diff.json` |
| Decode evidence | `r0-validation/audio_decode_all.json` |

All R0 scans and decode runs opened the library read-only. No file under
`C:\Users\wuxi3\Desktop\music` was moved, renamed, re-encoded, re-tagged or
deleted by R0.

## 2. Reconciling 805, 810, 827 and 828

These numbers do not describe the same scope:

| Count | Scope | Explanation |
| --- | --- | --- |
| 805 | Historical `manifest.json` | Library root at `2026-11-25T20:08`. |
| 810 | Current library root | 231 `.flac`, 50 `.mp3`, 19 `.m4a`, 296 `.jpg`, 214 `.lrc`. |
| 827 | Earlier recursive snapshot | Same 810 root files plus 17 files under `.workbuddy-ai`. |
| 828 | Current recursive snapshot | Same 810 root files plus 18 files under `.workbuddy-ai`. |

`TestRealLibraryScan` uses `filepath.WalkDir` over the whole root, including
`.workbuddy-ai`; its "files unchanged" figure is therefore a recursive file
count, not a music-file count. The extra file between the 827 and 828 runs is a
workspace-memory file written during the project session. The media and sidecar
count in the root stayed at 810. This report does not treat 827 and 828 as one
baseline.

## 3. Added, deleted and renamed files

Against the 20:08 manifest:

| Change | Count |
| --- | --- |
| Added | 5 |
| Deleted | 0 |
| Renamed | 0 |

The five additions are lyrics sidecars fetched from LRCLIB after the manifest
was written:

| File | Bytes | SHA-256 (first 16) |
| --- | ---: | --- |
| `李克勤 - 护花使者.lrc` | 1489 | `f3e8c94b4bd80e0c` |
| `林志炫 - 凤凰花开的路口.lrc` | 1349 | `c21eb495881ca0b6` |
| `江美琪 - 那年的情书.lrc` | 1492 | `23f80001fb933905` |
| `王若琳 - 亲密爱人.lrc` | 1196 | `4faf550b138a4d48` |
| `黄安 - 新鸳鸯蝴蝶梦.lrc` | 1433 | `cf55a157541a84d7` |

Their full SHA-256 values are in `file_integrity_diff.json` under `added`.

## 4. Modified audio files

The manifest predates the ReplayGain tagging pass at `2026-11-25T20:25:51`.
Consequently all 300 current audio files have a SHA-256 different from the
20:08 manifest. It would be wrong to call them byte-for-byte unchanged against
that old snapshot.

| Measure | Count |
| --- | ---: |
| Audio files in manifest | 300 |
| Audio files now | 300 |
| Same size as manifest | 286 |
| Larger than manifest | 14 |
| Different SHA-256 from manifest | 300 |

The 14 files whose size grew are:

| File | Old bytes | New bytes | Delta |
| --- | ---: | ---: | ---: |
| `中华淮剧 - 【中华淮剧】春日宴.mp3` | 10375165 | 10386705 | +11540 |
| `刘德华经典.m4a` | 164274999 | 164438729 | +163730 |
| `吕思清 - 渔舟唱晚.mp3` | 15298048 | 15314519 | +16471 |
| `安子与九妹乐队 - 布谷鸟.mp3` | 8638190 | 8648005 | +9815 |
| `无损音乐_曾引领流行乐坛的世纪金曲_粤语歌时代的经典精选.m4a` | 22220868 | 22244058 | +23190 |
| `民乐 - 金蛇狂舞.mp3` | 12238466 | 12251878 | +13412 |
| `狼戈 - 苹果香－狼戈.mp3` | 10769739 | 10781685 | +11946 |
| `王若琳 - 亲密爱人.mp3` | 11286614 | 11300195 | +13581 |
| `田馥甄无损专辑.m4a` | 256953821 | 257209237 | +255416 |
| `群星 - 莫扎特：土耳其进行曲.mp3` | 8473438 | 8483083 | +9645 |
| `萨顶顶 - 万物生(国).mp3` | 11051472 | 11063701 | +12229 |
| `阿亚, 花间 - 纸月亮 带人声.mp3` | 10222786 | 10234186 | +11400 |
| `陈其钢 - 秦淮景(艺伎齐唱).mp3` | 4663898 | 4669732 | +5834 |
| `音诗小筑 - 新鸳鸯蝴蝶梦 古筝纯音乐.mp3` | 10623173 | 10634966 | +11793 |

The complete per-file old/new SHA-256 list for all 300 audio files is in
`file_integrity_diff.json` under `modified`.

## 5. Decode verification of the current bytes

### 5.1 ffmpeg

Command: `ffmpeg -v error -i FILE -map 0:a:0 -vn -sn -dn -f null -`

Result: **300 files, 0 decode failures**. Twenty FLAC files produced a warning
at the end of the stream (`invalid sync code` / `invalid frame header`). The
warning appears after the number of samples declared by `STREAMINFO`; it is a
trailing-byte condition, not a failure to decode the song. The full list is in
`audio_decode_all.json` under `decode_warnings`.

### 5.2 musme's own decoder chain

The first full pass through musme's decoders exposed two real defects, both now
fixed in the vendored MyGo code:

1. **ID3 syncsafe size precedence.** `10 + b6<<21 | b7<<14 | b8<<7 | b9`
   ORed the 10 into only the first term. `Alan Walker - Faded.flac` has a
   tag whose correct start is byte 210774; the decoder computed 210766 and
   reported `flac: not a FLAC file`. The same expression existed in the
   vendored AAC decoder. Both now parenthesize the syncsafe word before
   adding the 10-byte header.
2. **Trailing bytes after the last sample.** `CHROMANCE - Wrap Me In Plastic.flac`
   decoded all 8,540,979 declared frames (193.67 s) and then tried to parse
   trailing bytes as another frame, returning `invalid sync-code` instead of
   `io.EOF`. The vendored FLAC decoder now stops at `STREAMINFO` sample count
   and reports EOF.

Regression tests were added for both cases:
`TestFLACID3TagSize`, `TestADTSID3TagSize`, `TestFLACTrailingBytes`.

Final gated run:

```text
MUSME_REAL_LIBRARY="C:/Users/wuxi3/Desktop/music" \
  go test ./internal/player -run TestRealLibraryAllTracksDecode -count=1 -v

decoded 300/300 files
decoded 300 files, 8892036862 samples, through musme's decoders
--- PASS: TestRealLibraryAllTracksDecode (454.09s)
```

This is decoder-level verification, not an audible listening test.

## 6. Verdict

| Gate | Verdict |
| --- | --- |
| R0 did not modify the real library | **PASS** — recursive snapshot unchanged |
| Historical manifest diff | Documented: +5 LRC, 0 deleted, 0 renamed, 300 audio retagged after manifest |
| Current audio files decodable by ffmpeg | **PASS** — 300/300, 0 failures, 20 trailing-byte warnings |
| Current audio files decodable by musme | **PASS** — 300/300 after vendored decoder fixes |
| Byte-identical to the 20:08 manifest | **Not claimed** — ReplayGain pass happened later |
| Audible playback | **NOT_TESTED** |

## 7. Reproduction

```bash
# Recursive, read-only snapshot of the library
MUSME_REAL_LIBRARY="C:/Users/wuxi3/Desktop/music" \
  go test ./internal/local -run TestRealLibraryScan -count=1 -v

# Full decode through musme's own decoders
MUSME_REAL_LIBRARY="C:/Users/wuxi3/Desktop/music" \
  go test ./internal/player -run TestRealLibraryAllTracksDecode -count=1 -v

# Unit regressions for the two decoder defects
go test ./internal/player -run 'Test(FLACID3TagSize|ADTSID3TagSize|FLACTrailingBytes)$' -count=1 -v
```
