package app

import (
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"musme/internal/music"
	"musme/internal/player"
)

// Prism is the flagship Cinema environment. A low-resolution GPU field carries
// nebula and aurora light; a native layer draws a precise circular spectrum,
// progress orbit and sparse stars. Both follow the song's real FFT bands.
const (
	prismFPS      = time.Second / 30
	prismBands    = 72
	prismMaxStars = 46
)

var prismSource = `package main

var Time float
var Bass float
var Mid float
var High float
var Depth vec3
var Aura vec3
var Ice vec3

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (3.0 - 2.0*f)
	a := hash(i)
	b := hash(i + vec2(1, 0))
	c := hash(i + vec2(0, 1))
	d := hash(i + vec2(1, 1))
	return mix(mix(a, b, u.x), mix(c, d, u.x), u.y)
}

func fbm(p vec2) float {
	v := 0.0
	a := 0.5
	for i := 0; i < 4; i++ {
		v += a * noise(p)
		p = p*2.07 + vec2(4.1, 7.3)
		a *= 0.5
	}
	return v
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	p := (pos - size*0.5) / size.y
	t := Time * 0.035

	q := vec2(sin(p.y*2.1+t*3.0), cos(p.x*1.8-t*2.4))
	cloud := fbm(p*1.6 + 0.38*q + vec2(-t*0.7, t*0.25))
	veil := smoothstep(0.28, 0.82, cloud)

	r := length(p * vec2(0.92, 1.08))
	halo := exp(-r*2.7) * (0.32 + 0.18*Bass)
	orbit := exp(-abs(r-0.34)*18.0) * (0.08 + 0.12*Mid)
	aurora := exp(-abs(p.y+0.12*sin(p.x*5.0+t*8.0))*10.0) * smoothstep(0.1, 0.8, abs(p.x)) * (0.08 + 0.1*High)

	col := Depth * (0.55 + 0.25*cloud)
	col += Aura * (veil*0.20 + halo)
	col += Ice * (orbit + aurora)
	col *= 0.72 + 0.28*smoothstep(0.95, 0.2, length(uv-vec2(0.5, 0.46)))
	// Keep the words legible: a quiet central field, deeper at the controls.
	center := exp(-length((uv-vec2(0.5, 0.44))*vec2(1.25, 1.0))*4.2)
	col = mix(col, Depth*0.42, center*0.48)
	foot := smoothstep(0.72, 1.0, uv.y)
	col *= 1.0 - foot*0.48
	return vec4(col, 1)
}
`

var prismShader = sync.OnceValue(func() *shader.Shader { return shader.MustCompile(prismSource) })

type prismStar struct {
	angle, radius, size, phase, speed float32
}

type prismState struct {
	level    barState
	drift    float64
	speed    float64
	last     time.Time
	levels   *[player.Bands]float32 // tests only; nil reads the player
	stars    [prismMaxStars]prismStar
	seeded   bool
	appeared time.Time
	beat     float32
	peak     float32
	lastBeat time.Time
}

func (a *app) prismActive() bool {
	return a.nowPlaying && a.npPane == paneStage && selectedCinemaMode(a.settings.StageStyle).id == cinemaPrismID
}

func (a *app) prismScene(c *ui.Context, box ui.Element, tr *music.Track, accent ui.Color) {
	state := &a.prism
	now := c.Now()
	if !state.seeded {
		r := rand.New(rand.NewSource(7304))
		for i := range state.stars {
			state.stars[i] = prismStar{
				angle:  r.Float32() * 2 * math.Pi,
				radius: 0.38 + r.Float32()*0.58,
				size:   0.65 + r.Float32()*1.35,
				phase:  r.Float32() * 2 * math.Pi,
				speed:  0.35 + r.Float32()*0.9,
			}
		}
		state.seeded = true
		state.appeared = now
	}
	still := a.reducedMotion(c)
	playing := a.pl.Playing() && !still
	lv, live := a.pl.Levels()
	if state.levels != nil {
		lv, live = *state.levels, true
	}
	state.step(now, playing, lv, live && !still)
	energy := state.level.group(0, player.Bands)
	bass := state.level.group(0, 6)
	mid := state.level.group(6, 15)
	high := state.level.group(15, player.Bands)

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		// The shader is deliberately low resolution; the spectrum and text
		// remain native resolution above it.
		if p.Accelerated() {
			prismShader().Draw(p, r, shader.Options{Uniforms: map[string]any{
				"Time": state.drift, "Bass": bass, "Mid": mid, "High": high,
				"Depth": prismDeep(accent), "Aura": accent.Mix(ui.Hex("#7664FF"), 0.55),
				"Ice": ui.Hex("#8FD8FF"),
			}})
		} else {
			drawBackdrop(p, r, nil, accent)
			// The shader carves a dark field behind the words. The native
			// path must do the same: a headless Preview and a low-end
			// machine should not lose legibility when the GPU is absent.
			p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.44}, Radius: min(r.W, r.H) * 0.62, Stops: []ui.GradientStop{
				{Color: prismDeep(accent).Alpha(0.58), At: 0},
				{Color: ui.Transparent, At: 1},
			}}, 0)
		}
		// Native fallback and the shader both get a visible colored bloom;
		// headless software rendering cannot exercise the GPU shader path.
		p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.44}, Radius: min(r.W, r.H) * 0.72, Stops: []ui.GradientStop{
			{Color: accent.Alpha(0.15 + bass*0.10), At: 0},
			{Color: accent.Mix(ui.Hex("#6654D9"), 0.5).Alpha(0.08 + mid*0.05), At: 0.42},
			{Color: ui.Transparent, At: 1},
		}}, 0)
		drawPrismAurora(p, r, state, accent)
		drawPrismOrbit(p, r, state, accent, a.pl, still)
	})
	if !still && (playing || energy > 0.003 || now.Sub(state.appeared) < 700*time.Millisecond) {
		c.After(prismFPS)
	}
}

