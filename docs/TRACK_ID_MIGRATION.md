# Track identity and the migration to it — musme 1.0.3

What a track's identity was, what it is now, how an existing library is moved
across without losing anything, and what was verified.

## 1. The defect

Until 1.0.2 a track's ID was a hash of its path:

```go
// internal/local/catalog.go, before
it := &item{entry: sorted[i], id: makeID("track", sorted[i].Path)}
```

Everything that names a track names that ID: likes, playlist entries, play
history, the saved session, and the lyric cache keyed on the file. So the path
was the identity, and the path is the one thing about a music file that changes
for reasons that have nothing to do with the music. Rename a file, move it into
a folder, fix a typo in an album name — the likes and playlist places that named
it point at nothing. Nothing said so; the rows simply disappeared.

The reverse also failed quietly. Put a different file at the same path and it
inherited the old track's likes and history, because the ID was still the same
hash of the same path.

## 2. The identity model

Several different questions hide behind "the same track", so they are kept
apart instead of collapsed into one ID.

| Name | Made from | Authoritative? | What it is for |
| --- | --- | --- | --- |
| `TrackID` (`id`) | `crypto/rand`, 16 bytes, hex | yes | The logical track. What likes, playlists, history and the session name. Made once, never changed. |
| `RecordingID` (`recordingId`) | folded artist, title, album, disc, track, duration to the second | no, advisory | Says two files are probably one recording. Groups; never merges. |
| `FileID` (`fileId`) | size + `SampleHash` | no | Says two files are the same bytes. This is what a rename or a move is followed by. |
| `SampleHash` (`sampleHash`) | 3 × 64 KiB at start, middle and end, hashed with their offsets | no | The sample `FileID` is made from, kept so a closer look needs no re-read. |
| `ContentHash` (`contentHash`) | — | reserved | The whole file, if it is ever worth reading every byte to index a library. |
| `PCMHash` (`pcmHash`) | — | reserved | The decoded audio, for the day a re-encode has to be recognised as one. |
| `Fingerprint` (`fingerprint`) | — | reserved | An acoustic fingerprint, which is the only thing that would recognise a re-encode or a different master. |
| `RecordingVersion` (`recordingVersion`) | count of tag-level changes seen at one path | yes | A file replaced by a different recording is recorded as another version of the same track, not merged into it silently. |
| `LegacyID` (`legacyId`) | the version 2 path hash | — | What the ID was before the migration, so a downgrade can map back. |

Only `TrackID` is authoritative. Everything else is evidence about a file, used
to decide what to do at a moment — never to decide that two tracks are one.

Two details that look arbitrary and are not:

**The modification time is not in `FileID`.** A backup tool that rewrites
timestamps would otherwise cost a library its identity, which is a worse
failure than reading three chunks again.

**Duration is in `RecordingID` to whole seconds.** Two rips of one recording
differ by a fraction of a second; two different recordings of one song usually
differ by more. Case and spacing are folded, since taggers disagree about both;
nothing else is, because "Live" and "Live at Leeds" are not the same recording
and stripping punctuation would sooner or later make them look it.

## 3. Where it is kept

`local/index.json`, version 3. The identity is embedded in each entry, so a
library that already exists gains the fields in place:

```json
{
  "version": 3,
  "tracks": [
    {
      "path": "C:\\Users\\…\\Angel - 陶喆.flac",
      "title": "Angel", "artist": "陶喆", "size": 31842881, "mod": 1726000000000000000,
      "id": "a245f86c7812baa05e71c5714dc8421b",
      "recordingId": "6b1e…", "fileId": "9f02…", "sampleHash": "3ac5…",
      "legacyId": "7972340a7518bc9a"
    }
  ]
}
```

`library.json` — likes, playlists, play history, folders — is **not** touched by
the migration. That is the whole point of the design below.

## 4. Migrating a version 2 index

A version 2 ID was `makeID("track", path)`. The migration writes that same hash
into the entry as the track's own ID:

```go
func migrateFromV2(tracks []entry) []entry {
	for _, e := range tracks {
		e.ID = makeID("track", e.Path) // the ID it had all along, made explicit
		e.LegacyID = e.ID
		e.RecordingID = recordingID(&e)
	}
}
```

So every like, playlist entry, history row and saved session already names the
right track, and **nothing has to be rewritten**. There is no window in which a
half-migrated library shows wrong likes, and no reconciliation pass that can
fail halfway.

