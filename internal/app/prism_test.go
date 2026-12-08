package app

import (
	"image"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/lyrics"
	"musme/internal/music"
	"musme/internal/player"
)

// A sudden low-frequency rise launches one beat; steady loud bass does not
// retrigger every frame, and pause lets the envelope settle.
func TestPrismBeatFollowsBassTransient(t *testing.T) {
	var st prismState
	now := time.Unix(100, 0)
	var levels [player.Bands]float32
	st.step(now, true, levels, true)
	for i := range 30 {
		levels[i%6] = 0.12
	}
	for range 20 {
		now = now.Add(33 * time.Millisecond)
		st.step(now, true, levels, true)
	}
	if st.beat > 0.01 {
		t.Fatalf("steady low bass triggered a beat: %v", st.beat)
	}
	for i := range 6 {
		levels[i] = 0.82
	}
	now = now.Add(33 * time.Millisecond)
	st.step(now, true, levels, true)
	if st.beat <= 0.2 {
		t.Fatalf("bass transient produced beat %v, want a visible pulse", st.beat)
	}
	beat := st.beat
	for range 10 {
		now = now.Add(33 * time.Millisecond)
		st.step(now, true, levels, true)
	}
	if st.beat >= beat {
		t.Fatalf("beat envelope did not decay: %v to %v", beat, st.beat)
	}
	for range 60 {
		now = now.Add(33 * time.Millisecond)
		st.step(now, false, levels, false)
	}
	if st.beat > 0.001 || st.level.group(0, 6) > 0.001 {
		t.Fatalf("pause left beat=%v bass=%v", st.beat, st.level.group(0, 6))
	}
}

// Prism is selectable from real view state and its lyrics remain exposed above
// the full-window visual layer.
func TestPrismShowsLyricsAndUsesSpectrum(t *testing.T) {
	a, tt, _ := playingApp()
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaPrismID
	var levels [player.Bands]float32
	for i := range levels {
		levels[i] = 0.25 + float32(i%5)*0.1
	}
	a.prism.levels = &levels
	a.pl.Seek(13 * time.Second)
	settled(tt)
	if !tt.HasText("一二三四五六") {
		t.Fatalf("Prism hid the current lyric: %q", tt.Texts())
	}
	if !tt.HasText("Stage Style") {
		t.Fatal("Prism hid the stage controls")
	}
	if got := selectedCinemaMode(a.settings.StageStyle).label; got != "Prism" {
		t.Fatalf("selected %q, want Prism", got)
	}
}

// The shader source is compiled once at package initialization through this
// call; a syntax/uniform regression must fail even in headless tests.
func TestPrismShaderCompiles(t *testing.T) {
	if prismShader() == nil {
		t.Fatal("Prism shader did not compile")
	}
}

// Prism's stars follow its own clock, not the wall clock: two frames of the
// same spectrum at the same playback position draw the same pixels.
func TestPrismFrameIsDeterministic(t *testing.T) {
	render := func(advance time.Duration) *image.RGBA {
		a := newTestApp()
		a.settings.StageStyle = cinemaPrismID
		var levels [player.Bands]float32
		for i := range levels {
			levels[i] = 0.3 + 0.4*float32(i%5)/4
		}
		a.prism.levels = &levels
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(black).Children(func() {
				a.prismScene(c, ui.Box(c).Grow(1), nil, white)
			})
		}, 800, 600)
		tt.SetDark(true)
		tt.Advance(advance)
		tt.Frame()
		return tt.Image()
	}
	// Different wall clocks but the same first analysis step; a wall-clock
	// twinkle used to make these frames differ.
	first, second := render(3*time.Second), render(4*time.Second)
	n := 0
	for i := range first.Pix {
		if first.Pix[i] != second.Pix[i] {
			n++
		}
	}
	// A single antialiased edge can differ by one value between two tester
	// clocks; a wall-clock twinkle changes hundreds of bytes.
	if n > 16 {
		t.Fatalf("the same Prism frame drew different stars: %d bytes differ", n)
	}
}

// Reduced motion keeps the Prism composition but asks for no animation frames.
func TestPrismReducedMotionStops(t *testing.T) {
	a, tt, _ := playingApp()
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaPrismID
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("Prism asks for frames under reduced motion")
	}
}

func TestPrismSpectrumInterpolation(t *testing.T) {
	var st barState
	st.h[0], st.h[1] = 0.2, 0.8
	if got := spectralLevel(&st, 0); got != 0.2 {
		t.Fatalf("first band = %v", got)
	}
	at := float32(1) / player.Bands
	if got := spectralLevel(&st, at/2); got < 0.45 || got > 0.55 {
		t.Fatalf("midpoint = %v, want about 0.5", got)
	}
}

// Prism keeps long lines inside the stage at compact and wide widths.
func TestPrismLongLineFits(t *testing.T) {
	line := lyrics.Line{At: 0, End: 8 * time.Second, Text: "And everyone stops to look at what the changing sky has quietly revealed"}
	for _, width := range []int{880, 1280, 1920} {
		a := newTestApp()
		a.settings.StageStyle = cinemaPrismID
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(black).Children(func() {
				a.stageLine(c, &line, "", 4500*time.Millisecond, min(64, max(36, float32(width)*0.045)), float32(width), 600, 1, white)
			})
		}, width, 600)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Frame()
		left, right := float32(width), float32(0)
		for _, info := range tt.AccessAll() {
			if info.Role != ui.RoleText || info.Name == "" || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
				continue
			}
			left = min(left, info.Bounds.X)
			right = max(right, info.Bounds.X+info.Bounds.W)
		}
		if left < -0.5 || right > float32(width)+0.5 {
			t.Errorf("%d: long Prism line extends outside: [%g, %g]", width, left, right)
		}
	}
}

// With MM_FRAMES set, saves Prism with a deterministic lively spectrum.
func TestPrismFrame(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	a := newTestApp()
	a.settings.StageStyle = cinemaPrismID
	a.pl.Cue([]music.Track{coveredSong(a)})
	a.pl.Hold(14600 * time.Millisecond)
	a.pl.SetLyrics(lyrics.FromSource(&music.Lyrics{Lines: []music.LyricLine{
		{Start: 13010, End: 17790, Translation: "I never show weakness first", Words: []music.LyricWord{
			{Start: 13010, End: 13670, Text: "从"}, {Start: 13670, End: 14340, Text: "不 "},
			{Start: 14370, End: 14850, Text: "主"}, {Start: 14850, End: 15460, Text: "动 "},
			{Start: 15490, End: 15820, Text: "示"}, {Start: 15820, End: 16890, Text: "弱"},
		}},
	}}))
	a.nowPlaying, a.npPane = true, paneStage
	var levels [player.Bands]float32
	for i := range levels {
		levels[i] = 0.32 + 0.42*float32(math.Sin(float64(i)*0.55)*0.5+0.5)
	}
	levels[0], levels[1], levels[2] = 0.95, 0.82, 0.7
	a.prism.levels = &levels
	tt := ui.NewTester(a.view, 1440, 900)
	tt.SetDark(true)
	tt.Advance(time.Second)
	tt.Frame()
	a.prism.beat = 0.8
	tt.Frame()
	saveFrame(t, dir, "prism-live.png", tt.Image())
}
