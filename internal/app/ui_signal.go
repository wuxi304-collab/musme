package app

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"musme/internal/music"
	"musme/internal/player"
)

// qualityLabel names only what the source declared, never what a suffix suggests.
func qualityLabel(st *music.Stream) string {
	if st == nil {
		return T("Unknown")
	}
	switch strings.ToLower(st.Quality) {
	case "lossless":
		return T("Lossless")
	case "high":
		return T("High")
	case "standard":
		return T("Standard")
	default:
		return T("Unknown")
	}
}

type signalField struct {
	name, value string
	warn        bool
}

func signalFields(m player.Metrics, st *music.Stream, source string, remote bool) []signalField {
	unknown := T("Unknown")
	known := func(s string) string {
		if s == "" {
			return unknown
		}
		return s
	}
	status := T("Paused")
	switch {
	case m.Track == "":
		status = T("Not Playing")
	case m.Loading:
		status = T("Loading")
	case m.Playing:
		status = T("Playing")
	}
	container := known(m.Format)
	if container == unknown && st != nil {
		container = known(st.Type)
	}
	rows := []signalField{
		{T("Status"), status, false},
		{T("Track"), known(m.Track), false},
		{T("Source"), known(source), false},
		{T("Source container"), container, false},
		{T("Declared quality"), qualityLabel(st), false},
	}
	if st != nil && st.BitRate > 0 {
		rows = append(rows, signalField{T("Declared bitrate"), fmt.Sprintf("%d kb/s", st.BitRate), false})
	}
	pcm := unknown
	if !remote && m.DecodedFrames > 0 && m.SampleRate > 0 && m.Channels > 0 {
		pcm = fmt.Sprintf("%s · %d ch · float32", signalRate(m.SampleRate), m.Channels)
	}
	rows = append(rows, signalField{T("Decoded PCM"), pcm, false}, signalField{T("DSP / PEQ"), T("Not implemented"), true})

	resampling := unknown
	if !remote && m.DecodedFrames > 0 && m.SampleRate > 0 && m.DeviceFormat.Rate > 0 {
		switch {
		case m.SampleRate == m.DeviceFormat.Rate:
			resampling = T("None required")
		default:
			resampling = Tf("Endpoint conversion: %s → %s", signalRate(m.SampleRate), signalRate(m.DeviceFormat.Rate))
		}
	}
	api := unknown
	if remote && m.Track != "" {
		api = T("Remote source")
	} else if !remote && m.DecodedFrames > 0 {
		switch runtime.GOOS {
		case "windows":
			api = "WASAPI (shared mode)"
		case "darwin":
			api = "Audio Queue"
		}
	}
	negotiated := unknown
	if !remote && m.DecodedFrames > 0 && m.DeviceFormat.Rate > 0 {
		bits := ""
		if m.DeviceFormat.Bits > 0 {
			kind := T("integer")
			if m.DeviceFormat.Float {
				kind = T("float")
			}
			bits = fmt.Sprintf(" · %d-bit %s", m.DeviceFormat.Bits, kind)
		}
		negotiated = signalRate(m.DeviceFormat.Rate) + bits
		if m.DeviceFormat.Channels > 0 {
			negotiated += fmt.Sprintf(" · %d ch", m.DeviceFormat.Channels)
		}
	}
	device, selection := unknown, unknown
	if !remote && m.DecodedFrames > 0 {
		device = known(m.DeviceName)
		if m.DeviceName != "" {
			selection = T("System default")
			if m.DevicePinned {
				selection = T("Selected output")
			}
		}
	}
	frames, underruns, peak := unknown, unknown, unknown
	if !remote && m.DecodedFrames > 0 {
		frames = fmt.Sprintf("%d", m.DecodedFrames)
		underruns = fmt.Sprintf("%d", m.Underruns)
		if m.Peak > 0 {
			peak = fmt.Sprintf("%.1f%% · %.1f dBFS", m.Peak*100, 20*math.Log10(m.Peak))
		} else {
			peak = T("0% (measured silence)")
		}
	}
	outputErr := unknown
	if !remote && m.DecodedFrames > 0 {
		outputErr = T("None")
		if m.DeviceErr != "" {
			outputErr = m.DeviceErr
		}
	}
	rows = append(rows,
		signalField{T("Resampling"), resampling, false},
		signalField{T("Output API"), api, false},
		signalField{T("Negotiated format"), negotiated, false},
		signalField{T("Device"), device, false},
		signalField{T("Device selection"), selection, false},
		signalField{T("Exclusive mode"), T("Not supported"), true},
		signalField{T("Decoded frames"), frames, false},
		signalField{T("Underruns"), underruns, m.Underruns > 0},
		signalField{T("Measured peak"), peak, false},
		signalField{T("Output error"), outputErr, m.DeviceErr != ""},
	)
	return rows
}

