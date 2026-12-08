# ARTIST_PORTRAIT_SOURCES

Date: 2026-12-05

Scope: artist portrait discovery, identity, rights, storage and measurement for musme 2.0

Tree: commit `1cd5d99` plus the uncommitted Cinema/Prism working files

Status: **PARTIAL** — sources, rights and pipeline assessed; library coverage not yet measured

This pass reads the tree, the provider terms and live public endpoints. No audio, file path, library inventory or listening history was uploaded. No authentication, quota or anti-bot control was bypassed. Every count below is a point-in-time probe from 2026-12-05, not a coverage rate. A software licence is not treated as permission to use a photograph.

## 1. What the tree does today

| Stage | Evidence | Behaviour | Consequence |
|---|---|---|---|
| Request identity | `internal/app/enrichment.go:669` | `ArtistID` comes from the first credited artist; `ArtistMBID` is never read from tags | A normal local file starts with no artist MBID |
| Identity gate | `internal/app/enrichment.go:695`, `internal/enrichment/store.go:83` | `ArtistMBID` is merged only from `StateStore.BoundIdentity` | The only write to that store is `ResolveReview(accept)` at `store.go:204` |
| Provider | `internal/enrichment/commons.go:42` | MusicBrainz artist → Wikidata QID → P18 → Commons `imageinfo`; three HTTP calls | Requires an MBID and a Wikidata item with P18 |
| Decision | `internal/enrichment/service.go:390` | Exact MBID match is `AutoApply`; it locks but does not bind identity | An accepted portrait does not help the next track by the same artist |
| Cache write | `internal/app/enrichment.go:953`, `internal/enrichment/gallery_import.go:22` | Only `AutoApply` answers reach the gallery; bytes are downloaded for SHA-256, 8 MB, 40 MP and dimension checks, then discarded | The gallery keeps metadata, not image bytes; one image per artist, because the provider returns one |
| Read | `internal/app/enrichment_media.go:80` | One cached answer per track; gallery is consulted after it | Same artist is looked up once per track, not once per artist |
| Rotation | `internal/app/ui_archive.go:87` | 12 s per photo, 800 ms crossfade, only when `len(portraits) > 1` | With one P18 image the rotation never runs |
| Display | `internal/app/artwork.go:72` | Images load through the in-memory art cache, 64 MB, re-fetched across sessions | Portraits are displayed from the network, not from a permanent local copy |
| Surface | `internal/app/ui_gallery.go:75` | Creator, licence, dimensions, added date, source link, favourite | Attribution is visible; the licence URL is not stored or shown |

The gallery is already capable of the depth this document asks for: it stores many image records per source/artist, orders favourites first, verifies bytes, dedupes by content hash and rotates them. The missing part is discovery, identity and selection — not storage. Because no image bytes are retained, the rights question is about display and metadata, not redistribution of files.

## 2. The funnel and where it breaks

| Gate | Required for | Current source | Failure mode |
|---|---|---|---|
| G1 local artist ID | Every provider | scan | Present for indexed tracks |
| G2 artist MBID | Commons, Wikidata | accepted review only | Most tracks never pass |
| G3 Wikidata QID | P18, P180 | MusicBrainz `wikidata` URL relation | Missing for many artists, especially non-Western |
| G4 image claim | P18 | Wikidata P18 | Missing for new, indie and regional artists |
| G5 complete credit | gallery write | Commons extmetadata `Artist` + `LicenseShortName` | A file without both is rejected whole |
| G6 accepted decision | gallery write | exact MBID match | Group/person or alias mismatch falls to review |

Adding a second image source does not move G2 or G3. The cheapest coverage win in this tree is resolving an artist MBID once per artist, not per track, and storing it against the local artist ID.

A second structural cost: `cacheKey` includes `TrackID` (`service.go:558`), so an artist-level entity is fetched once for every track. A ten-track album performs thirty Commons-family requests for one portrait. The gallery then dedupes the URL, but the network cost is already paid.

## 3. What counts as a portrait

- **Avatar** — a head-and-shoulders or upper-body image of the exact artist; the only kind the current surface uses.
- **Banner / stage** — a wide image of the same artist, suitable for Cinema backgrounds; needs a separate aspect filter.
- **Not a portrait** — album covers, logos, silhouettes, crowd shots, merchandise, AI-generated likenesses, images where the artist is not identifiable, or images depicting several people without a clear subject.
- **Exact identity** — the image must be tied to the artist's MBID/QID or an explicit structured-data statement. A name match is not identity.

`CINEMA_ARCHITECTURE.md` already forbids synthetic portraits of real people. This document keeps that rule: no generative fill, no face swap, no "similar-looking" substitute.

