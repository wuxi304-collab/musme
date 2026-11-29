package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/local"
)

func vaultTestApp() *app {
	a := newTestApp()
	a.route = route{page: pageVault, src: "fake"}
	two, one := int64(2), int64(1)
	first := song("first", "First Song", "Artist")
	first.Album.Name = "Album"
	second := song("second", "Second Song")
	a.vault.snapshot = &local.VaultSnapshot{
		Total: 2,
		AsOf:  time.Date(2026, 11, 27, 10, 0, 0, 0, time.Local),
		Tracks: []local.VaultTrack{
			{Track: first, Path: filepath.Join("music", "first.mp3"), Size: 1000, Available: "present", Lyrics: "timed", Cover: true},
			{Track: second, Path: filepath.Join("music", "second.mp3"), Available: "missing", Lyrics: "missing", Issues: []local.VaultIssue{local.VaultMissingFile, local.VaultMissingArtist, local.VaultMissingAlbum}},
		},
		Metrics: map[local.VaultMetricKey]local.VaultMetric{
			local.VaultTotal:      {Key: local.VaultTotal, Value: &two, State: local.VaultKnown},
			local.VaultAvailable:  {Key: local.VaultAvailable, Value: &one, State: local.VaultKnown},
			local.VaultCovers:     {Key: local.VaultCovers, Value: &one, State: local.VaultKnown},
			local.VaultMetadata:   {Key: local.VaultMetadata, Value: &one, State: local.VaultKnown},
			local.VaultDuplicates: {Key: local.VaultDuplicates, State: local.VaultNotScanned, Detail: "Complete RecordingID + FileID coverage 1/2; zero is not conclusive"},
		},
	}
	a.vault.selected = "first"
	return a
}

func vaultReveal(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W == 0 || r.H == 0 {
		// Library tasks start collapsed and grow open over a moment; a test
		// that asks for one opens it and lets the disclosure settle.
		if err := tt.Click("More Library Options"); err == nil {
			settled(tt)
			r, ok = tt.Find(label)
		}
	}
	if !ok {
		t.Fatalf("missing %q: %q", label, tt.Texts())
	}
	y := r.Y + r.H/2
	if y > 650 || y < 100 {
		tt.Scroll(450, 400, 0, y-400)
		tt.Frame()
	}
}

// Compact Music Library filters stay inside the window and remain clickable after scrolling.
func TestVaultCompactFiltersRemainReachable(t *testing.T) {
	a := vaultTestApp()
	tt := ui.NewTester(a.view, 760, 800)
	tt.Frame()
	tt.Scroll(380, 500, 0, 520)
	tt.Frame()
	for _, label := range []string{"All Tracks", "Available", "Missing", "Needs Attention"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing compact filter %q", label)
		}
		if r.X < 0 || r.X+r.W > 760 {
			t.Fatalf("compact filter %q is outside the window: %+v", label, r)
		}
		if err := tt.Click(label); err != nil {
			t.Fatalf("compact filter %q is not clickable: %v", label, err)
		}
		tt.Frame()
	}
}

