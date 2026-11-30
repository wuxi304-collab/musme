package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The product theme keeps Copper when desktop preferences change text and contrast.
func TestDesignThemePreferences(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		var observed *ui.Theme
		view := func(c *ui.Context) {
			if dark {
				c.SetTheme(ui.DarkTheme())
			}
			a.view(c)
			tm := *c.Theme()
			observed = &tm
		}
		tt := ui.NewTesterWith(view, 1200, 800, ui.TesterOptions{Preferences: ui.Preferences{HighContrast: true, TextScale: 1.5}})
		if dark {
			tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1.5, Accent: ui.Hex("#0000ff")})
		}
		tt.Frame()
		want := ui.Hex("#A05C32")
		if dark {
			want = ui.Hex("#D5A072")
		}
		if a.pal.accent != want {
			t.Errorf("dark=%v: accent %v, want %v", dark, a.pal.accent, want)
		}
		tm := observed
		if tm.FontSize != 21 {
			t.Errorf("dark=%v: font size %v, want 21", dark, tm.FontSize)
		}
		if tm.Focus.A != 255 || tm.Border == paletteFor(tm).hairline {
			t.Errorf("dark=%v: high contrast did not strengthen focus and border", dark)
		}
	}
}

// The sidebar paints an opaque product surface even when the window advertises a material.
func TestSidebarOpaque(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	got := tt.Image().RGBAAt(4, 300)
	want := a.pal.sidebar
	if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
		t.Fatalf("sidebar pixel %v, want opaque %v", got, want)
	}
}

// Below the narrow breakpoint navigation remains clickable and playback controls keep native hit targets.
func TestCompactNavigationAndPlayerTargets(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 900, 700)
	tt.Frame()
	plugins, ok := tt.Find("Plugins")
	if !ok || plugins.X+plugins.W > compactSidebarWidth {
		t.Fatalf("compact plugins bounds %v, present=%v", plugins, ok)
	}
	if err := tt.Click("Plugins"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.page != pagePlugins {
		t.Fatalf("clicked compact Plugins but route is %v", a.route.page)
	}
	for _, label := range []string{"Play/Pause", "Progress", "Lyrics", "Queue", "Volume", "Open Signal"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("required player control %q is missing", label)
			continue
		}
		if r.W < 40-0.5 || r.H < 40-0.5 {
			t.Errorf("%s target is %v, smaller than 40 DIPs", label, r)
		}
		if r.X+r.W > 900+0.5 || r.Y+r.H > 700+0.5 {
			t.Errorf("%s is outside the narrow window: %v", label, r)
		}
	}
}