## 4. Source inventory

| Source | Lookup key | Access | Fields | Rights | Verdict |
|---|---|---|---|---|---|
| Wikidata P18 → Wikimedia Commons | MBID → QID | No key, 350 ms policy | URL, thumb, MIME, size, author, licence, source page | Free licences only; attribution required | **ADOPT (current)** |
| Commons `P180` depicts | QID | No key, same API | Same as above, many files | Free licences only; attribution required | **ADOPT next** |
| Commons category members | Category name | No key | Same, less precise | Free licences only | **FALLBACK** |
| MusicBrainz artist URL rel `image` | MBID | No key, 1.1 s policy | Target URL only | Target's own licence; often Commons | **FALLBACK** |
| Wikipedia pageimages | Title | No key | Lead image, usually P18 | Same as Commons | **DUPLICATE, skip** |
| fanart.tv | MBID | Project key, approval | thumb, background, banner, logo, copyright fields | Copyright retained by owners; site argues fair use, honours DMCA; no free licence | **REJECT for automatic gallery** |
| TheAudioDB | name or MBID | Free key `123`, 30 req/min | 10 image fields (thumb, wide thumb, 4 fanart, banner, logo, cutout, clearart) | No licence or terms statement found in its API documentation; images are fan-made | **REJECT by default; opt-in only** |
| Discogs | artist ID / release | OAuth or token, 60 req/min | Artist images, signed URLs | Restricted data; no commercial use; content older than 6 h must not be shown; no long cache | **REJECT for long-lived records** |
| Deezer | artist ID | App registration | `picture_xl` and smaller | Private non-commercial only; no local copies or independent database | **REJECT** |
| Last.fm | name or MBID | API key | Image sizes only | No creator or licence fields | **REJECT for attributed gallery** |
| Spotify | artist ID | Client credentials | Artist images | Requires a developer app; its terms were not assessed in this pass, so long-lived records are not assumed | **HOLD** |
| iTunes Search | term | No key, ~20 req/min | Artwork for media, not artists | Promotional use only, beside store badges | **REJECT** |
| QQ Music / NetEase / Baidu Baike | — | No public artist API | — | No documented right to reuse artist images; scraping is not permitted by their terms | **REJECT** |
| User-supplied file | — | Local picker | Full local control | User must confirm rights | **OPTIONAL, needs UI** |

Only the Commons family supports the combination this app needs: a stable record, explicit creator, explicit licence, a source page and an image that may be displayed indefinitely. The app does not keep image bytes, but it does keep metadata and re-fetches the picture, so a source that forbids display or long-lived metadata is still out.

## 5. Measured probes

| Probe | Endpoint | Result |
|---|---|---|
| Commons files depicting Taylor Swift (`Q26876`) | `list=search&srsearch=haswbstatement:P180=Q26876&srnamespace=6` | `totalhits: 2143` |
| Commons files depicting Eason Chan (`Q704041`) | same query with `Q704041` | `totalhits: 12` |
| MusicBrainz image relation, Cher (`bfcc6d75-a6a5-4bc6-8282-47aec8531818`) | `/ws/2/artist/...?inc=url-rels` | One `image` rel → `File:Cher_Empire_Cinema_Cropped.jpg`, among 62 URL rels |
| TheAudioDB, Coldplay (`cc197bad-dc9c-440d-a5b5-d52ba2e14234`) | `/api/v1/json/123/artist-mb.php` | All 10 image fields non-empty |
| Discogs API terms | developer docs | 60 req/min; content older than 6 h must not be shown; no cache beyond necessity |
| Deezer API terms | developer terms | Private non-commercial; no local copies; no independent database |
| fanart.tv terms | site terms | Copyright retained by owners; fair-use argument; DMCA process |
| iTunes Search API | Apple docs | About 20 calls/min; promotional artwork only |

The two Commons counts differ by two orders of magnitude. That is evidence about photo volume and structured-data adoption, not about P18 presence: P18 is usually one editor-curated lead image per Wikidata item, so it cannot express this depth at all. A library of Chinese-language artists is likely to look much more like the second row than the first.

## 6. Commons is the only source with depth

Three ways to get more than one image, in order of precision:

1. **P18** — one file, editor-curated, already implemented. Cheapest and safest, but depth is exactly one.
2. **P180 `depicts`** — a file states which entity it shows. Search with `haswbstatement:P180=<QID>`; precise, but depends on structured-data adoption. This is the main depth path.
3. **Category members** — `Category:<artist>`; broad, includes event photos and other people; only a fallback when P180 is empty.

