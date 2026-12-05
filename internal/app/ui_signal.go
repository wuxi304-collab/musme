package app

import (
	"fmt"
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
	name, label, value string
	warn               bool
}

func (f signalField) title() string {
	if f.label != "" {
		return f.label
	}
	return f.name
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
	format := known(m.Format)
	if format == unknown && st != nil {
		format = known(st.Type)
	}
	if format != unknown {
		format = strings.ToUpper(format)
	}
	bitrate := unknown
	if st != nil && st.BitRate > 0 {
		bitrate = fmt.Sprintf("%d kb/s", st.BitRate)
	}
	channels := unknown
	if !remote && m.DecodedFrames > 0 && m.Channels > 0 {
		channels = Tf("%d channels", m.Channels)
	}
	sampleRate := unknown
	if !remote && m.DecodedFrames > 0 && m.DeviceFormat.Rate > 0 {
		sampleRate = signalRate(m.DeviceFormat.Rate)
	}
	device := unknown
	if !remote && m.DecodedFrames > 0 {
		device = known(m.DeviceName)
	}
	issue := unknown
	warn := false
	if !remote && (m.DecodedFrames > 0 || m.DeviceErr != "") {
		issue = T("None")
		if m.DeviceErr != "" {
			issue, warn = T("Playback needs attention"), true
		} else if m.Underruns > 0 {
			issue, warn = T("Playback was interrupted"), true
		}
	}
	return []signalField{
		{name: T("Status"), value: status},
		{name: T("Track"), value: known(m.Track)},
		{name: T("Source"), value: known(source)},
		{name: T("Source container"), label: T("Format"), value: format},
		{name: T("Declared quality"), label: T("Quality"), value: qualityLabel(st)},
		{name: T("Declared bitrate"), label: T("Bitrate"), value: bitrate},
		{name: T("Decoded PCM"), label: T("Channels"), value: channels},
		{name: T("Negotiated format"), label: T("Output sample rate"), value: sampleRate},
		{name: T("Device"), label: T("Output device"), value: device},
		{name: T("Output error"), label: T("Issue"), value: issue, warn: warn},
	}
}

func findSignalField(rows []signalField, name string) signalField {
	for _, row := range rows {
		if row.name == name {
			return row
		}
	}
	return signalField{name: name, value: T("Unknown")}
}

func signalRate(rate int) string {
	if rate >= 1000 {
		return strconv.FormatFloat(float64(rate)/1000, 'f', -1, 64) + " kHz"
	}
	return fmt.Sprintf("%d Hz", rate)
}

// signalMetric is one readout: the value leads, the small caption names it.
// A grid of these reads like an instrument panel, not a two-column form.
func (a *app) signalMetric(c *ui.Context, field signalField) {
	ink := a.pal.text
	if field.warn {
		ink = a.pal.warning
	} else if field.value == T("Unknown") {
		ink = a.pal.faint
	}
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
		ui.Text(c, field.value).FontSize(15).FontWeight(weightSemibold).FontFeatures("tnum").TextColor(ink).SingleLine()
		ui.Text(c, field.title()).FontSize(typeCaption - 1).FontWeight(weightMedium).TextColor(a.pal.muted).SingleLine()
	})
}

// signalDetail gives a long value, such as a track or a device name, its own
// line. The caption follows so a name that wraps never collides with it.
func (a *app) signalDetail(c *ui.Context, field signalField, size float32) {
	ink := a.pal.text
	if field.warn {
		ink = a.pal.warning
	} else if field.value == T("Unknown") {
		ink = a.pal.faint
	}
	ui.Column(c).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, field.value).FontSize(size).FontWeight(weightSemibold).TextColor(ink).SingleLine()
		ui.Text(c, field.title()).FontSize(typeCaption - 1).FontWeight(weightMedium).TextColor(a.pal.muted).SingleLine()
	})
}

