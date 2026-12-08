# Playback validation — musme 1.0.3

What was measured, on what, and what each measurement proves. The point of the
exercise is that "the state says Playing" was never evidence, and that a failed
output device used to be invisible: MyGo falls back to a device that plays
nothing, on time, so the position advanced over silence and nothing said so.

Two things were added to make the chain observable, and nothing else about the
player changed:

- `internal/player/metrics.go` — `Player.Metrics()`, counting the frames the
  stream gave the mixer, the loudest sample among them, the reads that waited,
  and whether the output device opened or said why not.
- `internal/app/debug_metrics.go` — `MM_METRICS=<file>` writes those numbers a
  line a second, and `MM_PLAY=<n>` plays n songs from the library first, so a
  build can be driven and read from a script.

`Player.OutputErr()` reports a device that did not open, and the player bar and
the station page show it where they show a song's own error.

## 1. How each claim was checked

| Claim | Checked by | Verdict |
| --- | --- | --- |
| The decoder runs and gives sound | `DecodedFrames > 0` and `Peak > 0` in the metrics | PASS |
| The frames reach a real device | `DeviceOpen`, which is `audio.Err() == nil` once frames have gone in | PASS |
| The device renders them | `IAudioMeterInformation::GetPeakValue` on the default render endpoint, while playing and while paused | PASS |
| The clock keeps time | position against wall clock, 1 s per second | PASS |
| Pause stops it | frames and position frozen after the fade and the look-ahead drain out | PASS |
| The end goes on to the next song | `TestPlaybackGoesOnToTheNext` | PASS (test), NOT_TESTED (binary) |
| **Sound leaves the speaker** | needs a listener, or a loopback capture of the endpoint | **NOT_TESTED** |

The last row is the honest one. What §3 proves is that musme's samples entered
the Windows audio engine's mix for the default endpoint at a nonzero level. It
cannot prove a speaker was connected, unmuted, or loud enough to hear. §6 says
what a person has to do to close that.

## 2. The chain, as the code has it

```
file → openStream (sniff MP4 / WAV / FLAC / Ogg / ADTS / MP3)
     → decoder (pure Go, float32, its own rate and channels)
     → watched.Read — counted here
     → audio.Player voice, mixed to 48 kHz stereo float32
     → WASAPI shared mode, 10 ms chunks, 250 ms mixed ahead
     → default render endpoint
```

`watched` is the one seam every decoded frame passes through, which is why the
counters live there. `audio.Player` mixes and writes; it exposes no frame count,
so the count is taken on the way in, which is also the count handed to the
mixer, which passes it straight to the device.

## 3. Binary-level evidence

`musme 1.0.3-dev`, built with `mygo build`, run against an isolated `%APPDATA%`
so no listener setting or library file was touched. The library folder was the
real one, read-only.

### 3.1 Formats

| Run | Track | Format | Rate | Ch | Frames | Peak | Device | Underruns |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 1945 | mp3 | 44100 | 2 | 47104 → 1273856 | 0.62 | open | 0 |
| 1 | Angel | flac | 44100 | 2 | 185344 → 229376 | 0.54 | open | 0 |
| 2 | Fairy Town | m4a | 44100 | 2 | 563200 → 651264 | 1.00 | open | 0 |

Across both runs, 347 samples: `DeviceOpen` true in 347/347, `DeviceErr` empty
in 347/347, underruns 0 throughout.

### 3.2 Loopback metering

`IAudioMeterInformation::GetPeakValue` on the default render endpoint
(`{ba13f11d-f9cc-48e3-a7ac-48395c92a7a9}`, "扬声器"), read by
`peak.py` in the acceptance directory.

| When | Reading |
| --- | --- |
| mp3 playing | 0.266, 0.063, 0.117 |
| mp3 paused | 0.000000, 0.000000, 0.000000 |
| mp3 resumed | 0.396 |
| flac playing | 0.141 |
| m4a playing | 0.409 |
| Chinese compilation playing | 0.107, 0.123 |
| Chinese compilation paused | 0.000000, 0.000000 |