Batch the metadata: `action=query&titles=File:A|File:B|...&prop=imageinfo&iiprop=url|size|extmetadata&iiurlwidth=1200` accepts up to 50 titles. `extmetadata` already exposes `Artist`, `Credit`, `LicenseShortName`, `LicenseUrl`, `DateTimeOriginal`, `ImageDescription` and `UsageTerms`; the current parser reads `Artist` and `LicenseShortName`, with `License` as a fallback (`commons.go:147`).

Hard filters before a file becomes a candidate:

- MIME `image/jpeg`, `image/png` or `image/webp`; reject SVG and GIF.
- Short side ≥ 800 for an avatar; reject anything under 500 px on the short side.
- Aspect ratio 0.6–1.1 for avatar, 1.4–2.2 for banner; do not write a cropped derivative, crop only at render time.
- `Artist` and `LicenseShortName` non-empty; reject `Fair use`, `All rights reserved`, and any licence not on the allowlist in Appendix B.
- Reject titles and descriptions containing `logo`, `signature`, `album cover`, `poster`, `tour dates`, or a different artist's name.
- Dedupe by SHA-256 first; a perceptual hash is optional later for crops of the same photo.

Rendering a circular avatar with a clip is presentation, not a derivative file. Do not write a cropped file; if a derivative is ever written, CC BY-SA would attach to it.

P180 is a structured claim, not a face match: it proves what an uploader said the file shows, not that the person is centred, alone or recognisable. That is why the hard filters above still matter, and why a small human sample belongs in acceptance.

## 7. Identity is the real bottleneck

The current chain is MBID → QID → P18. Two failures dominate:

- **No MBID.** Local tags are not read for `MUSICBRAINZ_ARTISTID`; `ArtistMBID` is only written when a MusicBrainz review is accepted. Every portrait provider is then skipped by `Requirement` (`identity.go:87`).
- **Per-track identity.** Binding is stored per `TrackID` (`store.go:204`), so a 12-track album can require 12 accepted reviews to unlock one artist's portrait.

Recommended identity model, in order:

1. **Artist-level store.** Key by `source + artistID`, not `TrackID`: `source:artistID → {ArtistMBID, QID, confidence, decidedAt}`. One decision covers the artist's whole catalogue.
2. **Read tags first.** If the file carries `MUSICBRAINZ_ARTISTID`, use it after validating the UUID. No network call.
3. **MusicBrainz artist search** for the rest: exact normalised name, artist type (Person/Group), country and disambiguation must agree; accept only one unambiguous result. Ambiguity goes to review, never to a name-only guess.
4. **QID via MusicBrainz `wikidata` relation**, as today; cache it with the artist identity.
5. **Group vs person.** A band's P18 is often a group photo; that is correct for a band and wrong for a member's solo page. Resolve the credit exactly as the library credits it.

For CJK artists the bottleneck is often step 3, not Commons: romanised names, aliases and Chinese characters produce several plausible MusicBrainz artists. A strict match with a review fallback is slower but keeps the "exact identity" rule intact.

## 8. Rights and attribution

| Class | Examples | Record and display? | Attribution | Verdict |
|---|---|---|---|---|
| Public domain | PD-old, CC0 | Yes | None required, still show source | Allowed |
| Free with attribution | CC BY 2.0/3.0/4.0 | Yes | Creator, licence name and licence link | Allowed |
| Free share-alike | CC BY-SA 2.0/4.0 | Yes, unmodified | Creator, licence and link; no derivative file | Allowed |
| Non-commercial / no-derivatives | CC BY-NC, CC BY-ND | No | — | Reject |
| Promotional / fair use | fanart.tv, TheAudioDB, iTunes | No | — | Reject |
| Platform-licensed | Deezer, Spotify, Chinese platforms | No | Per platform terms | Reject without agreement |

Three obligations the current UI only partly meets:

- **Licence link.** `galleryDetails` shows the licence name but not `LicenseUrl`. CC BY 4.0 asks for a link to the licence; add the field and render it.
- **Creator and changes.** `Credit` currently joins author, licence and provider (`enrichment_media.go:340`). Keep the author visible on the portrait itself, as the archive view already does.
- **Personality rights.** Commons files can carry `{{Personality rights}}`: the photographer's licence does not grant the subject's consent. Use is editorial (identifying the artist being played), no endorsement implication, no modification that changes meaning. Keep a takedown path that removes the gallery record and any local copy.

The app already refuses synthetic portraits. Keep that rule in every new provider: a generated likeness is not a portrait, even when it is labelled.

## 9. Storage and selection

