# musme Design & Experience — Feature Matrix

**Status:** D0 capability inventory with D1–D3 implementation evidence. Design-iteration work is not marked complete until its code and runtime checks pass.

## 1. Reading the matrix

- **Must** means the Design & Experience acceptance depends on it.
- **Optional** means it may remain unavailable if the UI says so truthfully.
- **Skip consequence** states what is lost or what must be shown instead; it prevents a missing capability from being disguised as a completed one.

## 2. Playback and library

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| Real local playback | Yes | `RELEASE_ACCEPTANCE.md` §2: decoder/device/clock tests PASS; audible listening NOT_TESTED | Preserve the existing engine and shared player state | Cannot ship the player as audibly verified |
| Stable track ID | Yes | `RELEASE_ACCEPTANCE.md` §3: UUID migration, rename/move and favorites PASS | Use IDs for favorite, queue and history | Favorites/playlists can attach to the wrong file |
| Output device selection | Yes | `RELEASE_ACCEPTANCE.md` §4: enumeration, pinning and persistence PASS | D2 Signal opens Settings → Playback; real click-route test PASS | Users cannot choose a real endpoint |
| Hot-plug recovery | No | §4: NOT_TESTED, one render endpoint | Keep error/fallback truthful | Must remain NOT_TESTED; do not claim support |
| WASAPI exclusive / bit-perfect | No | §4: not attempted | Hide or mark unsupported | Never label shared mode as bit-perfect |
| Progress seek | Yes | §2: seek test PASS | Click/drag/keyboard with preview/commit separation | Core player interaction is incomplete |
| Queue and transport | Yes | Existing native player bar and tests | One shared model across bar/stage/drawers | UI can show contradictory playback state |
| Favorites and playlists | Yes | §3: stable ID behavior PASS; D2 recent-card actions PASS | Real actions on home, rows and stage | Home actions become decorative |
| Real cover artwork | Yes | Existing artwork cache and source data | Track/album art or original placeholder | Do not use concept-image covers |
| Audible listening | Yes for release | §2.1: NOT_TESTED | User listening check on an isolated build | Keep build `1.0.3-dev`; no audible PASS claim |

## 3. Signal / quality truthfulness

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| Source format | Yes | Existing local/source metadata | D2 uses decoded format or source-declared stream type; suffix is not quality evidence | Show Unknown; never infer lossless |
| Decoded PCM | Yes when known | Player metrics expose stream/device data | D2 shows real sample rate/channels/format only after local decoded frames exist | Show Unknown before decoding and for remote sources |
| DSP / resampling | Yes when known | DSP/PEQ not implemented; endpoint format is measured | D2 marks DSP/PEQ Not implemented and reports endpoint conversion, not app-side resampling | Mark not implemented/unknown |
| Output API / negotiated format | Yes | §4: WASAPI mix format measured | D2 shows actual API and negotiated format only after local decoding | Do not copy values from concept art |
| Device name | Yes | §4: real endpoint enumeration | D2 inspector plus Output Settings route to existing picker | Show Unknown until measured; never claim exclusive/bit-perfect |
| Quality detail surface | Yes | D2 native Signal popover; logic and visible-geometry tests PASS | Source-declared quality plus measured playback fields | No fake quality badge; native DPI/audible checks remain D5 |

## 4. Lyrics

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| QRC / Folia / enhanced LRC / TTML | Yes | `RELEASE_ACCEPTANCE.md` §1.4 and lyric tests | Reuse existing parsers | Do not build a second parser |
| Bilingual lyrics | Yes | Existing parser tests | Original/translation toggle | Mark unavailable if source lacks translation |
| Timed seek | Yes | Existing player clock and parser | Click valid timestamp, immediate relocation | Untimed text must not seek |
| Per-word timing | Optional | D3 parser support exists for supported sources | D3 uses only real word timestamps | Fall back to per-line; never synthesize timing |
| Offset | Yes | Existing lyric offset capability | D3 persists app-level offset and applies it to pane/stage lyric clocks | Do not modify music files without authorization |
| Sidecar/tag editing | Optional | No writer is implemented in this iteration | Remain unavailable; draft explicitly says memory only | Do not simulate a file write or modify real music files |
| Reading size / alignment | Yes | D3 persisted settings and rendered lyric geometry test | Small/Medium/Large and Automatic/Left/Center | Keep the previous readable default; do not claim the control works without rendered geometry |
| In-memory draft | Yes | D3 preview/apply/discard/undo/audition tests | Session-only edits keyed by source and stable track ID | Never write a sidecar or audio tag without separate authorization |
| Instrumental / missing distinction | Yes | Parser/model states need UI mapping | Separate empty and instrumental states | Do not show a generic error or fake lyrics |

