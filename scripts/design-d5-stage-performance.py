from __future__ import annotations

import argparse
import ctypes
from ctypes import wintypes
import hashlib
import json
import math
import os
from pathlib import Path
import re
import shutil
import statistics
import subprocess
import sys
import time
from datetime import datetime, timezone

import psutil


FRAME_TOTAL = re.compile(r"frame (\d+) took ([\d.]+) ms:")
FRAME = re.compile(
    r"frame (\d+) took ([\d.]+) ms: build ([\d.]+)(?: ms)?, layout ([\d.]+)(?: ms)?, "
    r"paint ([\d.]+)(?: ms)?, present ([\d.]+)(?: ms)?.*?other ([\d.]+)(?: ms)?"
)


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def prepare_fixture(source: Path, run_dir: Path) -> dict:
    if not source.is_file():
        raise SystemExit(f"source audio is missing: {source}")
    library = run_dir / "stage-library"
    library.mkdir(parents=True)
    audio = library / source.name
    shutil.copy2(source, audio)
    if sha256(source) != sha256(audio):
        raise SystemExit("copied audio does not match the read-only source")
    sidecar = audio.with_suffix(".lrc")
    lines = []
    for second in range(180):
        minute, sec = divmod(second, 60)
        lines.append(f"[{minute:02d}:{sec:02d}.00]Stage frame budget line {second + 1:03d}")
    sidecar.write_text("\n".join(lines) + "\n", encoding="utf-8")
    settings = {
        "language": "en",
        "appearance": "system",
        "quality": "high",
        "volume": 0,
        "normalize": True,
        "notchActivity": True,
        "appIcon": "dock-and-menubar",
        "cacheMB": 2048,
        "lyricsSize": 30,
        "lyricsStage": True,
        "stageStyle": "partita",
        "stageSparks": True,
        "lowPower": False,
    }
    return {
        "library": str(library),
        "audio": str(audio),
        "sidecar": str(sidecar),
        "source": str(source),
        "sourceBytes": source.stat().st_size,
        "sourceSha256": sha256(source),
        "copySha256": sha256(audio),
        "settings": settings,
        "sidecarNote": "Synthetic timed LRC in a temporary copy; the source audio is unchanged.",
    }


def window_for_pid(pid: int) -> tuple[int, tuple[int, int, int, int], int]:
    user32 = ctypes.WinDLL("user32", use_last_error=True)
    found = []

    @ctypes.WINFUNCTYPE(wintypes.BOOL, wintypes.HWND, wintypes.LPARAM)
    def enum_window(hwnd, _):
        owner = wintypes.DWORD()
        user32.GetWindowThreadProcessId(hwnd, ctypes.byref(owner))
        if owner.value == pid and user32.IsWindowVisible(hwnd):
            rect = wintypes.RECT()
            user32.GetWindowRect(hwnd, ctypes.byref(rect))
            dpi = user32.GetDpiForWindow(hwnd)
            found.append((int(hwnd), (rect.left, rect.top, rect.right, rect.bottom), int(dpi)))
            return False
        return True

    user32.EnumWindows(enum_window, 0)
    if not found:
        raise RuntimeError("no visible window for process")
    return max(found, key=lambda item: (item[1][2] - item[1][0]) * (item[1][3] - item[1][1]))


def wait_for_window(proc: psutil.Process, timeout: float) -> tuple[float, dict]:
    started = time.monotonic()
    last = None
    while time.monotonic() - started < timeout:
        if not proc.is_running():
            raise RuntimeError(f"app exited before opening a window: {last}")
        try:
            hwnd, rect, dpi = window_for_pid(proc.pid)
            scale = dpi / 96 if dpi else 1
            return time.monotonic() - started, {
                "hwnd": hwnd,
                "physical": {"width": rect[2] - rect[0], "height": rect[3] - rect[1]},
                "logical": {"width": (rect[2] - rect[0]) / scale, "height": (rect[3] - rect[1]) / scale},
                "dpi": dpi,
                "scalePercent": round(scale * 100),
            }
        except RuntimeError as exc:
            last = str(exc)
        time.sleep(0.02)
    raise RuntimeError(f"window did not appear: {last}")


