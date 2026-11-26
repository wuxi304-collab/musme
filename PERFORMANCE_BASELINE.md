# Performance Baseline — musme / MyGo Music Pro

**Status:** **PASS** for build, tests, startup and idle CPU; **NOT_TESTED** for GPU, frame rate and playback-load CPU.

## 1. Environment

- OS: Windows (hostname `amiao2027`).
- Go module: `musme`, Go 1.27.3.
- Native build: `go tool mygo build -platform windows/amd64 -skip-installer`.
- Runtime data: isolated `%APPDATA%` and `%LOCALAPPDATA%` under `mygo-pro-runtime-appdata`; installed musme data untouched.
- Library: `C:/Users/wuxi3/Desktop/music` (300 audio, 296 JPG, 209 LRC).

## 2. Build and test timings

| Measurement | Result | Status |
|---|---:|---|
| `go tool mygo build` compile | 2.9 s | **PASS** |
| Full mygo build | 3.5 s | **PASS** |
| Built binary | 28.1 MB | **PASS** |
| `go test ./internal/...` | all packages ok; app tests ~51 s | **PASS** |
| Focused lyric tests | `internal/lyrics` + `internal/local` ok | **PASS** |
| Real-library decode test | 0.086 s | **PASS** |

## 3. Startup

Measured from `subprocess.Popen` to a visible top-level `musme` window:

```text
PID 34012
WINDOW_VISIBLE_SECONDS 0.21
```

This was a warm start: `index.json` already existed from the first isolated run. The first run successfully built an index with 300 entries and cached covers, but its exact cold-start time was not captured; cold startup is therefore **PARTIAL**.

## 4. Idle process metrics

Sample after startup and window rendering:

```text
SecondsSinceStart : 12.96
CPU_Total         : 2.765625 s
WorkingSet        : 200.5 MB
Threads           : 100
Handles           : 749
```

Idle `% Processor Time` counter over a 5-second interval:

```text
\\amiao2027\process(musme)\% processor time = 0
```

**Interpretation:** after the initial scan/settle, the app reached a genuinely idle state with no measurable CPU. This is **PASS** for the sampled window only; it is not a claim about all views or long-running sessions.

## 5. Playback-load CPU

A 6–8 second CPU sample after simulated media-key/UI interaction remained at 0%, but the player bar did not enter a confirmed playing state. Therefore playback CPU, audio buffer underruns and device latency are **NOT_TESTED**, not “0%”.

## 6. GPU and frame budget

- Source-level frame-budget tests exist in `internal/app/perf_test.go:51-70,88-110,121-139` and pass under `go test ./internal/...`.
- Artwork cache memory tests exist in `internal/app/artwork_test.go:40-72,142`.
- Runtime GPU utilization and UI frame rate were not sampled: **NOT_TESTED**.

## 7. Existing optimizations confirmed in source

| Area | Evidence | Status |
|---|---|---|
| Idle rendering termination | `app.go:394-397`, `app/perf_test.go:88-110` | **PASS** static/test |
| Cover cache LRU + 64 MB cap | `app/artwork.go:42-106` | **PASS** |
| Single-flight cover loads | `app/artwork.go:189-221` | **PASS** |
| Decode pixel budget + heap return | `app/artwork.go:232-333` | **PASS** |
| Audio ahead prefetch | `player/ahead.go:44-76` | **PASS** |
| Audio disk cache | `player/cache.go` | **PASS** |
| Session saves only while dirty/playing | `app/session.go:26-63` | **PASS** |

## 8. Recommendations

1. Add a built-in perf HUD behind a dev flag to capture runtime FPS, frame time and GPU process counters.
2. Add a deterministic playback benchmark with a null audio sink for CPU/buffer measurement.
3. Measure cold scan separately from warm startup in a repeatable harness.
4. Track working set after `N` track changes and `N` cover loads to detect leaks.
5. Keep frame-budget tests mandatory before UI changes.

## 1.0.3 follow-up (2026-11-26)

The NOT_TESTED items above were measured in `PERFORMANCE_PROFILE.md`:

- Cold start 0.216 s, warm 0.305 s to a visible window.
- Playback CPU 5.45 s over 90 s including startup; 3,991,552 frames, 0 underruns.
- Live frame log: no frame over 8 ms after the first two at startup.
- Heap settles to 8–13 MB after a transient startup peak; goroutines 8 → 6 over 90 s; 3 → 3 over six more songs in a unit test.
- Synthetic 10,000-track index opens in 34 ms.

GPU utilisation remains **NOT_TESTED**: the frame log records work per frame,
not a GPU counter. No forced GC, no smaller audio buffer and no other
stability trade was made to improve these figures.
