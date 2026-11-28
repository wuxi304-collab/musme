# Master Recording Version Specification

**Phase R8 — specification only; NOT_IMPLEMENTED and NOT_TESTED.** No master-version database, automatic merge, deletion, or preferred-version selection was added in R0–R3.

## Entity model

Keep four concepts separate:

1. **Work** — the composition or musical work.
2. **Recording** — a particular recorded performance.
3. **Release version** — a published manifestation such as Original, Remaster, Live, Remix, Deluxe, or a specific release date.
4. **Local file** — the actual encoded asset on disk, with its own hash, format, duration, and measurements.

A work can contain multiple recordings. A recording can contain multiple release versions. A release version can have multiple local files. None of these identities may be inferred from filename alone.

## Required behavior

- Store associations explicitly and preserve user corrections.
- Display source encoding, sample rate, nominal/effective bit depth, loudness, dynamic range, spectrum, and integrity for each local file.
- Let the user select a preferred local file or release version.
- Never delete, move, overwrite, or automatically merge different recordings.
- Never label a file “fake,” “better,” or “worse” solely from bit depth, cutoff, or loudness.
- Keep provenance certainty separate from measured audio characteristics.

## Comparison rules

| Comparison | Rule | Status |
|---|---|---|
| Same work, different recordings | Show as distinct recordings; do not rank as interchangeable masters | SPECIFIED |
| Same recording, different release versions | Allow side-by-side measured differences and user preference | SPECIFIED |
| Same release, multiple encodings | Compare files without deleting lower-bitrate or alternate sources | SPECIFIED |
| Automatic identity matching | Must expose confidence and supporting evidence; low confidence requires user confirmation | SPECIFIED |
| Quality score | No single purity percentage; show individual measurements and uncertainty | SPECIFIED |
| File mutation | Forbidden; all operations are metadata-only unless the user explicitly requests a separate copy/export | SPECIFIED |

## Required tests

| Test | Acceptance evidence | Status |
|---|---|---|
| Entity separation | Two recordings under one work remain distinct | NOT_TESTED |
| Release-version association | Remaster and original files link to the same recording without merging local assets | NOT_TESTED |
| User preference | Preferred selection survives restart and does not alter source files | NOT_TESTED |
| Ambiguous match | Low-confidence association is rejected or confirmed explicitly | NOT_TESTED |
| Measurement comparison | Values come from the referenced local file hash and analyzer version | NOT_TESTED |
| Non-destructive guarantee | Before/after source hashes and mtimes are unchanged | NOT_TESTED |

## Acceptance rule

R8 may be marked PASS only after the entity model, association workflow, comparison UI, and non-destructive tests are implemented. The present document is a specification, not a completed feature.
