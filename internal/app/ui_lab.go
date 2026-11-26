package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (a *app) labRows(c *ui.Context, row settingsRow, block settingsBlock) {
	s := &a.settings
	row(T("Energy Saver"), T("Pause fog, smoke, sparks and cover morphs. Playback and seeking keep working."), func() {
		if ui.Switch(c.Key("low-power"), &s.LowPower).Label(T("Energy Saver")).Changed() {
			a.changed()
		}
	})
	row(T("Pulse"), T("Light trails follow the real progress and measured levels. Uses a little more power."), func() {
		if ui.Switch(c.Key("smoke"), &s.Smoke).Label(T("Smoke on the Progress Bar")).Disabled(s.LowPower).Changed() {
			a.changed()
		}
	})
	row(T("Flow"), T("Now Playing grows from the player bar cover and returns to it."), func() {
		if ui.Switch(c.Key("grow-from-cover"), &s.GrowFromCover).Label(T("Grow From the Cover")).Disabled(s.LowPower).Changed() {
			a.changed()
		}
	})
	row(T("Background Response"), T("Fog moves with measured bass while music plays. Uses more power."), func() {
		if ui.Switch(c.Key("fog"), &s.Fog).Label(T("Fog Backdrop")).Disabled(s.LowPower).Changed() {
			a.changed()
		}
	})
	row(T("Stage Sparks"), T("Short sparks mark sung words. They stop while paused or in Energy Saver."), func() {
		if ui.Switch(c.Key("stage-sparks"), &s.StageSparks).Label(T("Stage Sparks")).Disabled(s.LowPower).Changed() {
			a.changed()
		}
	})
	row(T("Lyrics Size"), T("Reading size for timed lyrics and the stage."), func() {
		labels := []string{T("Small"), T("Medium"), T("Large")}
		sizes := []int{24, 30, 38}
		at := 1
		for i, size := range sizes {
			if lyricsReadingSize(s.LyricsSize) == size {
				at = i
			}
		}
		if i, ok := choice(c, "lyrics-size", T("Lyrics Size"), labels, at); ok {
			s.LyricsSize = sizes[i]
			a.changed()
		}
	})
	row(T("Lyrics Alignment"), T("Automatic keeps each stage style's composition; left and center override it."), func() {
		aligns := []string{"", "start", "center"}
		labels := []string{T("Automatic"), T("Left"), T("Center")}
		at := 0
		for i, align := range aligns {
			if s.LyricsAlign == align {
				at = i
			}
		}
		if i, ok := choice(c, "lyrics-align", T("Lyrics Alignment"), labels, at); ok {
			s.LyricsAlign = aligns[i]
			a.changed()
		}
	})
	row(T("Translation Only"), T("Show the translation in place of the original when a song has one."), func() {
		if ui.Switch(c.Key("translation-only"), &s.LyricsTranslationOnly).Label(T("Translation Only")).Changed() {
			a.changed()
		}
	})
	if block != nil {
		block(T("Lab preview and experimental defaults"), func() {})
	}
}

func (a *app) labSettings(c *ui.Context, p palette) {
	ui.Column(c.Key("lab")).Radius(12).Background(p.bg).Border(1, p.hairline).Padding(16).Gap(16).Children(func() {
		ui.Text(c, T("musme Lab")).FontSize(17).FontWeight(700)
		ui.Text(c, T("Visual experiments only. Security, stable IDs and update checks are not feature flags.")).FontSize(12).TextColor(p.muted).LineHeight(1.4)
		controls := func() {
			ui.Column(c).Width(310).Shrink(0).Gap(0).Children(func() {
				a.labRows(c, func(label, desc string, control func()) {
					settingsRowView(c, p, label, desc, control)
				}, nil)
			})
		}
		preview := func() {
			ui.Column(c).Width(320).Shrink(0).Gap(10).Children(func() {
				a.labPreview(c, p)
				if ui.Button(c.Key("reset-lab"), T("Restore Lab Defaults")).Clicked() {
					resetLabSettings(&a.settings)
					a.changed()
				}
			})
		}
		w, _ := c.Size()
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Stretch).Children(func() {
			if w < 820 {
				preview()
				controls()
				return
			}
			controls()
			preview()
		})
	})
}

func (a *app) labPreview(c *ui.Context, p palette) {
	ui.Column(c.Key("lab-preview")).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, T("Demo Preview")).FontSize(12).FontWeight(700).TextColor(p.muted)
			ui.Spacer(c)
			ui.Text(c, T("Demo")).FontSize(10).FontWeight(700).TextColor(p.accent)
		})
		box := ui.Box(c.Key("demo-player")).Height(236).Radius(16).Padding(18).Gap(14).
			Background(ui.Hex("#171819")).Border(1, ui.Hex("#3B3C3E"))
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, ui.LinearGradient{Angle: 135, Oklab: true, Stops: []ui.GradientStop{
				{At: 0, Color: ui.Hex("#27313D")}, {At: 1, Color: ui.Hex("#111214")},
			}}, 16)
		})
		box.Children(func() {
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				radius := float32(8)
				if a.settings.GrowFromCover && !a.reducedMotion(c) {
					radius = 18
				}
				ui.Box(c).Size(62, 62).Radius(radius).Background(ui.Hex("#A05C32")).Children(func() {
					ui.Icon(c, iconNote).Size(24, 24).TextColor(white.Alpha(0.8))
				})
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, "Polar Night").FontSize(14).FontWeight(700).TextColor(white)
					ui.Text(c, "The Polar Lights").FontSize(11).TextColor(white.Alpha(0.55))
				})
				ui.Box(c).Size(28, 28).Radius(14).Background(ui.Hex("#D5A072")).Center().Children(func() {
					ui.Icon(c, iconPlay).Size(12, 12).TextColor(ui.Hex("#211A15"))
				})
			})
			progress := ui.Box(c).Height(4).Radius(2).Background(white.Alpha(0.15))
			progress.Children(func() {
				ui.Box(c).WidthPercent(38).Height(4).Radius(2).Background(ui.Hex("#D5A072"))
				if a.smokeEnabled(c) {
					for i := range 3 {
						wisp := ui.Box(c.Key(fmt.Sprintf("smoke-demo-%d", i))).Absolute().Left(31 + float32(i)*7).Top(-5 - float32(i)*2)
						wisp.Size(8+float32(i)*2, 8+float32(i)*2).Radius(999).Background(white.Alpha(0.12 - float32(i)*0.025))
					}
				}
			})
			lyricsBox := ui.Box(c.Key("demo-lyrics")).Grow(1).Basis(0).MinHeight(74)
			if a.settings.LyricsAlign == "center" {
				lyricsBox.AlignItems(ui.Center)
			} else {
				lyricsBox.AlignItems(ui.Start)
			}
			lyricsBox.Children(func() {
				text := "The sky goes green at the edges"
				if a.settings.LyricsTranslationOnly {
					text = T("Translated lyric preview")
				}
				ui.Text(c, text).FontSize(float32(lyricsReadingSize(a.settings.LyricsSize)) * 0.62).FontWeight(800).TextColor(white).MaxLines(2)
			})
			if a.settings.Fog && a.fogEnabled(c) {
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(16).Background(ui.Hex("#D5A072").Alpha(0.1))
			}
		})
		ui.Text(c, T("Demo data only. Nothing is sent to the audio engine.")).FontSize(10.5).TextColor(p.muted).LineHeight(1.35)
	})
}