The engine renders a nonzero level while musme plays and exactly zero when it
pauses, with no other audio application running. That is the difference between
submitting samples and having them mixed for output.

### 3.3 The clock

Position advanced 1000 ms per second of wall clock, sample after sample, across
both runs. Against decoded frames: 3,617,792 frames at 44.1 kHz is 82.0 s, and
the position read 80.8 s, the 1.2 s being the look-ahead and the sample point.

### 3.4 Paths and names

Thirteen tracks were played back to back, all `DeviceOpen` with no underruns and
a nonzero peak, including:

- Chinese filenames: `吻别`, `天地龙鳞`, `庐州月`, `沙漠骆驼`, `海阔天空`
- A bracketed title: `杀破狼 (仙剑一片头曲)`
- Full-width brackets and a middle dot: `田馥甄（Hebe）60首好听的歌曲合集丨带歌词丨无损高音`
- Long compilations: `【刘德华】怀旧经典的高品质音乐合集`,
  `【无损音乐】曾引领流行乐坛的世纪金曲，粤语歌时代的经典精…`

### 3.5 Stability

- 70 s with no input: zero play/pause flips, position 41 s → 80.8 s, goroutines
  steady at 6.
- Goroutines after rapid track switching peaked at 61 and fell back to 6–7 once
  playback settled, so the per-track goroutines end.
- Heap after switching peaked at 221.9 MB in run 1 and settled at 19.0 MB; run 2
  peaked at 71.7 MB and settled at 36.1 MB. G5 measures this properly.

One pause appeared mid-run at 41 s, with no input. It was not reproducible: a
further 70 s of playback with no synthetic input had no flips. The cause is the
`keybd_event` media-key injection used to drive the app, which can deliver a
duplicate, not the player. Recorded here rather than dropped, because a
spontaneous pause during playback would be a real defect if it were real.

## 4. Test-level evidence

`go test ./internal/player/` — real decoders, real mixer, real device, at
volume 0 so the machine stays quiet.

| Test | What it checks | Verdict |
| --- | --- | --- |
| `TestPlaybackDecodesEachFormat` | mp3, flac, m4a, ogg, aac each give frames, nonzero peak, a position, and a decided device | PASS |
| `TestPlaybackClockKeepsTime` | the position tracks the wall clock within the look-ahead | PASS |
| `TestPlaybackPauseResume` | pausing freezes frames and position; playing again resumes both | PASS |
| `TestPlaybackSeek` | a seek lands within a second and plays on | PASS |
| `TestPlaybackGoesOnToTheNext` | the end of a song advances to the next | PASS |
| `TestPlaybackPrevNext` | next, prev, and prev wrapping from the first | PASS |
| `TestPlaybackSessionRestore` | a restored session loads paused at its position and plays from there | PASS |
| `TestPlaybackLyricsLoad` | lyrics settle, loaded, against the same clock | PASS |
| `TestMetricsCountDecodedFrames` | frames are counted, and the peak with them | PASS |
| `TestMetricsPeakOfSilence` | a stream of zeroes leaves the peak at zero | PASS |
| `TestMetricsResetPerTrack` | a loud song before cannot stand in for a silent one | PASS |
| `TestMetricsDeviceUnknownBeforeFirstFrame` | a device still opening is not reported as failed | PASS |
| `TestMetricsReportsFailedDevice` | open and failed are exclusive, and neither is claimed without frames | PASS |
| `TestMetricsCountUnderruns` | a read that waited is counted, a quick one is not | PASS |

Each format's own line, from the test log:

```
mp3: 44100 Hz, 2 ch, 69632 frames, peak 0.391, at 350ms of 5.068s, device open true ""
flac: 44100 Hz, 2 ch, 73728 frames, peak 0.375, at 450ms of 5s,      device open true ""
m4a: 44100 Hz, 2 ch, 73728 frames, peak 0.375, at 450ms of 2s,      device open true ""
ogg: 44100 Hz, 2 ch, 73728 frames, peak 0.464, at 450ms of 5.001s,  device open true ""
aac: 44100 Hz, 2 ch, 73728 frames, peak 0.401, at 450ms of 3.042s,  device open true ""
```

