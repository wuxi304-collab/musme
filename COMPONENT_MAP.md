# musme Design & Experience — Component Map

**Status:** D0 audit and D1–D5 implementation/evidence recorded; unmeasured platform gates remain explicit in `DESIGN_ACCEPTANCE.md`.

## 1. Root and identity

| Component | Existing implementation | Reuse / stage work | Evidence |
|---|---|---|---|
| Root view / theme | `internal/app/ui_main.go:15` | Keep native view lifetime; D1 applies Copper/Graphite theme and responsive shell | Baseline empty home and Lab screenshots |
| App identity | `mygo.config.ts` | Keep `1.0.3-dev` and existing application icon | Baseline binary metadata |
| Navigation | `internal/app/ui_main.go:219`, `:253` | D1 compact sidebar, tooltips and palette-aware states | `design-evidence/baseline/home-empty-accessibility.txt` |
| Native icons | `internal/app/icons.go` | Reuse existing SVG set; add wave mark, not a second icon library | Source audit |
| Settings persistence | `internal/app/settings.go` | Preserve existing settings; D3 adds only documented experimental settings | Baseline Lab screenshot |

## 2. Foundation components

| Component | Existing implementation | Contract / planned change |
|---|---|---|
| Palette and theme | `internal/app/ui_kit.go:12–69`; `ui_main.go:16–21` | D1 maps complete theme fields, selection/focus/status colors; follows desktop text scale/high contrast |
| Icon button | `internal/app/ui_kit.go:72–77`, `:111–125` | Keep native button behavior; palette hover, 40 px minimum target |
| Play/pause | `internal/app/ui_kit.go:80–109` | Preserve real transport; MyGo `ReduceMotion` applies |
| Pill button | `internal/app/ui_kit.go:127–147` | Palette foreground/hover and pressed feedback |
| Artwork / cover | `internal/app/ui_kit.go:149–206`; `ui_pages.go:228–239` | Real source art; D1 original native placeholder; never concept artwork |
| Cover tile | `internal/app/ui_pages.go:187–226`; `ui_album.go:197–224` | Reuse native buttons and real play/open actions |
| Track row | `internal/app/ui_pages.go:471–538` | D1 52 px row/token pass; preserve queue, favorite, context menu and real playing state |
| Segmented control | `internal/app/ui_kit.go:280–326` | D1 palette and reduced-motion-aware native selection |
| Pagination status | `internal/app/ui_kit.go:328–356` | Preserve loading/error/retry semantics |
| Empty state | `internal/app/ui_pages.go:119–158` | Preserve local scanning/add-folder/sign-in/no-content branches; no invented metrics |
| Scroll edges | `internal/app/ui_main.go:328–383` | Keep native scroll edge behavior; D1 motion token |

## 3. Player and lyrics

| Component | Existing implementation | Contract / planned change |
|---|---|---|
| Scrubber | `internal/app/ui_player.go:31–130` | Keep drag preview separate from committed seek; preserve keyboard behavior |
| Player bar | `internal/app/ui_player.go:369` | D2 92 px shell and truthful Signal entry; shared `player.Player` state; Signal, volume and Home Signal are mutually exclusive |
| Volume and device | `internal/app/ui_player.go:180`; `ui_settings.go:459` | Volume remains independent; Signal's Output Settings action opens the existing real endpoint selector |
| Playback metrics | `internal/player/metrics.go:60–149`; `internal/app/ui_signal.go:38` | D2 source of Signal fields; missing values remain Unknown; remote playback does not claim local measurements |
| Spectrum | `internal/player/stream.go:660–803` | Reuse real 1024-point FFT; never synthesize activity |
| Now Playing | `internal/app/ui_nowplaying.go` | D3 preserves morph/throw/reduced-motion path and player clock; Energy Saver stops decorative work |
| Lyrics timeline | `internal/app/ui_nowplaying.go`; `ui_stage.go` | Reuse parsers and valid timestamp seek only; reading size/alignment and global offset affect both panes |
| Lyrics tools / draft | `internal/app/ui_lyrictools.go` | D3 session-only edit, undo, preview, audition, apply and discard; no file/tag writer |
| Lab preview | `internal/app/ui_lab.go`; `ui_settings.go` | D3 synthetic Demo preview, responsive preview-first layout below 820 px, scoped reset |
| Motion policy | `internal/app/ui_kit.go`; `MOTION_PROFILE.md` | OS Reduce Motion or Energy Saver stops fog, smoke, sparks and cover morphs |
| Queue drawer | `internal/app/ui_queue.go`; `internal/player/player.go` | D4 native modal, per-build queue snapshot, stable song focus, real jump/play-next/remove/move/clear actions, preserved Previous history, stable-ID deduplication and current-track protection |
| Quality badge | `internal/app/ui_nowplaying.go:547–553` | D2 removes extension-based lossless inference |

## 4. D4 product surfaces

