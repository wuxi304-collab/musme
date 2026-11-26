# Handoff — musme Release Gate R0 (2026-11-26)

## 1. Where the project is

| Item | Path |
| --- | --- |
| Source tree | `C:\Users\wuxi3\WorkBuddy AI\spaces\2026_11_25_14-29-56\repos\musme-src` |
| Git branch | `musme/release-1.0.3` |
| Real music library (read-only) | `C:\Users\wuxi3\Desktop\music` |
| R0 evidence | `C:\Users\wuxi3\WorkBuddy AI\spaces\2026_11_25_14-29-56\r0-validation` |
| Isolated builds | `C:\Users\wuxi3\WorkBuddy AI\spaces\2026_11_25_14-29-56\artifacts` |

Do **not** install, overwrite or publish anything. The installed 1.0.1 copy is
untouched. `mygo.config.ts` is still `version: "1.0.3-dev"`; no tag and no
formal `1.0.3` release exist.

## 2. Current Git state

Working tree is clean at `0d004af`.

```text
0d004af r0: document plugin supply chain verification
82840e2 r0: verify plugin source archives against commit trees
8cb6b21 r0: document real library integrity diff
243dc1b r0: fix vendored decoder ID3 size and FLAC EOF
93b91d1 r0: verify identity through embedded changes
bb8be98 r0: record hardware and audio device matrix
9291acb r0: record binary playback and loopback evidence
091eaf3 r0: search validation tracks by name
2e4b2d2 r0: add env-gated playback validation controls
60547e6 r0: reconcile 15 documents with current code
c71274d docs: close out 1.0.3-dev acceptance
a87a538 G6: keep every lyric shape, and say what the words are
```

`musme/release-1.0.3` was cut from `c71274d`; G0–G6 remain on
`musme/1.0.3-dev`. Each R0 stage is an independent commit.

## 3. Builds and evidence

| Artifact | SHA-256 | Use |
| --- | --- | --- |
| `artifacts/musme-1.0.3-dev-a87a538/musme.exe` | `3419243332991a55745d196e688900a19a48400c6ee65eb312c6d193f810cef8` | Final G0–G6 baseline build |
| `artifacts/musme-1.0.3-dev-091eaf3/musme.exe` | `be11f02d5f0fa9f2654b4b0f9cf44b7b5445bf452ddfecd09391d48c1ef605b1` | Build used for R0 playback/Loopback evidence |

**Important:** the source now contains commits `243dc1b` and `82840e2` that
are not in the `091eaf3` binary. If a fresh runtime check is needed, build a
new isolated artifact and record a new SHA before using it as evidence.

## 4. R0 completed so far

| Stage | Status | Output |
| --- | --- | --- |
| R0-0 document/code reconciliation | Done | `60547e6` |
| R0-1 release branch and isolated build | Done | `musme/release-1.0.3`, artifacts above |
| R0-2 playback, media keys, mute, long-compilation seek, Loopback | Done | `PLAYBACK_VALIDATION.md`, `r0-validation/*evidence.json` |
| R0-3 device/hardware matrix | Done | `HARDWARE_TEST_MATRIX.md`, `bb8be98` |
| R0-4 stable track ID regression | Done | `TRACK_ID_MIGRATION.md`, `93b91d1` |
| R0-5 file integrity diff and decoder fixes | Done | `FILE_INTEGRITY_DIFF.md`, `243dc1b`, `8cb6b21` |
| R0-6 plugin supply chain | Done | `PLUGIN_SUPPLY_CHAIN_REPORT.md`, `82840e2`, `0d004af` |

Notable R0-5/R0-6 code changes:

- Vendored MyGo FLAC/AAC ID3 syncsafe size expression fixed; FLAC now returns
  EOF at the declared sample count. Regression tests:
  `TestFLACID3TagSize`, `TestADTSID3TagSize`, `TestFLACTrailingBytes`.
- `scripts/patch-mygo-audio.sh` replays those vendor fixes; its stale
  `device.go.patch` copy was refreshed so replay no longer downgrades the
  stale-device fallback.
- Plugin source zipballs are pinned to an immutable commit SHA and every
  delivered file is checked against GitHub's git tree blob SHAs. Tests:
  `TestSourceArchiveRejectsChangedFile`,
  `TestSourceArchiveRejectsExtraFile`, `TestInstallFromRelease`.
- Full local verification passed: `go test ./... -count=1`.
- musme's own decode chain passed the real library: 300/300 files,
  8,892,036,862 samples.

## 5. Honest open gates

Do not turn any of these into PASS without new evidence:

| Gate | Current verdict |
| --- | --- |
| Audible playback by a human | **NOT_TESTED** |
| Playback-time device switch | **NOT_TESTED** |
| USB DAC/headphone hot-plug | **NOT_TESTED** |
| System default-device change | **NOT_TESTED** |
| Sleep/wake recovery | **NOT_TESTED** |
| GPU actual utilisation | **NOT_TESTED** |
| Plugin publisher signature | **NOT_IMPLEMENTED** |

WASAPI Loopback only proves a digital signal reached the default render
endpoint; it is not a listening test. `HARDWARE_TEST_MATRIX.md` has the exact
device and OS facts.

## 6. What remains

1. **R0-7** — performance and GPU verification. Record hardware, OS, window
   state, sample duration. Use `MM_METRICS`, `MM_PPROF`, `MYGO_FRAME_STATS`,
   Windows process counters. If GPU utilisation cannot be measured, mark it
   `NOT_TESTED`, not PASS.
2. **R0-8** — write `RELEASE_GATE_REPORT.md`, collect every gate verdict, and
   decide whether R1 may start. The answer today is **no**.
3. **R1** — conditional. Formal version, installer, `SHA256SUMS`, CHANGELOG,
   Git tag and Release Notes only after all gates PASS **and** the user
   explicitly authorises installation/covering/publication.
4. **A0–A5** — professional audio engine research on a separate `1.1.0`
   branch. Required reports: `AUDIO_BACKEND_ARCHITECTURE.md`,
   `WASAPI_FEASIBILITY.md`, `SIGNAL_PATH_SPEC.md`, `GAPLESS_VALIDATION.md`,
   `DSP_ARCHITECTURE.md`. Do not call WASAPI Exclusive "bit-perfect" without
   evidence.

## 7. Useful commands

```bash
SRC="C:/Users/wuxi3/WorkBuddy AI/spaces/2026_11_25_14-29-56/repos/musme-src"

git -C "$SRC" status --short
go -C "$SRC" test ./... -count=1
go -C "$SRC" build ./...

MUSME_REAL_LIBRARY="C:/Users/wuxi3/Desktop/music" \
  go -C "$SRC" test ./internal/player -run TestRealLibraryAllTracksDecode -count=1 -v

MUSME_REAL_LIBRARY="C:/Users/wuxi3/Desktop/music" \
  go -C "$SRC" test ./internal/local -run TestRealLibraryScan -count=1 -v

go -C "$SRC" test ./internal/player \
  -run 'Test(FLACID3TagSize|ADTSID3TagSize|FLACTrailingBytes)$' -count=1 -v

go -C "$SRC" test ./internal/plugin -count=1
```

All real-library tests are read-only and gated by environment variables. Keep
them that way; no destructive test may touch `C:\Users\wuxi3\Desktop\music`.
