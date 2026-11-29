# CINEMA_ARCHITECTURE — musme 2.0

**Code:** `internal/app/ui_nowplaying.go`, `ui_stage_styles.go`, `ui_cinema.go`, `backdrop.go`, `ui_gallery.go`, `internal/app/enrichment_media.go`.
**Status:** album and lyric playback stages are real; artist-photo rotation and explicit minimal mode are PARTIAL.

## 1. Current structure

```text
player bar cover
└─ nowPlayingLayer (morph, pull-down, Escape)
   ├─ backdrop      blurred cover + dominant colour + optional fog
   ├─ stage         lyrics / cover / retro styles
   ├─ panes         lyrics, queue, comments, episode
   └─ media         artist gallery images, cached from enrichment
```

The stage is one native layer over the shell, bound to the same `player.Player` clock as the bar and the queue. It never owns playback state.

## 2. Modes

| Mode | Status | What exists |
|---|---|---|
| Album | IMPLEMENTED | large cover, backdrop tint, transport, progress |
| Artist | PARTIAL | gallery images are fetched and cached; timed 12 s crossfade with pan/zoom is not wired |
| Lyrics | IMPLEMENTED | timed and word-timed lyrics, offset, reading size, alignment, translation |
| Minimal | PARTIAL | reduced visual options exist; no named Minimal mode that hides chrome and motion |
| Artist + Lyrics | NOT_IMPLEMENTED | no combined composition |

## 3. Motion and imagery rules

- Crossfade between photos, never a hard cut. Target 600–1000 ms, reduced motion cuts directly.
- A slow pan/zoom must preserve the subject; if the image has no stored focal point, use a centre crop and do not exaggerate the movement.
- The dominant colour is extracted from the current artwork (`dominantColor`). Lyric contrast is computed against the actual backdrop, not against a fixed dark overlay.
- Missing or unverified artist imagery falls back to the album cover. The app never generates a synthetic portrait of a real person.

## 4. Cancellation and correctness

The dangerous failure is an old track's image arriving after a fast skip.

- Media requests carry a generation and a track key; replies for another generation are dropped (`enrichment_media.go`).
- A request that is no longer current is cancelled where its context allows.
- The gallery is keyed by source and artist ID, so two artists with the same name cannot share images.
- A photo that fails to decode is skipped, not shown as a broken frame.

This needs a dedicated regression test: skip three times quickly and assert that only the current track's media is applied. It is listed as a gap until that test exists.

## 5. Planned modes

### Minimal

Hide transport chrome except a quiet progress line, keep the cover small or absent, stop fog and smoke, keep Space and Escape. It must be a display mode, not a new player.

### Screensaver

A separate window that shows the stage when the app is idle and unlocked. It must not keep the app awake, must stop requesting frames when hidden, and must release the audio device on close. Not implemented.

### Album Adaptive shell

The same dominant-colour pipeline can tint the shell's surface. This is a palette adaptation, not a new page. Not implemented; see `DESIGN_SYSTEM_V2.md`.

## 6. Evidence

| Item | State |
|---|---|
| Stage screenshots | earlier D3/D5 captures exist |
| Stage frame timing | earlier p95 1.1 ms on a 125% display, from `design-evidence/d5/` |
| Word timing | parser tests pass |
| Artist rotation | no 2.0 capture or test |
| Fast-skip cancellation | no dedicated test yet |
| Audible listening | not performed |

No performance claim in this document is new; the older measurement is cited, not repeated.

## 7. Build order

1. Extract a `StageMode` value (Album, Artist, Lyrics, Minimal) with one composition function.
2. Implement Artist rotation on the existing media cache and generation guard.
3. Add the fast-skip regression test.
4. Add Minimal as a display mode.
5. Only then consider Artist + Lyrics.