func signalRate(rate int) string {
	if rate >= 1000 {
		return strconv.FormatFloat(float64(rate)/1000, 'f', -1, 64) + " kHz"
	}
	return fmt.Sprintf("%d Hz", rate)
}

func (a *app) signalButton(c *ui.Context) {
	b := iconButton(c.Key("signal"), iconWave, 16, a.pal.muted, T("Open Signal"))
	if b.Clicked() {
		a.homeSignalOpen, a.volumeOpen = false, false
		a.signalOpen = !a.signalOpen
	}
	a.signalPopover(c, b, &a.signalOpen)
}

func (a *app) signalPopover(c *ui.Context, anchor ui.Element, open *bool) {
	if !*open {
		return
	}
	w, h := c.Size()
	a.tickTimes(c)
	pop := popoverColors(a.pal.dark)
	ui.PopoverBase(c.Key("signal-popover"), anchor, open, func(panel ui.Element) {
		at, self := ui.AnchorTop, ui.AnchorBottom
		room := anchor.LayoutBounds().Y - 24
		if b := anchor.LayoutBounds(); b.Y < h*0.6 {
			at, self = ui.AnchorEnd, ui.AnchorStart
			room = h - b.Y - 24
		}
		fieldsHeight := min(500, max(64, room-220))
		panel.AttachTo(anchor, at, self).Margin(0, 0, 8, 0).Width(min(410, w-24)).MaxHeight(room).
			Padding(16).Radius(14).Background(pop.fill).Border(0.5, pop.edge).Shadow(0, 12, 36, -8, ui.RGBA(0, 0, 0, 0.24)).
			Gap(12).Label(T("musme Signal"))
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconWave).Size(18, 18).TextColor(a.pal.accent)
			ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
				ui.Text(c, T("musme Signal")).FontSize(15).FontWeight(700)
				ui.Text(c, T("Measured playback details")).FontSize(11).TextColor(a.pal.muted)
			})
			close := iconButton(c.Key("close"), iconX, 14, a.pal.muted, T("Close"))
			if close.Clicked() {
				*open = false
			}
		})
		tr := a.pl.Current()
		source, remote := a.library.name(), false
		if tr != nil {
			lib := a.trackLib(tr)
			source, remote = lib.name(), lib.src.Info().Playback == music.PlaybackRemote
		}
		rows := signalFields(a.pl.Metrics(), a.pl.Stream(), source, remote)
		ui.Box(c.Key("signal-fields-viewport")).Height(fieldsHeight).MaxHeight(fieldsHeight).Shrink(0).ClipY().Children(func() {
			ui.List(c.Key("signal-fields"), &a.signalList, len(rows), func(i int) {
				row := rows[i]
				color := a.pal.text
				if row.warn {
					color = a.pal.warning
				}
				ui.Row(c).MinHeight(28).Gap(16).AlignItems(ui.Center).Children(func() {
					ui.Text(c, row.name).FontSize(11.5).TextColor(a.pal.muted).Width(130).Shrink(0).SingleLine()
					ui.Text(c, row.value).FontSize(11.5).FontWeight(600).TextColor(color).Grow(1).Shrink(1).MinWidth(0).SingleLine().TextAlign(ui.End)
				})
			}).Height(fieldsHeight).MaxHeight(fieldsHeight).Label(T("Signal Fields"))
		})
		ui.Column(c.Key("signal-footer")).ZIndex(1).Gap(12).Padding(8, 0, 0, 0).Background(pop.fill).Children(func() {
			ui.Text(c, T("Source quality is declared by the source. Measurements describe this playback only.")).FontSize(10).TextColor(a.pal.muted).LineHeight(1.35)
			if pillButton(c.Key("signal-output-settings"), iconVolume, T("Output Settings"), a.pal.accent, a.pal.onAccent).Clicked() {
				*open = false
				a.settingsPage = "playback"
				a.openSettings()
			}
		})
	})
}
