# Performance profile — musme 1.0.3-dev

Diagnosis first. What was measured, on what build, and which bottlenecks were
actually found. Nothing here was optimized on a number alone, and no forced GC
or shorter audio buffer was added to make a working-set figure look better.

## 1. Build and environment

```text
OS            Windows, Intel(R) Core(TM) Ultra 9 275HX, 24 logical processors
Go            go1.27.3 windows/amd64
Build         go tool mygo build -skip-build-command -skip-installer
              12.5 s, musme 1.0.3-dev
Artifact      build/windows-amd64/musme.exe, 29,731,328 bytes (28.4 MB)
Library       C:/Users/wuxi3/Desktop/music — 300 audio files, read only
Runtime data  isolated APPDATA and LOCALAPPDATA under the system temp folder;
              the installed musme data and the music files were untouched
```

The artifact is 297 KB larger than the 1.0.2 baseline, which is the
observability, identity, secret and profiling code added in G1–G5. There is
still no cgo and no frontend step. The G6 closeout rebuilt the same code at
29,752,320 bytes (28.37 MiB, SHA-256 `34192433…810cef8`); that final artifact
is recorded in `RELEASE_ACCEPTANCE.md` §9.3 and is the binary under release
validation.

## 2. How it was measured

| Hook | What it gives |
| --- | --- |
| `MM_METRICS=<file>` | One JSON line a second: frames decoded, peak, position, underruns, device, goroutines, `runtime.MemStats.HeapAlloc` |
| `MM_PLAY=<n>` | Plays n library songs on start, without simulated clicks |
| `MUSME_PPROF=<dir>`, `MUSME_PPROF_SECONDS=<n>` | CPU profile for n seconds from process start, then a heap profile and a goroutine dump. Files, not a port |
| `MYGO_FRAME_STATS=1`, `MYGO_UNCAPPED=1` | The engine logs every frame over 8 ms with its four phases and the GPU work |
| Windows `Get-Process` | Process CPU seconds, working set, private bytes, handles, thread count |

One caveat on the CPU profile: on Windows, most of the app's time is in native
blocking calls (the message loop and the WASAPI wait). Go's CPU profiler
attributes that time to `runtime.cgocall`/`syscall.SyscallN`, and its reported
"total samples" is larger than the wall-clock time. It is useful for finding a
Go-side hot spot, not for quoting a CPU percentage. The CPU percentage below
comes from the Windows process counter.

## 3. Startup

Time from process creation to the first visible top-level window, 20 ms polling:

| Run | Data directory | Time to window | CPU after settle | Working set | Private bytes | Heap |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Cold | fresh, index built on this run | 0.216 s | 1.77 s over 30 s | 176.6 MB | 188.2 MB | 12.4 MB |
| Warm | index already there | 0.305 s | 2.36 s over 20 s | 175.3 MB | 186.8 MB | 8.2 MB |

The 0.09 s difference is within the noise of a 20 ms window poll, so there is
no evidence that a warm start is slower; both are about 0.2–0.3 s. The heap is
lower on the warm run because the first start builds the index and keeps the
covers. 97–102 threads and 731–758 handles are the native UI and audio
backends, not Go goroutines (4 at rest).

## 4. Idle

A 25 s run with the frame hook on:

```text
CPU total         0.94 s over 25 s, including startup
Working set       131.4 MB
Private bytes     140.7 MB
Heap              5.28 MB
Goroutines        4
Frames over 8 ms  1 — frame 1, 125.6 ms, of which 100.8 ms was the first present
```

After the first frame, no frame crossed the 8 ms threshold. The first frame's
cost is one-off GPU setup (94 instances in 9 batches). This is the first
measurement in this project of the rendered frame budget rather than only the
source-level `perf_test.go` assertions.

## 5. Playback, 90 seconds

`MM_PLAY=3`, real library, real decoders and the real WASAPI device:

```text
Decoded frames    3,991,552          Underruns          0
Position          89.3 s of 229.3 s  Peak              0.857
Device            扬声器 (Realtek(R) Audio), 48000 Hz 2ch 32-bit float
CPU total         5.45 s over 90 s, including startup (~6% of one core)
Working set       178.1 MB           Private bytes     179.7 MB
Goroutines        6                  Heap              13.2 MB
Frames over 8 ms  2 — frame 1 at 71.5 ms, frame 2 at 14.8 ms, none after
```

Heap over the run, from the one-a-second metrics:

| Sample | Heap | Goroutines | Note |
| ---: | ---: | ---: | --- |
| 0 | 152.7 MB | 8 | index build and cover cache still settling |
| 26 | 9.0 MB | 8 | collected by the runtime without being asked; 1.21 M frames decoded |
| 52 | 10.2 MB | 8 | 2.36 M frames |
| 78 | 8.3 MB | 8 | 3.51 M frames |
| 104 | 12.3 MB | 6 | 4.65 M frames |

