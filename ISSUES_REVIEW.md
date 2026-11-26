# Issues and Fork Review — MyGo Music Pro

**Status:** **PASS** for review; **PARTIAL** for changes implemented (one lyric issue addressed, others documented).  
**Snapshot date:** 2026-11-25.

## 1. Upstream state

- Upstream `main`: `a717245`, latest tag `v0.1.26`.
- The three commits after `v0.1.25` are plugin-page work; none address the eight tracked issues.
- GitHub API check: **no open PRs** at snapshot time.
- Recently updated upstream issues include #183, #142, #158, #182, #181, #164, #173, #180, #179, #176.
- Recently created forks include `gssdromen/mygo-music`, `wt798118338/mygo-music`, `bdprk/mygo-music`, `yegetables/mygo-music`, `harmony-contrib/mygo-music`, `rboyy/mygo-music`, `Clover-Lover/mygo-music`, `JourunJ/mygo-music`, `HeavySnowJakarta/mygo-music`, `miantiao-me/MMMMM`.

## 2. Tracked issues

| Issue | Title / topic | Upstream state | Classification | Evidence in baseline | Action |
|---|---|---|---|---|---|
| #181 | Local lyric matching rules are ambiguous | open | **UNFIXED → fixed in musme 1.0.2** | `local.go:543-546` returned first `.lrc/.LRC`; `lyrics.go:32` regex did not match angle/QRC times; `lyrics.go:39-43` dropped text after the last timestamp | Adapted JourunJ patch + TTML + bilingual LRC fix |
| #177 | Audio output device selection | open | **UNFIXED** | No local device API; `player.go:110,711` uses system default | Design only, see `AUDIO_ENGINE_REPORT.md` |
| #176 | Crossfade | open | **UNFIXED** | `fader` is pause/seek only (`player.go:69,464,483,605`); `ended()` → `Next()` | Documented in roadmap |
| #159 | High CPU during playback | open | **TO-REPRODUCE** | Frame budgets exist (`app/perf_test.go:51-70`), idle fade termination `:88-110`, cover memory tests `artwork_test.go:40-72`; isolated idle CPU measured 0% | No code change; playback CPU **NOT_TESTED** |
| #168 | Opt-in cross-source timed lyrics | open | **UNFIXED / not applicable by default** | `player.go:760-775` asks only the current track’s source | Rejected for this round: network/privacy/scope |
| #165 | Floating desktop lyrics | open | **UNFIXED** | Only in-app views: `ui_nowplaying.go:616`, `ui_stage.go:96`, `ui_wall.go:168` | Roadmap only |
| #163 | Windows taskbar thumbnail controls | open | **UNFIXED** | Tray and media keys exist (`app/tray.go`, `player.go:111-162`); no thumbbar API | Roadmap only |
| #157 | Search inside a playlist | open | **UNFIXED** | Global search only (`ui_search.go:22,88,149`) | Roadmap only |

## 3. Issue #181 detail

Reporter text:

> “windows版本 即使有本地歌词，遇到双语歌词的时候，程序会直接跳过该歌词。同时软件无法正确识别逐字时间轴的 LRC文件的歌词，在软件中显示错误。带行结束时间的 LRC 格式只显示最后一行。”

JourunJ’s comment:

> “已经根据这个 Issue 实现了相关修复，并在 Windows 上完成了测试。修改分支： https://github.com/JourunJ/mygo-music/tree/main 主要解决了本地歌词匹配、带行结束时间的 LRC 解析，以及方括号逐字时间戳歌词的支持。”

### Fork evidence

Fork: `repos/JourunJ-mygo-music`, HEAD `3d9ae8b`, merge-base `298c88a` (`v0.1.25`).

Fork-only diff:

```text
README.md                     | 219 ++++--------------------------------------
internal/local/local.go       |  21 +++-
internal/lyrics/timed.go      | 210 +++++++++++++++++++++
internal/lyrics/timed_test.go | 110 +++++++++++++++++++++
4 files changed, 355 insertions(+), 205 deletions(-)
```

The useful parser code is `ParseTimed(text string) (*music.Lyrics, bool)` in `internal/lyrics/timed.go`, handling:

- QRC word offsets: `[24880,2040](24880,280,0)朝...`
- Enhanced LRC/Folia: `<00:24.880>朝...`
- Bracketed word timestamps and explicit line-end timestamps.
- Same-start-time translation preservation.

### Decision: **ADAPT**, not blind merge

Reasons:

1. Types match exactly (`music.Lyrics`, `LyricLine`, `LyricWord`).
2. The hunk is isolated; fallback preserves ordinary LRC behavior.
3. The fork patch does not cover plain bilingual LRC without end timestamps, which is part of the report.
4. Its `>=3` bracket-timestamp heuristic intentionally keeps two-timestamp rows line-timed; this is reasonable but documented.
5. Import paths had to change from `mygo-music/...` to `musme/...`.

### Implemented in musme 1.0.2

- Ported and adapted `timed.go` / `timed_test.go`.
- Added real-library enhanced-LRC fixture from `DOUDOU - 嗵嗵.lrc`.
- Added `ttml.go` / `ttml_test.go`.
- Added plain bilingual duplicate-timestamp merge in `lyrics.go`.
- Extended `local.Lyrics` sidecar search to `.qrc/.QRC/.ttml/.TTML`.

Validation:

```bash
go test ./internal/lyrics ./internal/local
go test ./internal/...
```

Both **PASS**. Focused output: `mygo-pro-lyric-tests.txt`.

## 4. Cross-source lyric fork note

Issue #168 links chinnsenn’s branch `feat/cross-source-lyrics`, claiming 536 tests, race checks and a macOS build. It sends only metadata and defaults off. It was **not** imported: it adds network catalogues, caching and settings beyond this round’s stability-first scope. It remains a roadmap item requiring security review.

## 5. Status summary

| Area | Status |
|---|---|
| Issue triage | **PASS** |
| Fork patch verification | **PASS** |
| #181 lyric fix | **PASS** |
| #177 / #176 / #168 / #165 / #163 / #157 code work at 1.0.2 | **NOT_TESTED / not implemented** |
| CPU issue #159 | **PARTIAL** (idle measured; playback not established) |

## 1.0.3 follow-up (2026-11-26)

- Issue #159, playback CPU: **PASS** for process CPU and **NOT_TESTED** for GPU. `PERFORMANCE_PROFILE.md` records 5.45 s CPU over 90 s of playback including startup, 0 underruns, and a pprof profile whose top is native message-loop/WASAPI calls, not Go code. No Go hotspot justified a change.
- The blank playing state behind a failed device, first found in this review, is fixed and covered by `PLAYBACK_VALIDATION.md`.
- Two new findings were recorded rather than guessed at: path-derived track IDs (`TRACK_ID_MIGRATION.md`) and plaintext plugin credentials (`SECRET_STORE_REPORT.md`). Both are fixed on this branch.
- Issue #177, output-device selection, is **PASS** for enumeration, explicit selection, persistence and stale-device fallback in 1.0.3-dev (`AUDIO_DEVICE_REPORT.md`). Playback-time switching, USB hot-plug and default-device changes still need a second endpoint and remain **NOT_TESTED**.
- The other upstream issues (#176, #168, #165, #163, #157) remain **NOT_TESTED / not implemented**; 1.0.3 did not touch them.