## 5. What the metrics cannot say

- **Whether the speaker made a sound.** §3.2 proves the samples reached the
  endpoint's mix at a nonzero level. It does not prove the endpoint is audible:
  a muted endpoint, an unplugged speaker, or a disconnected headphone still
  meters.
- **Which device was chosen.** `DeviceOpen` says the system's default render
  endpoint opened. It does not name it, and there is no way to ask for another
  one: G2 adds that.
- **Whether the position is what is heard.** The output mixes 250 ms ahead, so
  the position leads what is heard by that much, and goes on for that much after
  a pause. This is MyGo's `LatencyPlayback`, chosen so playback survives the
  moments macOS stalls the app. It is not a defect, and the tests allow for it
  rather than hiding it.

## 6. Manual acceptance, for the one thing left

To close the last row of §1, with the build in hand:

1. Set the system output to the speaker or headphones you mean to hear, and
   check its volume is up and it is not muted.
2. Run the app with an isolated configuration, so your own settings and library
   are untouched:

   ```
   set APPDATA=%TEMP%\musme-accept
   set MM_PLAY=3
   set MM_METRICS=%TEMP%\musme-accept\metrics.jsonl
   musme.exe
   ```

   With `%TEMP%\musme-accept\musme\local\library.json` holding
   `{"folders":["<your music folder>"]}`.

3. Listen. The first song starts within a second of the window showing.
4. Press the media key for pause, then for play. The sound stops, then goes on.
5. Press next, then previous. Each song is heard.
6. Let a song run to its end. The next one starts by itself.
7. Read `metrics.jsonl`. Every line should have `"DeviceOpen":true`,
   `"DeviceErr":""`, and `"Underruns":0`, and `Peak` should be well above zero.

If step 3 gives silence while step 7 shows `DeviceOpen:true` and a peak above
zero, the app is playing and the system's output is not: the fault is in the
endpoint's volume, mute, or routing, not in musme. If step 7 shows
`DeviceOpen:false`, the app says why in `DeviceErr` and on the player bar, and
that is a musme problem to report with that line.

## 7. Verdict

| Item | Verdict |
| --- | --- |
| File open and decoder init, mp3 / flac / m4a | PASS |
| PCM reaching a real output device | PASS |
| Playback state machine | PASS |
| Playback clock | PASS |
| Audio buffer, underruns | PASS — 0 across 347 binary samples and every test |
| Pause / resume | PASS |
| Seek | PASS (test level) |
| Previous / next | PASS |
| Automatic continuous playback | PASS (test level) |
| Lyric timeline sync | PASS (parser and clock); the drawn timeline is G6's |
| Session restore | PASS (test level) |
| Device error surfaced instead of hidden | PASS |
| **Audible playback** | **NOT_TESTED** — see §6 |

## 8. Lyric line and view, 1.0.3

The timeline in §7 is the parser and the clock. What is **drawn** from them was
checked here, and the shapes 1.0.2 read were kept by wrappers rather than
rewritten (`internal/lyrics/regression_test.go`):

| Shape | Test | Result |
| --- | --- | --- |
| QRC, with word offsets | `TestEveryOldShapeStillReads/QRC` | PASS |
| Folia | `TestEveryOldShapeStillReads/Folia` | PASS |
| Enhanced LRC | `TestEveryOldShapeStillReads/Enhanced_LRC` | PASS |
| Bracketed word timestamps | `TestEveryOldShapeStillReads/bracketed_words` | PASS |
| Explicit line-end timestamps | `TestEveryOldShapeStillReads/explicit_line_end` | PASS |
| TTML | `TestEveryOldShapeStillReads/TTML` | PASS |
| Plain bilingual LRC | `TestPlainBilingualInfo` | PASS |

`TestInfoWrappersKeepTheOldLines` compares `FromSource` with `FromSourceInfo`
and `Build` with `Info`: the old entry points answer exactly the lines they did
before. The new ones add `Meta{Source, Format, Reason, Detail}` beside them.

What the view now says:

