# RELEASE_ACCEPTANCE — musme 2.0, phase 1

**Date:** 2026-11-29
**Branch:** `musme/2.0` (cut from `musme/fidelity-audio-r0-r1-r3`, HEAD `b295dba`)
**Build:** `build/musme-2.0-dev/windows-amd64/musme.exe`
**Version string:** `1.0.3-dev` — deliberately a development build, not a stable release.

## 1. Gates

| Gate | Result | Evidence |
|---|---|---|
| Source audit exists | PASS | `PRODUCT_AUDIT.md` |
| Feature status uses the required vocabulary | PASS | `FEATURE_MATRIX.md` |
| Design system documented with implemented tokens | PASS | `DESIGN_SYSTEM_V2.md`, `internal/app/tokens.go` |
| Component inventory names real code | PASS | `COMPONENT_LIBRARY.md` |
| Enrichment engine documented and licence-checked | PASS | `ENRICHMENT_ENGINE.md` |
| Cinema architecture documented | PASS | `CINEMA_ARCHITECTURE.md` |
| Audio status documented without false claims | PASS | `AUDIO_ENGINE_STATUS.md` |
| Visual evidence recorded, including gaps | PASS | `VISUAL_REGRESSION.md` |
| Performance claims backed by measurement or absent | PASS | `PERFORMANCE_COMPARISON.md` |
| `go test ./internal/...` | **PASS** | all 11 packages, exit 0, 2026-11-29 |
| Windows build | **PASS** | MyGo v0.9.0, windows/amd64, 29.7 MB |
| SHA-256 manifest | PASS | `build/musme-2.0-dev/SHA256SUMS` |
| Music files untouched | PASS by design | no writer path; tests use temp directories |
| Chinese catalog complete | PASS | `internal/i18n` test |
| New behaviour tested | PASS | `TestCoverProvenance`; existing enrichment/UI tests restored |
| No Electron/WebView/cgo introduced | PASS | Go + MyGo only |
| No stable release published | PASS | no installer, no upload, no version bump |
| Audible playback | NOT PERFORMED | no listening session in this environment |
| 2.0 screenshot matrix | NOT PERFORMED | see `VISUAL_REGRESSION.md` |
| DPI 100/125/150/200% for 2.0 | NOT PERFORMED | earlier 125% stage evidence only |
| Performance comparison for 2.0 | NOT PERFORMED | see `PERFORMANCE_COMPARISON.md` |

## 2. Build receipt

```text
MyGo!!!!! v0.9.0  build
○ Compiling windows/amd64
✓ Compiled windows/amd64  3.1s
• Copied 1 resources next to the executable
✓ Built musme 1.0.3-dev in 3.8s
  build/musme-2.0-dev/windows-amd64/
    musme.exe    29.7 MB
```

SHA-256 of `musme.exe`:

```text
e196eee8d228f8c09191504fff665d205c3b9ecd9564f1492f2016a813396325
```

The other files and hashes are in `build/musme-2.0-dev/SHA256SUMS`.

## 3. What changed in this phase

**Fixed baseline defects**

- 115 missing Simplified Chinese strings; catalog gate now passes.
- App package did not compile: Collapsible callback, two unused imports, stale `Rect.Bounds` test.
- Enrichment was enabled by default despite the requirement for explicit authorization; now off by default.
- Lab no longer exposed read-only security status; restored three status rows.
- Stale test labels for archive loading and Vault tasks corrected.

**New capability**

- Cover provenance recorded at scan time (`embedded`, `sidecar`, `none`, `unreadable`).
- Vault Covers metric reports the breakdown; the song inspector explains a missing cover.
- **Find Missing Covers** runs the existing artwork provider only for coverless tracks.
- One-time re-read of old index entries to backfill provenance without losing stable IDs.

**Design system foundation**

- `internal/app/tokens.go` with spacing, radii, type, motion, layout and content-width tokens.
- Page headings and section titles consume the tokens.

## 4. Not accepted

This build does **not** satisfy the full 2.0 release gate. Not implemented or not verified:

- the music-first Home restructure (Daily Mix, Spotlight, Hi-Fi, Rediscover, Journal);
- the PlayerDock cleanup and the removal of the Home audit cards;
- the Cinema artist rotation and Minimal mode;
- Album Adaptive theme;
- professional audio (exclusive mode, gapless, PEQ, CUE);
- discovery rules and the listening journal;
- the 2.0 visual matrix and performance comparison.

It is a phase-1 development build for review, not a stable release.

## 5. Rollback

`git checkout b295dba` returns to the audited starting tree (with the pre-existing uncommitted changes preserved separately). Each phase commit can be reverted independently. No release artifact was installed over an existing version.