func (s *prismState) step(now time.Time, playing bool, levels [player.Bands]float32, live bool) {
	dt := now.Sub(s.last).Seconds()
	if s.last.IsZero() || dt > 0.2 {
		dt = 1.0 / 30
	}
	s.last = now
	to := 0.0
	if playing {
		to = 1
	}
	s.speed += (to - s.speed) * min(1, 3*dt)
	if math.Abs(to-s.speed) < 0.004 {
		s.speed = to
	}
	s.drift += s.speed * dt
	s.level.step(now, levels, live)
	s.beat *= float32(math.Exp(-3.2 * dt))
	if !playing {
		s.peak *= float32(math.Exp(-2 * dt))
		return
	}
	bass := s.level.group(0, 6)
	earlierPeak := s.peak * float32(math.Exp(-0.8*dt))
	if bass > 0.24 && bass > earlierPeak*1.16 && now.Sub(s.lastBeat) > 220*time.Millisecond {
		s.beat = clamp01((bass - 0.18) / 0.5)
		s.lastBeat = now
	}
	s.peak = max(bass, earlierPeak)
}

func drawPrismAurora(p *ui.Painter, r ui.Rect, state *prismState, accent ui.Color) {
	mid := state.level.group(6, 15)
	for band := range 3 {
		points := make([][2]float32, 42)
		for i := range points {
			t := float32(i) / 41
			x := r.W * (0.08 + 0.84*t)
			wave := float32(math.Sin(float64(t*7.5) + state.drift*0.10 + float64(band)*1.7))
			wave2 := float32(math.Cos(float64(t*3.2) - state.drift*0.07 + float64(band)))
			y := r.H * (0.22 + float32(band)*0.075 + 0.055*wave + 0.025*wave2)
			points[i] = [2]float32{x, y}
		}
		col := []ui.Color{ui.Hex("#6C8CFF"), ui.Hex("#9A6CFF"), ui.Hex("#63D8E8")}[band]
		p.StrokePolyline(points, 26+float32(band)*12, col.Alpha(0.010+0.012*mid))
		p.StrokePolyline(points, 1.1, col.Alpha(0.10+0.10*mid))
	}
}