| Surface | Source of truth | Stage |
|---|---|---|
| Listening Home | `internal/app/ui_pages.go:77`; `library.recent`, source `home`, current player queue | D2 implemented: real continue state, shortcuts, local index strip and horizontal shelves |
| Signal inspector | `internal/app/ui_signal.go`; `player.Metrics`, actual output enumeration | D2 implemented: known fields only, local/remote separation and real Settings route; redesigned as a grouped instrument readout (title/subtitle, status, two-column metrics, hairline sections, outline action) without a dead field area |
| Vault | `internal/local/vault.go`; immutable local catalog, live `os.Stat`, existing lyrics reader | D4 implemented: measured/unknown metrics, filters, evidence, progress/cancel/retry, read-only impact preview and JSON export |
| Lens | `internal/app/ui_lens.go`; active source Search, existing routes and player APIs | D4 implemented: app-scoped Ctrl/Cmd+K, debounced search, stale-result rejection, real commands and track context actions |
| Queue drawer | `internal/app/ui_queue.go`; `player.Player` queue/order/current state | D4 implemented: native modal, stable per-build keys and focus, real queue actions, current-row protection, Previous-history preservation and stable-ID deduplication |
| Context menus | `internal/app/ui_songmenu.go`, `ui_queue.go`, `ui_lens.go` | D4 reuses real play, queue and route actions; unavailable capabilities stay absent |
| Lab preview | Persisted experimental settings and actual visual components | D3 implemented: synthetic Demo state only; preview-first compact layout |
| Motion policy | `DESIGN_SYSTEM.md` §8 and native preferences | D3 implemented; documented in `MOTION_PROFILE.md`; D5 native 125% Stage p95 1.1 ms, GPU/audible/other DPI NOT_TESTED |

## 5. Screenshot mapping

| Screenshot | Native surface | Baseline interpretation |
|---|---|---|
| `design-evidence/baseline/home-empty.png` | Root shell + local empty home + player bar | Existing purple identity, 232 px sidebar, 84 px player |
| `design-evidence/baseline/home-empty-accessibility.txt` | Same surface | Native accessible labels/actions captured |
| `design-evidence/baseline/lab.png` | Separate settings window | Existing three persisted experiment toggles |
| Kit `references/*.png` | Supplied visual references | Reference only; not runtime evidence or asset source |
| `design-evidence/d2/d2-home-{light,dark,narrow}.png` | Listening Home in headless MyGo Tester | D2 1440×900 light/dark and 900×700 narrow; generated test data, not native DPI evidence |
| `design-evidence/d2/d2-signal-{light,dark,narrow}.png` | Signal popover in headless MyGo Tester | D2 known/unknown fields and compact scroll layout; native runtime acceptance remains D5 |
| `design-evidence/d3/d3-{lyrics,stage}-{light,dark,narrow}.png` | Real lyrics pane and stage in headless MyGo Tester | D3 reading controls, tools entry and real timed lyrics; 1180×780 and 900×700 logical px |
| `design-evidence/d3/d3-lab-{light,dark}.png` | Lab at 1000×800 logical px | D3 Demo preview and persisted visual controls |
| `design-evidence/d3/d3-lab-narrow-{light,dark}.png` | Lab at 640×800 logical px | D3 preview and reset remain in the first screen; controls continue below |
| `design-evidence/d3/d3-lyric-draft.png` | Session-only draft dialog | D3 difference preview and explicit in-memory apply/discard actions |
| `design-evidence/d4/d4-vault-{light,dark,narrow-light,narrow-dark}.png` | Vault metrics, filters, track list and evidence | D4 1440×900 and 760×800 logical px; deterministic indexed fixture |
| `design-evidence/d4/d4-lens-{light,dark,narrow-light,narrow-dark}.png` | Lens command panel | D4 real command model filtered by Queue; no synthetic source result |
| `design-evidence/d4/d4-queue-{light,dark,narrow-light,narrow-dark}.png` | Native queue drawer | D4 shared player queue with generated covers; current/future rows remain distinct |
| `design-evidence/d5/d5-{surface}-{light,dark}-{1280x800,1440x900,1920x1080}.png` | Home, song list, Stage, Signal, Vault, Lens and Lab | D5 deterministic logical-size matrix; Stage is fixed dark, so light/dark files are intentionally identical |
| `design-evidence/d5/d5-home-empty-{light,dark}-{1280x800,1440x900,1920x1080}.png` | Empty Home | D5 real empty-library state and one add-folder action; six additional captures |
| `design-evidence/d5/performance-*`, `stage-*-summary.json`, `library-*.json` | Runtime and integrity evidence | D5 same-machine comparison, controlled native Stage and read-only real-library manifests |

## 6. Implementation boundaries

D1–D5 modify existing files first. No Electron/WebView runtime, replacement playback engine, second lyrics parser, resident LLM, new font dependency or replacement app icon is introduced. Security and consistency mechanisms remain enforced and read-only in product surfaces.

## 7. D5 validation harness

| Evidence | Implementation |
|---|---|
| Progress click, keyboard bounds, lyric timestamp seek and settings round-trip | `internal/app/design_d5_interaction_test.go` |
| Required surface/size/theme frames and geometry | `internal/app/design_d5_test.go`; `design-evidence/d5/` |
| Same-machine cold/warm/idle/playback comparison | `scripts/design-d5-performance.py` |
| Active Stage frame timing with real decoded audio and a temporary timed sidecar | `scripts/design-d5-stage-performance.py` |
| Real-library SHA/size/mtime integrity | `scripts/design-d5-library-manifest.py` |