Existing and sufficient: `GalleryImage` (`gallery.go:33`) has ID, source, artist ID, kind, URL, thumbnail, local path, creator, licence, source page, provider, SHA-256, dimensions, favourite, timestamps and provenance. `List` orders favourites first, then newest, then ID (`gallery.go:472`). The pool stores records only: `LocalPath` is reserved for a local import and no importer writes it today (`gallery.go:31`, `gallery_import.go:22`). The 2 GB cache holds provider answers; the 8 MB ceiling is a verification limit on a download, not a storage budget.

Proposed additions, all additive:

| Field | Why |
|---|---|
| `LicenseURL` | Required for a proper CC attribution link |
| `Credit` | The publisher's requested credit line, when different from the author |
| `CapturedAt` | Photo date; helps rank recent, recognisable images |
| `DepictsQID` | Proves which entity the file claims to show |
| `Confidence` | `exact` / `structured` / `reviewed`; lets the UI prefer strong matches |
| `PerceptualHash` | Optional; catches crops that SHA-256 misses |

Selection rules for a multi-image pool:

1. Hard filters from section 6, then dedupe.
2. Favourites first, as today.
3. Prefer portrait aspect and higher resolution; prefer `exact` over `structured`.
4. Prefer a licence with fewer obligations (CC BY over CC BY-SA) when quality is equal.
5. Cap at 8 images per artist, newest and highest ranked; older ones evict only after the cap is exceeded.
6. Delete a record and any `LocalPath` file it owns together, never one without the other.

The cap is about attention and network cost, not disk: eight records per artist are a few kilobytes, but every session may re-fetch the pictures it shows. A 1,000-artist library at 50% coverage is 4,000 records and, with a 12 s rotation, four times the requests of a single-image gallery. The cap keeps that bounded; the in-memory art cache still decides how many pictures stay decoded.

## 10. Provider architecture

`ArtistImageProvider` returns one `Answer[ArtistImage]` (`types.go:95`), and the service returns the first accepted answer. That shape cannot express "here are eight images from one source".

Two options:

- **Multiple registrations** (P18, P180, MB image) — no interface change, but the service stops at the first accepted answer, so later sources never run.
- **A set provider** — add an optional `ArtistImageSetProvider` returning `[]ArtistImage`, tried before the single-answer providers. Keep the existing interface for compatibility and tests.

Recommend the set provider. It keeps the provider contract honest: one source, one query, many images, each with its own credit. The service merges, dedupes by URL and hash, applies the cap, and stores the accepted records.

Also change the cache key for `ArtistImageKind` to the artist identity rather than the track: `artist_image\x00v2\x00<source>:<artistID>:<mbid>`. A track-level key is correct for lyrics and recordings, not for an artist-level entity. Keep the existing per-track cache readable during migration, or invalidate it with the version bump.

Policies: Commons 350 ms, MusicBrainz 1.1 s, Wikidata 350 ms, per-provider breaker and audit as today. A P180 search plus one 50-title `imageinfo` batch costs two requests per artist, against three per track today.

## 11. Roadmap

| Priority | Change | Files | Acceptance |
|---|---|---|---|
| P0 | Store and show `LicenseURL`, `Credit`, `CapturedAt` from Commons `extmetadata` | `enrichment/commons.go`, `types.go`, `gallery.go`, `ui_gallery.go` | Fixture with a CC BY file keeps the link; gallery detail shows it |
| P0 | Artist-scoped cache key for artist images | `enrichment/service.go` | Three tracks by one artist make one provider call |
| P0 | Portrait funnel counters and an audit harness | `app/enrichment.go`, new `cmd/portrait-audit` | CSV with gate-by-gate counts for a real library |
| P1 | `ArtistImageSetProvider`; Commons P180 + batched `imageinfo`; 8-image cap; filters | `enrichment/commons.go`, `service.go`, `types.go` | Fixture returns three files; one bad licence is dropped; cap respected |
| P1 | Artist-level identity store and strict MusicBrainz artist match | `enrichment/store.go`, `identity.go`, `app/enrichment.go` | One decision covers an album; ambiguous name goes to review |
| P2 | MusicBrainz `image` relation fallback; category fallback | `enrichment/musicbrainz.go`, `commons.go` | Falls back only when P18/P180 are empty |
| P2 | User-supplied photo with a rights confirmation | `ui_gallery.go`, `gallery_import.go` | Import, credit and delete round-trip |
| P2 | Optional opt-in sources, display only, no gallery record | settings, provider adapters | Disabled by default; explicit notice; no metadata retained |