What the migration cannot know without reading the files is what their bytes
are, so `FileID` and `SampleHash` are left empty and the first scan fills them
in — the scan reads every file again anyway, because what is kept of one
changed with the version.

Nothing is destructive:

* `index.json.v2.bak` is written before the first version 3 index replaces it,
  and never overwritten afterwards (`keepIndexBackup`).
* Every entry keeps its old ID in `legacyId`.
* If the index says a version the app does not know, it is ignored and rebuilt
  rather than guessed at.

The entries are also **not** filtered by the configured folders at load time
any more. That filter used to be safe, because a version 2 ID could be recomputed
from any path; now it would throw away the identity of every track on a drive
that happens to be unplugged while the app starts. Such a track is marked away
by the scan instead, and comes back with its own ID when its folder does.

## 5. Following a file to a new place

A rename or a move is recognised from the bytes, not the path:

1. The scan walks the folders. A file still at a path the index knows keeps that
   track's identity outright — whatever its tags now say (`carryIdentity`).
2. A file at a path the index does not know is looked up among the tracks whose
   files are away, by `FileID`, and adopted only if the `RecordingID` matches
   too. Each away track can be adopted once.
3. Anything else is a new track, with a new random ID.

The `RecordingID` check is not decoration. Identical bytes imply identical tags,
so it can only ever refuse an adoption that the byte match allowed; writing it
down is what keeps the rule this must never break — two different recordings are
never merged — visible where it is relied on.

Files that are still where they were are never adoptable. Two copies of one file
in a library are two tracks, and the listener may keep both.

A track whose file is away is kept as a **ghost**: resolvable by ID, so likes,
playlists and history still name it, listed nowhere, and marked `Unavailable` in
`music.Track` — a state the UI already had, dimming the row and refusing to play
it. Ghosts are capped at 2000, newest kept, so a library that keeps losing files
does not grow without end.

## 6. What was verified

`internal/local/identity_test.go`, the six required scenarios:

| # | Scenario | Test | Result |
| --- | --- | --- | --- |
| 1 | A like survives a rename | `TestLikeSurvivesRename` | PASS |
| 2 | A playlist survives a move to another folder | `TestPlaylistSurvivesMove` | PASS |
| 3 | A logical ID survives an embedded metadata change | `TestIDSurvivesMetadataChange` | PASS |
| 4 | Same name, different recordings stay apart | `TestSameNameDifferentRecordingsStayApart` | PASS |
| 5 | A temporarily offline song keeps its history | `TestOfflineTrackKeepsHistory` | PASS |
| 6 | A failed migration can be rolled back | `TestMigrationFromPathIDs` | PASS |

Run five times over to catch flakiness: `go test ./internal/local/ -run '…'
-count=5` → `ok 1.665s`, no retries.

Existing behaviour that had to change with it:

| Test | What it now asserts |
| --- | --- |
| `TestStableIDs` | The ID is stable across a rescan and across a restart in one data directory, and is 32 hex characters, not a path hash. |
| `TestFileGoesAndComesBack` | A track whose file is away stays in Recent and in playlists, marked `Unavailable`. |
| `TestFoldersComeAndGo` | Taking a folder away leaves its playlist entries and likes in place, marked `Unavailable`. |
| `TestMoveAroundATrackAway` | Playlist order still moves around an away track; moving one past the end still errors. |

On the real library, with the real index the installed release wrote
(`TestRealIndexMigration`, gated by `MUSME_REAL_INDEX`, run against a copy in a
temporary data directory):

```
local: index migrated from version 2, 300 tracks kept the IDs they had
    real_library_manual_test.go:169: migrated 300 tracks, all keeping the ID the old release gave them
--- PASS: TestRealIndexMigration (0.52s)
```

300 of 300, every entry with a non-empty `FileID`, `SampleHash` and
`RecordingID`, the index at version 3 and `index.json.v2.bak` at version 2.

And the music itself, with `MUSME_REAL_LIBRARY`:

```
local: 300 tracks, 0 followed to a new path, 300 new, 0 away
    scanned 300 tracks in C:\Users\wuxi3\Desktop\music
      .mp3   50
      .flac  231
      .m4a   19
    verified 827 files unchanged
```

