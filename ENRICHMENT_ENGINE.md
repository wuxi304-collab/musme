# ENRICHMENT_ENGINE — musme 2.0

**Code:** `internal/enrichment` (7,266 lines incl. tests), orchestration in `internal/app/enrichment.go`, UI in `ui_vault.go` and `ui_gallery.go`.
**Status:** core engine IMPLEMENTED; advanced selection and scheduling PARTIAL. No music file is written.

## 1. What the engine does

It fills missing music information from public sources while keeping the library read-only:

1. A local scan finishes and reports newly indexed track IDs.
2. The Vault snapshot supplies availability, lyric state, cover state and stable identities (`TrackID`, `UUID`, `FileID`, `RecordingID`).
3. A `Request` is built from title, artists, album and duration. File paths and audio never leave the device.
4. A provider is asked under its own rate limit. The answer carries provenance, a confidence decision and cache metadata.
5. `AutoApply` results may be adopted; `Review` results wait for a person; `Reject` is discarded.
6. Accepted values are stored in the app cache and the state store, not in the audio file.
7. The audit log records provider, query, decision and result class in the app data directory.

## 2. Providers

| Provider | Role | Status |
|---|---|---|
| LRCLIB | synced and plain lyrics | IMPLEMENTED, 1.1 s minimum interval |
| MusicBrainz | recording identity and album metadata | IMPLEMENTED, 1.1 s minimum interval |
| Cover Art Archive | release artwork | IMPLEMENTED, 500 ms interval |
| Wikimedia Commons | artist images with attribution | IMPLEMENTED, 350 ms interval |
| Wikidata | artist profile facts | IMPLEMENTED, 350 ms interval |

Each provider implements a typed interface behind the service, so a new source is a registration, not a change to the task loop.

## 3. Scheduling and safety

| Rule | Implementation |
|---|---|
| Explicit network enablement | `settings.EnrichmentEnabled`, default on for new tracks; offline-only mode available |
| No paid API | no key or paid endpoint is configured |
| No audio upload | `Request` has no audio or path field |
| No file write | no tag, cue or sidecar writer exists |
| Metered network | automatic work pauses, cached results stay usable |
| Battery / low power | automatic and idle work pauses |
| Playback | enrichment yields to playing or loading audio |
| Idle work | five minutes of no input, then small batches every thirty minutes |
| Cache bound | 2 GB disk budget, measured and displayed |
| Offline | cached answers remain; status says offline |
| Review | accepted matches are stored; rejected matches are not re-proposed silently |
| User lock | bound identity and accepted decisions are kept in `StateStore` |
| Audit | JSONL with rotation at 8 MB |

## 4. Gaps

| Gap | Consequence | Next step |
|---|---|---|
| No next-track prefetch | opening a new song may wait for its media | prefetch lyrics and artist images for the queue's next track, cancelled on change |
| No per-track retry backoff | a failing provider can be retried on the next run without memory | store attempt time and failure class |
| Review shows at most eight items | large libraries hide candidates | paged review list with multi-candidate view |
| No lyric quality ladder | a line-synced result may win over a word-synced one depending on provider order | score word timing above line timing |
| No artwork candidate picker | the first accepted match cannot be compared visually | add a candidate grid to ArtworkPicker |
| Artist profile is thin | Wikidata facts are not composed into a readable biography | add a profile model with source links and licence |
| No per-field lock UI | only the whole decision can be accepted or ignored | add field-level lock in the review surface |

## 5. Repository review

The brief asked for a source, licence and Windows-compatibility check of six projects. This pass confirms licences where the repository states them. **No code from these projects is copied or linked**, so no copyleft obligation is introduced. They are studied for protocol and data-source behaviour only.

| Project | Licence (confirmed) | Platform | Use in musme |
|---|---|---|---|
| `chenmozhijin/LDDC` | GPL-3.0 | Python/Qt desktop, Windows builds | Not a dependency. Confirms which lyric services offer word timing and the format shapes. GPL linking would conflict with the app's distribution; avoided. |
| `pkscout/script.artistslideshow` | GPL-2.0 | Kodi addon (Python) | Not a dependency. Confirms fanart.tv / TheAudioDB slideshow patterns and fallback behaviour. |
| `famesjranko/musicmeta` | Apache-2.0 | Kotlin/JVM | Not a dependency. Its provider set independently matches the one implemented here (MusicBrainz, CAA, Wikidata, LRCLIB, Fanart.tv). |
| `beetbox/beets` | not re-verified in this pass | Python | Not a dependency. Reference for library organisation and match review only. |
| `tranxuanthang/lrclib` | MIT (server code) | Rust/SQLite | The public API is used; the server is not. Lyric text rights remain with their owners; the app caches rather than republishes. |
| `amll-dev/applemusic-like-lyrics` | not re-verified in this pass | Web components (React/Vue) | Cannot run in MyGo; used only as a visual reference for word-level lyric motion. |

### Data-source conditions

- **LRCLIB**: free API, no key. The service asks for fair use; the app sets a user agent and a 1.1 s interval and caches results.
- **MusicBrainz**: requires a descriptive user agent and about one request per second. Both are implemented.
- **Cover Art Archive**: follows MusicBrainz rate expectations; artwork belongs to its rights holders and is cached locally for display.
- **Wikimedia Commons**: images carry their own licences and attribution; the gallery stores a credit line and source URL.
- **Wikidata**: CC0 facts; the app stores a source link.

No access restriction is bypassed, and no scraping of a service that forbids it is implemented.

## 6. P0 addition: cover diagnosis

The scan now records why artwork is present or absent:

| Value | Meaning |
|---|---|
| `embedded` | decoded from the file's own picture block and kept in the app cache |
| `sidecar` | matched a valid image beside the file |
| `none` | the file and its folder had no artwork |
| `unreadable` | a picture or tag was present but could not be read |
| empty | an older index; the next scan re-reads the file once |

The Vault shows the breakdown in the Covers metric and the reason in the song inspector. **Find Missing Covers** runs the artwork provider only for tracks with no cover. This is the analysis that must precede any bulk download.

## 7. Verification

- `go test ./internal/enrichment` — PASS in this tree.
- `go test ./internal/local` — PASS, including `TestCoverProvenance`.
- Provider responses are covered by fixture tests in `internal/enrichment/*_test.go`.
- No live network call is made by the test suite.