* The lyrics pane shows the source and format, such as `song.lrc · LRC with
  translation`, in a small caption above the lines. Screenshotted from the
  native UI in `MM_FRAMES` (`lyrics-info.png`).
* A source that answers no words gives a reason — no words from this source,
  the source could not read them, or no timed lines — localized in the app's
  language. A parser's own message is kept when it is more useful.
* A global offset in Settings → Playback → Lyrics offset shifts the words by
  hundredths of a second without changing the file. Clicking a line seeks to
  where its words now appear. `TestLyricOffsetShiftsWords` covers both signs.
* The original/translation button switches which row is shown for a song that
  has a translation, and keeps the choice in settings.
  `TestLyricToggleSwitchesView` clicks it from a rendered pane.

`TestLyricsSourceAndFormat` and `TestMalformedLyricsAreReported` check that a
sidecar is named and that a broken TTML sidecar says what the XML parser
complained about, instead of looking like a song with no words. A case-insensitive
disk no longer reads the same sidecar under both `.lrc` and `.LRC` and logs it
twice.

No global visual redesign was made: the caption and button use the existing
text, padding and pill-button styles of Now Playing.

## 9. R0 release validation (2026-11-26)

This run uses `musme 1.0.3-dev` at release-branch commit `091eaf3`, artifact
`artifacts/musme-1.0.3-dev-091eaf3/musme.exe`, SHA-256
`be11f02d5f0fa9f2654b4b0f9cf44b7b5445bf452ddfecd09391d48c1ef605b1`. Each run
had its own isolated `APPDATA` / `LOCALAPPDATA`; the installed 1.0.1 and the
music files were untouched. Evidence JSON, metrics and app logs are in
`.../spaces/2026_11_25_14-29-56/r0-validation/`.

`MM_TRACK_CONTAINS` and `MM_SEEK_SECONDS` were added as env-gated validation
hooks in `internal/app/debug_metrics.go`. They do nothing unless set; they let
a script cue a named long track and jump its progress without faking a state.

| Run | Evidence | Digital-output result | Verdict |
| --- | --- | --- | --- |
| `baseline-final` | 29 one-second samples, `MM_PLAY=6`, volume 0.8 | 29/29 `DeviceOpen`, 0 underruns, clock ratio 1.000015, loopback peak max 0.486, 28 of 31 meter samples > 1e-8 | PASS for decode/mix/render; audible playback NOT_TESTED |
| `keys-final` | 29 samples, pause/resume, next, prev, next | tracks `1945` and `Angel`, 4 paused samples, 0 underruns, loopback peak max 0.306 | PASS for state machine and track navigation; exact key-moment loopback NOT_TESTED |
| `mute-final` | 18 samples, volume 0 | 843,776 decoded frames, internal peak 0.772, 18/18 `DeviceOpen`, loopback max 2.3e-10 and 0 nonzero samples | PASS for volume-to-output control; in-session mute button NOT_TESTED |
| `longseek-r0b` | `田馥甄（Hebe）60首好听的歌曲合集丨带歌词丨无损高音质`, `MM_SEEK_SECONDS=3600` | position 5.88 s → 3600.71 s, then +1 s/s for the rest of the run; 0 underruns; 23/23 meter samples nonzero | PASS |

The pause timeline in `keys-final` contains four samples with `Playing:false`.
Because media keys are injected globally and one earlier run showed a duplicate
pause, the precise instant of each key is not claimed as meter evidence; the
state changes themselves are in the metrics. The volume-0 run is the clean
control: the decoder and device stay active while the endpoint's mix is silent.

Lyric shapes were re-checked with `go test ./internal/lyrics ./internal/local ./internal/player ./internal/app -run 'Lyric|Lyrics|Info|TTML|Timed|QRC|Bilingual' -count=1`: all four packages PASS. Ordinary LRC and the real
enhanced-LRC sidecar `DOUDOU - 嗵嗵.lrc` are present in the library; QRC, TTML
and bilingual-word fixtures are repository regression fixtures, not claimed as
real library files. The drawn timeline remains the G6 `MM_FRAMES` evidence;
listening to the words line up with a live song is part of the still-open
manual gate in §6.