Do not start with fanart.tv or TheAudioDB. Their images are the ones users most often ask for, and they are also the ones whose rights do not survive a long-lived gallery record.

## 12. Measurement

The current build has no portrait-specific counters, so no coverage claim can be made from it. Measure in this order:

1. **Funnel audit** — for every artist in the library: MBID known? QID resolved? P18 present? P180 count? accepted? cached? displayed? Record the first gate that fails.
2. **Depth** — images per covered artist, licence mix, average download size, aspect mix.
3. **Cost** — provider requests per artist, cache hit rate, failures by class, time to first portrait.
4. **Quality sample** — 50 random gallery images reviewed by eye for identity, framing and credit correctness. This is the only way to catch a wrong-person match that passed the metadata gates.

Suggested pass criteria for P1:

- No gallery record without creator, licence, licence URL and source page.
- Zero duplicate content hashes per artist; cap of 8 enforced.
- One provider call chain per artist per run, not per track.
- Every artist with MBID + QID + at least one P180 file gets at least one image.
- A wrong-person image rate of 0 in the 50-image sample; any failure becomes a fixture test.

Do not report a single "portrait coverage" percentage without the funnel behind it: 40% overall can mean 90% of identified artists and 10% of the library having identities.

## 13. Open questions

- Should the app read `MUSICBRAINZ_ARTISTID` from tags, or resolve every artist through search? Reading tags is free and exact, but many files lack them.
- Is an artist-level identity decision allowed to bind without a per-track review? It changes the review model, so it needs an explicit product decision.
- Do we accept CC BY-SA images, given the share-alike obligation only attaches to derivatives we do not write? The current answer is yes, unmodified display only.
- How long should a takedown keep the audit record after the gallery record and any local copy are deleted?
- Is a banner/stage kind worth the extra filters now, or only after avatars are covered?

## Appendix A — API recipes

Wikidata QID from a MusicBrainz artist:

```
GET https://musicbrainz.org/ws/2/artist/<mbid>?inc=url-rels&fmt=json
User-Agent: musme/<version> ( <project URL> )
```

P18 filename:

```
GET https://www.wikidata.org/w/api.php?action=wbgetentities&ids=<QID>&props=claims|labels&languages=en|zh&format=json
```

Files depicting the entity:

```
GET https://commons.wikimedia.org/w/api.php?action=query&list=search
    &srsearch=haswbstatement:P180=<QID>&srnamespace=6&srlimit=50&format=json
```

Metadata for up to 50 files:

```
GET https://commons.wikimedia.org/w/api.php?action=query
    &titles=File:A|File:B&prop=imageinfo
    &iiprop=url|size|extmetadata&iiurlwidth=1200&format=json
```

Category fallback:

```
GET https://commons.wikimedia.org/w/api.php?action=query
    &list=categorymembers&cmtitle=Category:<name>&cmtype=file&cmlimit=50&format=json
```

All Commons calls need a descriptive `User-Agent`, the 350 ms policy and `maxlag=5` on bulk work.

## Appendix B — licence allowlist

| Licence | Record | Link required | Notes |
|---|---|---|---|
| CC0 / Public domain | Yes | No, source still shown | Preferred |
| CC BY 2.0 / 3.0 / 4.0 | Yes | Yes | Creator + licence link |
| CC BY-SA 2.0 / 3.0 / 4.0 | Yes, unmodified | Yes | No derivative file |
| CC BY-NC* | No | — | Non-commercial conflicts with distribution |
| CC BY-ND* | No | — | No-derivatives blocks cropping |
| Fair use / promotional | No | — | Not a licence |
| All rights reserved | No | — | Reject |

\* Commons does not host these; the rows exist so a future provider cannot slip them in.

## Appendix C — probe log

| Time (UTC+8) | Request | Result |
|---|---|---|
| 2026-12-05 | Commons `P180=Q26876` | 2,143 files |
| 2026-12-05 | Commons `P180=Q704041` | 12 files |
| 2026-12-05 | MusicBrainz Cher `url-rels` | 62 URL rels, one `image` |
| 2026-12-05 | TheAudioDB Coldplay `artist-mb` | 10 image fields non-empty |
| 2026-12-05 | Discogs developer docs | 60 req/min, 6 h freshness, restricted images |
| 2026-12-05 | Deezer developer terms | private non-commercial, no local copies |
| 2026-12-05 | fanart.tv terms | copyright retained, fair use, DMCA |
| 2026-12-05 | Apple Search API docs | ~20 req/min, promotional artwork only |
| 2026-12-05 | Last.fm `artist.getInfo` docs | image sizes documented, no creator/licence |