def percentile(values: list[float], fraction: float) -> float:
    ordered = sorted(values)
    return ordered[max(0, math.ceil(len(ordered) * fraction) - 1)]


def read_metrics(path: Path) -> list[dict]:
    rows = []
    if path.exists():
        for line in path.read_text(encoding="utf-8").splitlines():
            try:
                rows.append(json.loads(line))
            except json.JSONDecodeError:
                continue
    return rows


def run_variant(name: str, exe: Path, fixture: dict, run_dir: Path, settle: float, sample: float) -> dict:
    variant_dir = run_dir / name
    appdata = variant_dir / "appdata"
    localappdata = variant_dir / "localappdata"
    data = appdata / "musme" / "local"
    data.mkdir(parents=True)
    localappdata.mkdir(parents=True)
    write_json(data / "library.json", {"folders": [fixture["library"]]})
    write_json(data.parent / "settings.json", fixture["settings"])
    metrics_path = variant_dir / "metrics.jsonl"
    log_path = variant_dir / "app.log"
    env = os.environ.copy()
    env.update({
        "APPDATA": str(appdata),
        "LOCALAPPDATA": str(localappdata),
        "MM_METRICS": str(metrics_path),
        "MM_PLAY": "1",
        "MYGO_FRAME_STATS": "all",
    })
    env.pop("MYGO_UNCAPPED", None)
    env.pop("MM_TRACK_CONTAINS", None)
    env.pop("MM_SEEK_SECONDS", None)
    with log_path.open("wb") as log:
        proc = subprocess.Popen(
            [str(exe)], cwd=str(exe.parent), env=env,
            stdout=log, stderr=subprocess.STDOUT,
            creationflags=subprocess.CREATE_NEW_PROCESS_GROUP,
        )
    process = psutil.Process(proc.pid)
    result = {"name": name, "exe": str(exe), "pid": proc.pid, "sha256": sha256(exe)}
    try:
        startup, window = wait_for_window(process, 30)
        result["startupSeconds"] = startup
        result["window"] = window
        print(f"READY {name} {proc.pid}", flush=True)
        time.sleep(settle)
        sample_offset = log_path.stat().st_size
        process.cpu_percent()
        samples = []
        started = time.monotonic()
        while time.monotonic() - started < sample:
            try:
                with process.oneshot():
                    samples.append({
                        "at": time.monotonic() - started,
                        "cpuPercent": process.cpu_percent(),
                        "workingSetBytes": process.memory_info().rss,
                        "privateBytes": process.memory_info().private,
                        "threads": process.num_threads(),
                        "handles": process.num_handles(),
                    })
            except psutil.NoSuchProcess:
                break
            time.sleep(0.5)
        result["sampleSeconds"] = time.monotonic() - started
        result["process"] = {
            "cpuPercentMean": statistics.mean(s["cpuPercent"] for s in samples) if samples else None,
            "cpuPercentMax": max(s["cpuPercent"] for s in samples) if samples else None,
            "workingSetBytesMax": max(s["workingSetBytes"] for s in samples) if samples else None,
            "privateBytesMax": max(s["privateBytes"] for s in samples) if samples else None,
            "threadsMax": max(s["threads"] for s in samples) if samples else None,
            "handlesMax": max(s["handles"] for s in samples) if samples else None,
        }
    finally:
        if process.is_running():
            process.terminate()
            try:
                process.wait(timeout=5)
            except psutil.TimeoutExpired:
                process.kill()
                process.wait(timeout=5)
    with log_path.open("rb") as log:
        log.seek(sample_offset)
        text = log.read().decode("utf-8", errors="replace")
    phases = {
        int(match.group(1)): {
            "build": float(match.group(3)), "layout": float(match.group(4)),
            "paint": float(match.group(5)), "present": float(match.group(6)),
            "other": float(match.group(7)),
        }
        for match in FRAME.finditer(text)
    }
    frames = []
    for match in FRAME_TOTAL.finditer(text):
        number = int(match.group(1))
        frames.append({"number": number, "total": float(match.group(2)), **phases.get(number, {})})
    active = [f["total"] for f in frames if f["number"] > 1]
    result["frames"] = {
        "window": "sample only; startup and opening transition excluded",
        "total": len(frames),
        "afterFirst": len(active),
        "p50Ms": percentile(active, 0.50) if active else None,
        "p95Ms": percentile(active, 0.95) if active else None,
        "maxMs": max(active) if active else None,
        "firstMs": frames[0]["total"] if frames else None,
        "phaseP95Ms": {
            key: percentile([f[key] for f in frames[1:] if key in f], 0.95)
            if any(key in f for f in frames[1:]) else None
            for key in ("build", "layout", "paint", "present", "other")
        },
    }
    if len(active) < 100:
        result["stageGate"] = "FAIL: fewer than 100 frames after the first; Stage was not observed animating"
    elif result["frames"]["p95Ms"] > 16.7:
        result["stageGate"] = "FAIL: active frame p95 exceeds 16.7 ms"
    else:
        result["stageGate"] = "PASS"
    rows = read_metrics(metrics_path)
    result["playback"] = {
        "samples": len(rows),
        "decodedFrames": max((r.get("DecodedFrames", 0) for r in rows), default=0),
        "underruns": max((r.get("Underruns", 0) for r in rows), default=0),
        "peak": max((r.get("Peak", 0) for r in rows), default=0),
        "positionSeconds": max((r.get("Position", 0) for r in rows), default=0) / 1e9,
        "deviceOpen": any(r.get("DeviceOpen") for r in rows),
        "deviceError": next((r.get("DeviceErr") for r in reversed(rows) if r.get("DeviceErr")), ""),
        "deviceName": next((r.get("DeviceName") for r in reversed(rows) if r.get("DeviceName")), ""),
        "deviceFormat": next((r.get("DeviceFormat") for r in reversed(rows) if r.get("DeviceFormat")), None),
        "goroutinesMax": max((r.get("goroutines", 0) for r in rows), default=0),
        "heapBytesMax": max((r.get("heapBytes", 0) for r in rows), default=0),
    }
    if result["playback"]["decodedFrames"] <= 0 or not result["playback"]["deviceOpen"]:
        result["playbackGate"] = "FAIL: real decoded frames and an open device were not both observed"
    elif result["playback"]["underruns"] != 0:
        result["playbackGate"] = "FAIL: underruns observed"
    else:
        result["playbackGate"] = "PASS"
    write_json(variant_dir / "result.json", result)
    return result


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--baseline", type=Path, required=True)
    parser.add_argument("--current", type=Path, required=True)
    parser.add_argument("--variant", choices=("baseline", "current", "both"), default="both")
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--work", type=Path, default=Path(".tmp/d5/stage-performance"))
    parser.add_argument("--settle", type=float, default=8)
    parser.add_argument("--sample", type=float, default=35)
    args = parser.parse_args()
    if os.name != "nt":
        raise SystemExit("this native frame sampler is Windows-only")
    run_dir = args.work.resolve() / datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    run_dir.mkdir(parents=True)
    fixture = prepare_fixture(args.source.resolve(), run_dir)
    write_json(run_dir / "fixture.json", fixture)
    print("Open Now Playing with Ctrl+L in each musme window during the first 8 seconds.", flush=True)
    results = []
    variants = (("baseline", args.baseline.resolve()), ("current", args.current.resolve()))
    if args.variant != "both":
        variants = tuple(item for item in variants if item[0] == args.variant)
    for name, exe in variants:
        print(f"RUN {name}", flush=True)
        results.append(run_variant(name, exe, fixture, run_dir, args.settle, args.sample))
        print(json.dumps(results[-1], ensure_ascii=False), flush=True)
    summary = {
        "generatedAt": datetime.now(timezone.utc).isoformat(),
        "method": "Nearest-rank percentiles over every logged frame after frame 1; normal 60 Hz cap.",
        "fixture": fixture,
        "results": results,
        "limits": ["No GPU counter", "No audible listening", "Synthetic LRC beside one copied real audio file"],
    }
    write_json(run_dir / "summary.json", summary)
    print(f"SUMMARY {run_dir / 'summary.json'}", flush=True)
    return 0 if all(r["stageGate"] == "PASS" and r["playbackGate"] == "PASS" for r in results) else 1


if __name__ == "__main__":
    sys.exit(main())