No file was written, moved or re-timed. 300 tracks and 827 files is the same
count G0 recorded before any of this was written.

## 7. Going back

The backup is a complete version 2 index, so:

1. Quit musme.
2. Copy `index.json.v2.bak` over `index.json`.
3. Start the version that wrote it. The path hashes are recomputed from the
   paths and everything lines up again.

`library.json` never changed, so there is nothing else to undo. This is exercised
by the second half of `TestMigrationFromPathIDs`, which restores the backup,
opens the library again and gets the same IDs back.

## 8. Verdicts

| Item | Verdict | Note |
| --- | --- | --- |
| Persistent track UUID, path no longer the ID | PASS | Random 128-bit, kept in the index |
| Logical / recording / file / path / sample distinctions | PASS | `identity` struct; reserved hashes documented, not computed |
| Favourites survive a rename | PASS | |
| Playlist survives a move | PASS | Across folders, by bytes |
| Logical ID survives a metadata change | PASS | Version counted instead |
| Same-name different recordings stay apart | PASS | |
| Offline track keeps history | PASS | Ghost, `Unavailable` |
| Migration of path IDs | PASS | 300/300 on the real index |
| Rollback | PASS | Backup + `legacyId`, both tested |
| Real library untouched | PASS | 827 files, size and mtime |
| Reuse of existing persistence, no SQLite | PASS | JSON index; likes and playlists already named IDs |

## 9. Limits, stated rather than hidden

* **`FileID` is a sample, not the file.** Two files that differ only outside the
  three sampled chunks look alike. Nothing merges on `FileID` alone, and a
  listener's library rarely holds such a pair; `ContentHash` is where that would
  be closed if it ever mattered.
* **A move is followed only while the track is a ghost.** Move a file while the
  app is not running and it is adopted on the next scan; move it twice between
  scans and only the second position is seen, which is still correct. But a file
  moved *and* edited in between is a new track, because its bytes changed.
* **The ghost cap.** `pruneGhosts` keeps the newest 2000;
  `TestPruneGhostsKeepsTheNewest` checks that it drops the oldest ones, not
  the newest.
* **A re-encode is a different track.** Without `Fingerprint` there is nothing
  to recognise the same performance in different bytes, and guessing from
  `RecordingID` is exactly the merge this design refuses to do.
* **`legacyId` is written once and kept.** It is small, and it is the only record
  of what the ID was before, so it is not pruned.

## 10. R0专项回归 (2026-11-26)

`internal/local/identity_test.go` now also checks the two embedded changes
explicitly: `TestIDAndAssociationsSurviveEmbeddedCoverAndLyricChange` rewrites
`APIC` and `USLT` in a temporary MP3, rescans, and asserts that the ID, like,
playlist position and history stay the same while the lyrics read from the new
tag. The original six scenarios and the three changed contracts were rerun with
`-count=5`: `ok musme/internal/local 1.525s`, no retries.

Session association was checked separately with
`go test ./internal/player -run TestPlaybackSessionRestore -count=5`: `ok
2.137s`. A restored session still loads at the saved position of the same
logical track; the app-level session path had already named IDs, not paths.

On the real version 2 index, in a temporary data directory, R0 repeated the
migration: `300 tracks kept the IDs they had`, `ok 0.59s`. The real library was
only read: `300 tracks`, `.mp3 50 / .flac 231 / .m4a 19`, and the scan reported
`828 files unchanged`. The earlier 827 count is investigated in
`archive/FILE_INTEGRITY_DIFF.md`; the difference is not silently treated as the same
baseline. No file in `C:\Users\wuxi3\Desktop\music` was renamed, moved,
re-encoded or retagged by any of these tests.

## 11. A file back as it left (2026-12-08)

A scan reads again only what changed, by size and modification time. A path
whose track was a ghost kept the ghost entry when its file came back with the
size and time it had left with — a drive plugged in again, a file restored
from a backup — so the song stayed unlisted and `Unavailable` for good, though
its ID, likes and playlists were intact. `TestOfflineTrackKeepsHistory` failed
now and then for this reason: rewriting the file within the file system's
timestamp granularity gave it the same time.

The scan now clears the ghost mark of every path whose file it finds, and
saves the index when it did. `TestTrackBackUnchangedIsListedAgain` covers it
deterministically, with `os.Chtimes` putting the old time back, and checks the
track, its like and the saved index after a restart.