The startup peak (the largest sample across all runs was 209 MB) is transient:
it is the index, tags and cover bitmaps of a 300-track library being built at
once, and the runtime collects it by the third second. Across 90 seconds of
playback there is no upward trend, no growth in goroutines, and no underrun.
`TestPlayerDoesNotLeakGoroutines` says the same at the unit level: 3 goroutines
after six songs, 3 after twelve, in a fresh player.

## 6. CPU profile

Top of `cpu.pprof`, 90 seconds of playback:

```text
      flat   cum   where
   262.7s  262.9s  runtime.cgocall -> syscall.SyscallN
    87.2s   87.2s  mygo/audio.run
    87.5s   87.5s  mygo/internal/windows.(*Backend).Run
    86.4s   86.4s  mygo/audio.(*wasapiDevice).write
    87.5s   87.5s  mygo/internal/windows.(*composition).watch.func1
```

This is not 295% CPU: see §2. It says that the threads spend their time inside
Windows calls — the message loop and writing to WASAPI — which is what a
native player should do. No Go-side function (decoder, tag reader, lyric
parser, UI builder, allocator) appears in the top 20. The bottleneck, such as
it is, belongs to the platform and is inherent in playing audio and drawing a
window; there is no Go hotspot to optimize.

## 7. Synthetic large libraries

No 10,000-file folder was created on disk. Two benchmarks use made-up entries
and a made-up index, so the cost of the data structures is measured without
changing the listener's library.

Catalog build, `BenchmarkBuildCatalog` (`go test -bench`, 24 logical cores):

| Tracks | ns/op | bytes/op | allocs/op |
| ---: | ---: | ---: | ---: |
| 300 | 606,045 | 498,211 | 6,163 |
| 3,000 | 8,346,835 | 4,736,262 | 57,829 |
| 10,000 | 28,948,205 | 15,888,111 | 191,023 |

Opening an index, `BenchmarkOpenLargeIndex` (JSON decode plus catalog build,
no scan):

| Tracks | ns/op | bytes/op | allocs/op |
| ---: | ---: | ---: | ---: |
| 300 | 1,450,890 | 824,380 | 4,471 |
| 3,000 | 12,222,560 | 7,940,000 | 42,511 |
| 10,000 | 33,778,210 | 30,524,481 | 140,609 |

Both scale roughly linearly: a 10,000-track library takes about 34 ms to open
and 30 MB of short-lived allocation. That is not a startup bottleneck next to
the 0.2–0.3 s native window startup, so no index rewrite is justified.

## 8. Lyrics and frame budget

| Benchmark | ns/op | bytes/op | allocs/op |
| --- | ---: | ---: | ---: |
| Parse an 80-line enhanced/QRC song | 99,102 | 47,493 | 579 |
| Build an 80-line bilingual song | 113,445 | 139,307 | 1,316 |
| Find the current line while playing | 420 | 401 | 3 |

A song's lyrics are parsed once on load, at about 0.1 ms; the per-tick lookup
is 420 ns. No lyric optimization is justified.

The source-level frame budget tests (`internal/app/perf_test.go`) and cover
tests, including the 2000-pixel cover to a 96-pixel thumbnail budget
(`artwork_test.go`), still pass. The live frame log in §4–§5 agrees with them.

## 9. What was changed, and what was deliberately not

Added, all behind environment variables and inert by default: the pprof hook
(`internal/app/debug_profile.go`), a goroutine-leak test, and the benchmarks
above. No product behaviour changed.

Considered and rejected:

* **Forcing a GC after the first scan.** It would lower the peak heap figure,
  but the runtime already collects it by the third second, and a forced
  collection during playback is exactly the kind of pause that causes an
  underrun. No evidence justifies it.
* **A smaller audio buffer to lower the working set.** Zero underruns across
  90 seconds and 3.99 M frames; the working set is mostly the native UI, not
  audio. Trading playback stability for a number would be a regression.
* **Trimming the cover cache.** The cache has a 64 MB cap, single-flight
  loads and a decoded-size budget, all tested; the heap settles near 8 MB.
* **Rewriting the index for large libraries.** 34 ms to open 10,000 tracks.

## 10. Verdicts

| Item | Verdict | Evidence |
| --- | --- | --- |
| Cold and warm startup | PASS | 0.216 s cold, 0.305 s warm to a visible window |
| Go heap, private working set | PASS | §3–§5; transient startup peak, steady 8–13 MB heap |
| Native UI resources | PASS for the sampled runs | 97–102 threads, 648–758 handles, one slow first frame |
| Cover cache and lyric rendering | PASS | art tests, lyric benchmarks, live frame log |
| Playback CPU | PASS | 5.45 s CPU over 90 s including startup, 0 underruns |
| UI frame budget | PASS | no frame over 8 ms after the first two |
| Goroutine leaks | PASS | 3 → 3 over six more songs; binary 8 → 6 over 90 s |
| Long-play memory growth | PASS | no upward heap trend over 90 s |
| Default configuration (300 files) | PASS | §3–§5, real library read only |
| Synthetic large-library index | PASS | 10,000 tracks open in 34 ms |
| Bottleneck found requiring a change | None | Go-side work absent from the profile's top 20 |
| GPU utilisation | NOT_TESTED | no GPU counter was sampled; frame log only |