func drawPrismOrbit(p *ui.Painter, r ui.Rect, state *prismState, accent ui.Color, pl *player.Player, still bool) {
	w, h := r.W, r.H
	cx, cy := w/2, h*0.445
	base := min(w*0.24, h*0.25)
	bass := state.level.group(0, 6)
	mid := state.level.group(6, 15)
	pulse := 1 + bass*0.025
	radius := base * pulse

	// A bass hit launches two faint waves beyond the spectrum. Their expansion
	// is driven by the same decaying beat envelope as the central bloom.
	if state.beat > 0.01 {
		for i := range 2 {
			rr := radius * (1.20 + float32(i)*0.20 + (1-state.beat)*0.16)
			p.Stroke(ui.Rect{X: cx - rr, Y: cy - rr, W: rr * 2, H: rr * 2},
				accent.Mix(ui.Hex("#8FD8FF"), 0.5).Alpha(state.beat*(0.10-float32(i)*0.035)), rr, 1.1)
		}
	}

	// Wide, quiet rings establish depth without enclosing the lyrics in a
	// bright progress-wheel.
	for i := range 3 {
		rr := radius * (1.18 + float32(i)*0.15)
		p.Stroke(ui.Rect{X: cx - rr, Y: cy - rr, W: rr * 2, H: rr * 2},
			accent.Alpha(0.055-float32(i)*0.012), rr, 0.7)
	}

	// 72 radial blades: neighboring FFT bands are interpolated into the
	// circle, with rounded caps and a cool-to-warm spectral gradient.
	for i := range prismBands {
		at := float32(i) / prismBands
		f := spectralLevel(&state.level, at)
		angle := at*2*math.Pi - math.Pi/2 + float32(state.drift)*0.025
		sin, cos := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
		inner := radius * 1.08
		length := radius * (0.055 + 0.34*f*f)
		if i%6 == 0 {
			length += radius * 0.035 * mid
		}
		x0, y0 := cx+cos*inner, cy+sin*inner
		x1, y1 := cx+cos*(inner+length), cy+sin*(inner+length)
		col := prismSpectrumColor(accent, at).Alpha(0.30 + 0.65*f)
		if f > 0.55 {
			p.Line(x0, y0, x1, y1, 5.5, col.Alpha(0.055*f))
		}
		p.Line(x0, y0, x1, y1, 1.15+1.2*f, col)
	}

	// The progress orbit is incomplete, like a fine instrument scale rather
	// than a second transport control. Seeking still uses the bottom bar.
	duration := pl.Duration()
	progress := float32(0)
	if duration > 0 {
		progress = clamp01(float32(pl.Position()) / float32(duration))
	}
	progressRadius := radius * 1.015
	drawArc(p, cx, cy, progressRadius, -math.Pi/2, -math.Pi/2+2*math.Pi*progress, 1.8, accent.Mix(white, 0.55).Alpha(0.64))
	// A short comet of light continually circles the spectral instrument.
	if !still {
		head := -math.Pi/2 + float32(state.drift)*0.12
		for i := range 14 {
			tail := head - float32(i)*0.018
			a := 0.34 * (1 - float32(i)/14)
			p.Line(cx+cos32(tail)*progressRadius, cy+sin32(tail)*progressRadius,
				cx+cos32(tail+0.025)*progressRadius, cy+sin32(tail+0.025)*progressRadius,
				1.5, ui.Hex("#A9E8FF").Alpha(a))
		}
	}
	if progress > 0 {
		angle := -math.Pi/2 + 2*math.Pi*progress
		x, y := cx+cos32(angle)*progressRadius, cy+sin32(angle)*progressRadius
		p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, white.Alpha(0.9), 2.5)
	}

	if !still {
		for _, star := range state.stars {
			angle := star.angle + float32(state.drift)*0.006
			rr := radius * star.radius * 1.65
			x, y := cx+cos32(angle)*rr, cy+sin32(angle)*rr
			if x < 24 || x > w-24 || y < 70 || y > h-150 {
				continue
			}
			// The drift is Prism's own clock: it stops when the music stops and
			// it is the same for two frames at the same playback position.
			// A wall clock here made saved frames differ run to run.
			twinkle := 0.35 + 0.65*float32(math.Sin(float64(state.drift)*float64(star.speed)+float64(star.phase)))
			p.Fill(ui.Rect{X: x, Y: y, W: star.size, H: star.size}, white.Alpha(0.10+0.28*twinkle), star.size/2)
		}
	}
}

// prismAmbient updates the shared low-frequency pulse for the other Cinema
// modes. It is deliberately cheap and asks for no frames of its own; their
// existing animations or the next playback frame reveal it.
func (a *app) prismAmbient(c *ui.Context, playing bool) float32 {
	// Prism steps its own state from the full scene; stepping it here too
	// would advance the beat envelope twice in one frame.
	if selectedCinemaMode(a.settings.StageStyle).id == cinemaPrismID {
		return 0
	}
	state := &a.prism
	now := c.Now()
	lv, live := a.pl.Levels()
	state.step(now, playing && !a.reducedMotion(c), lv, live && !a.reducedMotion(c))
	return state.beat
}

func drawPrismAmbient(p *ui.Painter, r ui.Rect, beat float32, accent ui.Color) {
	if beat <= 0.005 {
		return
	}
	p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.46}, Radius: min(r.W, r.H) * 0.75, Stops: []ui.GradientStop{
		{Color: accent.Alpha(beat * 0.035), At: 0.25},
		{Color: accent.Mix(ui.Hex("#7664FF"), 0.5).Alpha(beat * 0.05), At: 0.72},
		{Color: ui.Transparent, At: 1},
	}}, 0)
}

func spectralLevel(st *barState, at float32) float32 {
	x := clamp01(at) * player.Bands
	i := min(player.Bands-1, int(x))
	j := min(player.Bands-1, i+1)
	k := x - float32(i)
	return st.h[i]*(1-k) + st.h[j]*k
}

func prismSpectrumColor(accent ui.Color, at float32) ui.Color {
	cool := ui.Hex("#78D9FF")
	violet := ui.Hex("#9B7BFF")
	switch {
	case at < 0.38:
		return accent.Mix(white, 0.25)
	case at < 0.72:
		return accent.Mix(violet, (at-0.38)/0.34)
	default:
		return violet.Mix(cool, (at-0.72)/0.28)
	}
}

func prismDeep(accent ui.Color) ui.Color {
	h, s, _ := hsv(float64(accent.R)/255, float64(accent.G)/255, float64(accent.B)/255)
	return hsvColor(h, min(0.72, max(0.42, s)), 0.105)
}

func drawArc(p *ui.Painter, cx, cy, r, from, to, width float32, color ui.Color) {
	steps := max(8, int(abs32(to-from)*r/7))
	var lx, ly float32
	for i := range steps + 1 {
		a := lerp(from, to, float32(i)/float32(steps))
		x, y := cx+cos32(a)*r, cy+sin32(a)*r
		if i > 0 {
			p.Line(lx, ly, x, y, width, color)
		}
		lx, ly = x, y
	}
}

func cos32(v float32) float32 { return float32(math.Cos(float64(v))) }
func sin32(v float32) float32 { return float32(math.Sin(float64(v))) }