## 5. Vault / audit

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| Read-only library audit | Yes | `LIBRARY_AUDIT.md` and local index; D2 home strip uses real scan/count state | D2 strip implemented; full Vault audit route remains D4 | Keep existing audit entry; no invented summary |
| Metric filtering | Yes | Existing audit UI | Metric opens matching filtered records | Metric must not be a dead button |
| Unknown vs zero | Yes | Data model distinction to verify | Explicit Unknown/未扫描 and 0 | Never render missing data as zero |
| Duplicate detection | Optional | Existing audit capabilities to verify | Read-only suspected-duplicate list | Never auto-merge |
| File availability / technical metadata | Yes when scanned | Existing index fields | Show scanned evidence and timestamp | Mark not scanned |
| Batch mutation / deletion | No | Out of scope for this UI iteration | Keep default read-only | No delete/move/re-encode/upload action |
| Report export | Optional | Existing export capability to verify | Export existing audit result | Mark unavailable rather than simulate progress |

## 6. Lens / command palette

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| Ctrl+K local palette | Yes | Not yet verified in source | App-scoped command with conflict check | Omit only with documented shortcut conflict |
| Song/album/artist/playlist search | Yes | Existing search UI/model | Reuse real search and stable IDs | Do not show unverified commands |
| Settings commands | Yes | Existing routes/settings | Open real pages/actions | No placeholder command rows |
| Keyboard navigation | Yes | MyGo native controls | Up/down/Enter/Escape, focus restore | Palette is not acceptable |
| Stale result cancellation | Yes | Search job behavior to verify | Reject obsolete results | Avoid stale/wrong track actions |
| LLM / network assistant | No | Not part of the product | None | Do not add a resident service |

## 7. Pulse / Flow / Lab

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| Hover/selection micro-interaction | Yes | MyGo animation API available | 120/160 ms, reduced-motion aware | Immediate state change is acceptable fallback |
| Drawer transition | Yes | Existing overlay/sidebar patterns | 220 ms, reversible, stop when settled | Direct display under reduced motion |
| Cover-to-stage | Yes | Existing playback stage | 320 ms reversible transition | No positional animation under reduced motion |
| Real audio-reactive visual | Optional | No safe UI sampling point confirmed | Only real PCM, bounded and off audio thread | Static progress plus “not implemented” |
| Smoke progress / smoke background | Optional | Existing three Lab toggles | Preserve persisted compatibility, default off | Do not silently remove user settings |
| Economy mode | Yes | D3 Energy Saver setting and reduced-motion frame test | Stop fog, smoke, sparks and cover morphs; playback/seeking continue | Reduced motion remains mandatory |
| Lab preview | Yes | D3 Demo preview, compact geometry test and screenshots | Synthetic content marked Demo; preview-first below 820 px | Do not send fake state to player |
| Restore defaults | Yes | D3 scoped-reset behavior test | Reset visual/lyric Lab settings only | Never reset volume, device, offset, security or source settings |
| Stable ID / secret / source verification toggles | No | Security mechanisms already implemented | Read-only status in relevant pages | Must not become disableable experiments |

## 8. Security and release constraints

| Capability | Must? | Current evidence | Design-iteration target | Skip consequence |
|---|---|---|---|---|
| Plugin source verification | Yes | `PLUGIN_SUPPLY_CHAIN_REPORT.md` | Keep enforced and auditable | No release with weakened verification |
| Secret encryption | Yes | `SECRET_STORE_REPORT.md` | Keep storage sealed | No plaintext credential migration regression |
| Real library read-only | Yes | `FILE_INTEGRITY_DIFF.md` | Before/after scan snapshot | Stop and investigate any modification |
| No cgo | Yes | Go module and build baseline | Preserve `CGO_ENABLED=0` builds | Do not introduce native dependencies |
| Existing release gates | Yes | `RELEASE_ACCEPTANCE.md` | Inherit, do not replace | Design acceptance cannot override release acceptance |
| Formal version bump / publish | No | Current `1.0.3-dev` | Keep Design & Experience dev label | No unauthorized release |