func (a *app) signalPopover(c *ui.Context, anchor ui.Element, open *bool) {
	if !*open {
		return
	}
	w, h := c.Size()
	a.tickTimes(c)
	pop := popoverColors(a.pal.dark)
	tr := a.pl.Current()
	source, remote := a.library.name(), false
	if tr != nil {
		lib := a.trackLib(tr)
		source, remote = lib.name(), lib.src.Info().Playback == music.PlaybackRemote
	}
	rows := signalFields(a.pl.Metrics(), a.pl.Stream(), source, remote)
	field := func(name string) signalField { return findSignalField(rows, name) }
	status := field(T("Status")).value
	statusInk := a.pal.muted
	if status == T("Playing") {
		statusInk = a.pal.success
	}

	ui.PopoverBase(c.Key("signal-popover"), anchor, open, func(panel ui.Element) {
		at, self := ui.AnchorTop, ui.AnchorBottom
		room := anchor.LayoutBounds().Y - 24
		if b := anchor.LayoutBounds(); b.Y < h*0.6 {
			at, self = ui.AnchorEnd, ui.AnchorStart
			room = h - b.Y - 24
		}
		fieldsHeight := min(320, max(120, room-200))
		panel.AttachTo(anchor, at, self).Margin(0, 0, 8, 0).Width(min(456, w-24)).MaxHeight(room).
			Padding(20).Radius(radiusHero).Background(pop.fill).Border(0.5, pop.edge).Shadow(0, 12, 36, -8, ui.RGBA(0, 0, 0, 0.24)).
			Label(T("Playback Details"))

		// The source and the close target stay fixed above the scrolled
		// readouts; the title carries the hierarchy the old 15 px row lacked.
		ui.Row(c).AlignItems(ui.Center).Gap(space3).Children(func() {
			ui.Box(c).Size(30, 30).Radius(radiusControl).Background(a.pal.accent.Alpha(0.12)).Children(func() {
				ui.Icon(c, iconWave).Size(17, 17).TextColor(a.pal.accent)
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, T("Playback Details")).FontSize(typeSection).FontWeight(weightBold).LetterSpacing(-0.3)
				ui.Text(c, source).FontSize(typeCaption).TextColor(a.pal.muted).SingleLine()
			})
			close := iconButton(c.Key("close"), iconX, 15, a.pal.muted, T("Close"))
			if close.Clicked() {
				*open = false
			}
		})
		ui.Box(c).Height(1).Margin(space4, 0, 0, 0).Background(a.pal.hairline)

		ui.Column(c).Gap(space3).Padding(space4, 0, space4, 0).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, T("Status")).FontSize(typeCaption - 1).FontWeight(weightMedium).TextColor(a.pal.muted).SingleLine()
				ui.Row(c).AlignItems(ui.Center).Gap(space2).Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(statusInk)
					ui.Text(c, status).FontSize(typeCaption).FontWeight(weightSemibold).TextColor(statusInk)
				})
			})
			a.signalDetail(c, field(T("Track")), 18)
		})
		ui.Box(c).Height(1).Background(a.pal.hairline)

		ui.Box(c.Key("signal-fields-viewport")).Height(fieldsHeight).MaxHeight(fieldsHeight).Shrink(0).ClipY().Children(func() {
			ui.Column(c).Gap(space4).Padding(space4, 0, 0, 0).Children(func() {
				ui.Column(c).Gap(space3).Children(func() {
					ui.Text(c, T("Signal")).FontSize(typeMicro).FontWeight(weightBold).LetterSpacing(0.8).TextColor(a.pal.faint)
					ui.Row(c).Gap(space4).Children(func() {
						a.signalMetric(c, field(T("Source container")))
						a.signalMetric(c, field(T("Declared quality")))
					})
					ui.Row(c).Gap(space4).Children(func() {
						a.signalMetric(c, field(T("Declared bitrate")))
						a.signalMetric(c, field(T("Decoded PCM")))
					})
					ui.Row(c).Gap(space4).Children(func() {
						a.signalMetric(c, field(T("Negotiated format")))
					})
				})
				ui.Box(c).Height(1).Background(a.pal.hairline)
				ui.Column(c).Gap(space3).Children(func() {
					ui.Text(c, T("Output")).FontSize(typeMicro).FontWeight(weightBold).LetterSpacing(0.8).TextColor(a.pal.faint)
					a.signalDetail(c, field(T("Device")), 14)
					a.signalDetail(c, field(T("Output error")), 14)
				})
			}).Label(T("Playback information"))
		})
		ui.Box(c).Height(1).Background(a.pal.hairline)

		ui.Row(c.Key("signal-footer")).Justify(ui.End).Padding(space3, 0, 0, 0).Children(func() {
			button := ui.ButtonBase(c.Key("signal-output-settings")).Height(minHitTarget).PaddingX(space4).Gap(space2).
				Radius(radiusControl).AlignItems(ui.Center).TextColor(a.pal.accent).Border(1, a.pal.accent.Alpha(0.42))
			fill := pop.fill
			if button.Hovered() {
				fill = a.pal.hover
			}
			button.Background(button.AnimateColor("signal-action", fill, motionHover))
			button.Children(func() {
				ui.Icon(c, iconVolume).Size(15, 15)
				ui.Text(c, T("Output Settings")).FontSize(typeBody).FontWeight(weightSemibold)
			})
			if button.Clicked() {
				*open = false
				a.settingsPage = "playback"
				a.openSettings()
			}
		})
	})
}