// Detailed library tasks stay collapsed by default and open through their disclosure.
func TestVaultAdvancedOptionsAreDisclosed(t *testing.T) {
	a := vaultTestApp()
	tt := ui.NewTester(a.view, 1280, 850)
	tt.Frame()
	if a.vault.enrichmentOpen {
		t.Fatal("detailed library tasks are open by default")
	}
	if _, ok := tt.Find("Update Library"); ok {
		t.Fatal("detailed library tasks are visible before disclosure")
	}
	if err := tt.Click("More Library Options"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if !a.vault.enrichmentOpen {
		t.Fatal("disclosure did not open the library tasks")
	}
	if _, ok := tt.Find("Update Library"); !ok {
		t.Fatal("disclosed library tasks are unavailable")
	}
}

// Music Library distinguishes a measured zero from an unscanned metric on the real page.
func TestVaultMetricsShowZeroAndUnknown(t *testing.T) {
	a := vaultTestApp()
	zero := int64(0)
	a.vault.snapshot.Metrics[local.VaultLyrics] = local.VaultMetric{Key: local.VaultLyrics, Value: &zero, State: local.VaultKnown}
	tt := ui.NewTester(a.view, 1280, 850)
	tt.Frame()
	lyrics, ok := tt.AccessByRole(ui.RoleButton, "Lyrics")
	if !ok || lyrics.Disabled || lyrics.Description != "0" {
		t.Fatalf("measured zero is not exposed on Lyrics: %+v, present=%v", lyrics, ok)
	}
	duplicates, ok := tt.AccessByRole(ui.RoleButton, "Possible Duplicates")
	if !ok || !duplicates.Disabled || duplicates.Description != "Not scanned" {
		t.Fatalf("unscanned duplicates are not exposed: %+v, present=%v", duplicates, ok)
	}
}

// An unscanned metric cannot become a clickable filter that looks like a measured zero.
func TestVaultUnscannedMetricDoesNotFilter(t *testing.T) {
	a := vaultTestApp()
	tt := ui.NewTester(a.view, 1280, 850)
	tt.Frame()
	if err := tt.Click("Possible Duplicates"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.vault.filter != "" || a.vault.selected != "first" {
		t.Fatalf("unscanned metric changed the view: filter=%q selected=%q", a.vault.filter, a.vault.selected)
	}
}

// Clicking a metric filters the track list, and selecting a row opens that song's details.
func TestVaultMetricFilterAndSongDetails(t *testing.T) {
	a := vaultTestApp()
	tt := ui.NewTester(a.view, 1280, 850)
	tt.Frame()
	if err := tt.Click("Missing Details"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.vault.filter != local.VaultMetadata || tt.HasText("First Song") || !tt.HasText("Second Song") {
		t.Fatalf("missing-details filter=%q shows %q", a.vault.filter, tt.Texts())
	}
	vaultReveal(t, tt, "Second Song")
	if err := tt.Click("Second Song"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.vault.selected != "second" {
		t.Fatalf("selected %q, want second", a.vault.selected)
	}
	selected := &a.vault.snapshot.Tracks[1]
	if got := a.vaultAvailability(selected); got != "Missing" {
		t.Fatalf("availability = %q, want Missing", got)
	}
	if got := a.vaultIssue(local.VaultMissingArtist); got != "Artist is missing" {
		t.Fatalf("missing-artist issue = %q", got)
	}
	vaultReveal(t, tt, "Song Details")
	if !tt.HasText("Artist is missing") || !tt.HasText("Album is missing") {
		t.Fatalf("song details omit its issues: %q", tt.Texts())
	}
}

// Music Library search matches title, artist and album, but not file paths.
func TestVaultSearchFiltersTracks(t *testing.T) {
	a := vaultTestApp()
	for query, want := range map[string]string{
		"First Song": "first",
		"Artist":     "first",
		"Album":      "first",
		"second.mp3": "",
	} {
		a.vault.query = query
		tracks := a.vaultTracks()
		if want == "" {
			if len(tracks) != 0 {
				t.Errorf("query %q matched %d tracks", query, len(tracks))
			}
			continue
		}
		if len(tracks) != 1 || tracks[0].Track.ID != want {
			t.Errorf("query %q matched %+v, want %q", query, tracks, want)
		}
	}
	a.vault.query, a.vault.selected = "second.mp3", ""
	tt := ui.NewTester(a.view, 900, 760)
	tt.Frame()
	vaultReveal(t, tt, "Search Library")
	if r, ok := tt.Find("Search Library"); !ok || r.X < -0.5 || r.X+r.W > 900.5 {
		t.Fatalf("compact search is outside the window: %v, present=%v", r, ok)
	}
}

// Missing and needs-attention pills filter real availability without implying repairs.
func TestVaultAvailabilityFilters(t *testing.T) {
	a := vaultTestApp()
	a.vault.selected = ""
	tt := ui.NewTester(a.view, 1280, 850)
	tt.Frame()
	vaultReveal(t, tt, "Missing")
	if err := tt.Click("Missing"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.vault.availability != "missing" || tt.HasText("First Song") || !tt.HasText("Second Song") {
		t.Fatalf("missing filter=%q shows %q", a.vault.availability, tt.Texts())
	}
	vaultReveal(t, tt, "Needs Attention")
	if err := tt.Click("Needs Attention"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.vault.availability != "error" || tt.HasText("First Song") || tt.HasText("Second Song") || !tt.HasText("No tracks match this view") {
		t.Fatalf("needs-attention filter=%q shows %q", a.vault.availability, tt.Texts())
	}
}

// Report export writes only the user-selected JSON snapshot and leaves the indexed files untouched.
func TestVaultExportReport(t *testing.T) {
	a := vaultTestApp()
	ch := posts(a)
	path := filepath.Join(t.TempDir(), "report.json")
	real := saveVaultReport
	saveVaultReport = func(*app, string) string { return path }
	defer func() { saveVaultReport = real }()
	a.exportVault()
	runPost(t, ch)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report local.VaultSnapshot
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"tracks", "metrics", "total", "asOf"} {
		if _, ok := keys[key]; !ok {
			t.Errorf("report has no stable %q key", key)
		}
	}
	if report.Total != 2 || len(report.Tracks) != 2 || report.Tracks[0].Track.ID != "first" {
		t.Fatalf("exported report: %+v", report)
	}
	if a.toast != "Library report exported" {
		t.Fatalf("toast %q", a.toast)
	}
}

// Opening Music Library runs a real read-only check and publishes a measured empty library.
func TestVaultLoadsReadOnlySnapshot(t *testing.T) {
	a := newTestApp()
	a.local = local.New(t.TempDir())
	a.route = route{page: pageVault, src: "fake"}
	ch := posts(a)
	a.loadVault()
	until(t, ch, func() bool { return a.vault.snapshot != nil })
	if a.vault.loading || a.vault.snapshot.Total != 0 {
		t.Fatalf("loading=%v snapshot=%+v", a.vault.loading, a.vault.snapshot)
	}
	metric := a.vault.snapshot.Metrics[local.VaultTotal]
	if metric.State != local.VaultKnown || metric.Value == nil || *metric.Value != 0 {
		t.Fatalf("empty total: %+v", metric)
	}
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if total, ok := tt.AccessByRole(ui.RoleButton, "Total Tracks"); !ok || total.Description != "0" {
		t.Fatalf("empty library total is not exposed: %+v, present=%v", total, ok)
	}
}

// Playback from Music Library uses the selected indexed track and its stable source ID.
func TestVaultPlayUsesSelectedTrack(t *testing.T) {
	a := vaultTestApp()
	first := a.vault.snapshot.Tracks[0].Track
	first.Source = "fake"
	a.vault.snapshot.Tracks[0].Track = first
	tt := ui.NewTester(a.view, 1280, 850)
	tt.Frame()
	vaultReveal(t, tt, "Play")
	if err := tt.Click("Play"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "first" {
		t.Fatalf("playing %+v", cur)
	}
}

// An obsolete or canceled audit cannot replace the current snapshot or surface a failure.
func TestVaultRejectsObsoleteAuditCompletion(t *testing.T) {
	a := vaultTestApp()
	kept := a.vault.snapshot
	a.vault.gen, a.vault.loading = 3, true
	replacement := local.VaultSnapshot{Total: 99}
	a.finishVault(2, replacement, nil)
	if a.vault.snapshot != kept || !a.vault.loading {
		t.Fatal("an obsolete audit replaced the current snapshot")
	}
	a.finishVault(3, replacement, context.Canceled)
	if a.vault.snapshot != kept || a.vault.loading || a.vault.failed != "" {
		t.Fatalf("cancellation changed the snapshot or failed: %+v", a.vault)
	}
	a.finishVault(3, replacement, nil)
	if a.vault.snapshot == kept || a.vault.snapshot.Total != 99 || a.vault.loading {
		t.Fatal("the current audit was not accepted")
	}
}

// Cancel stops an active check, and Check Library starts a fresh read-only snapshot.
func TestVaultCancelAndRetry(t *testing.T) {
	a := newTestApp()
	a.route = route{page: pageVault, src: "fake"}
	a.local = local.New(t.TempDir())
	a.vault.loading = true
	a.vault.progress = local.VaultProgress{Stage: "checking", Done: 2, Total: 5}
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if !tt.HasText("Checking songs…") || tt.HasText("checking") || !tt.HasText("2 / 5") {
		t.Fatalf("library check progress is missing or raw: %q", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.vault.loading {
		t.Fatal("Cancel left the audit loading")
	}
	ch := posts(a)
	if err := tt.Click("Check Library"); err != nil {
		t.Fatal(err)
	}
	until(t, ch, func() bool { return a.vault.snapshot != nil })
	if a.vault.loading || a.vault.snapshot.Total != 0 {
		t.Fatalf("retry did not finish: loading=%v snapshot=%+v", a.vault.loading, a.vault.snapshot)
	}
}
