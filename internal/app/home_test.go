package app

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
	"musme/internal/local"
	"musme/internal/music"
)

// localApp has only the built-in source, keeping its data in a directory of
// the test's, with no folders yet.
func localApp(t *testing.T) *app {
	t.Helper()
	a := newTestApp()
	a.local = local.New(t.TempDir())
	a.libs = nil
	a.library = addFake(a, a.local)
	a.route = route{page: pageHome, src: local.ID}
	return a
}

// Home keeps Signal details and lyric capabilities in separate readable rows.
func TestHomeShortcutCardsStackTheirContent(t *testing.T) {
	a := localApp(t)
	tr := song("1", "Album Track")
	tr.Source = local.ID
	a.library.home = &music.Browse{Sections: []music.Section{{Title: T("Recently Added"), Tracks: []music.Track{tr}}}}
	a.pl.Cue([]music.Track{tr})
	a.pl.SetStream(&music.Stream{Type: "flac", Quality: "lossless"})
	tt := ui.NewTester(a.view, 1440, 900)
	settled(tt)
	title, ok := tt.Find("Signal Path")
	if !ok {
		t.Fatal("Signal Path is missing")
	}
	lastX := title.X - 1
	for i, label := range []string{"Source", "Container", "Sample rate", "Bit depth"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s is missing", label)
		}
		if r.Y <= title.Y+title.H || r.W < 20 {
			t.Fatalf("%s was laid out beside the Signal heading or collapsed: %+v", label, r)
		}
		if i > 0 && r.X <= lastX {
			t.Fatalf("%s did not advance to its own column: %+v", label, r)
		}
		lastX = r.X
	}
	lyricsTitle, ok := tt.Find("Lyrics Lab")
	if !ok {
		t.Fatal("Lyrics Lab is missing")
	}
	lastX = lyricsTitle.X - 1
	for i, label := range []string{"TTML", "Word by word", "Bilingual"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s is missing", label)
		}
		if r.Y <= lyricsTitle.Y+lyricsTitle.H || r.W < 20 {
			t.Fatalf("%s was laid out beside the Lyrics heading or collapsed: %+v", label, r)
		}
		if i > 0 && r.X <= lastX {
			t.Fatalf("%s did not advance to its own chip: %+v", label, r)
		}
		lastX = r.X
	}
}

// Home album cards keep their source actions available without a right click.
func TestHomeAlbumCardOpensMenu(t *testing.T) {
	a := localApp(t)
	tr := song("1", "Album Track")
	tr.Source = local.ID
	tr.Album = music.Album{ID: "album-1", Name: "An Album"}
	a.library.home = &music.Browse{Sections: []music.Section{{Title: T("Recently Added"), Tracks: []music.Track{tr}}, {Title: T("Featured Albums"), Albums: []music.Album{tr.Album}}}}
	tt := ui.NewTester(a.view, 1440, 1400)
	settled(tt)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Open Album"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if a.route != (route{page: pageAlbum, src: local.ID, id: "album-1"}) {
		t.Fatalf("opened %+v", a.route)
	}
}

// A source's own Home shows what it makes up, as a card's click shows: its
// first section of tracks as the feature card, and the rest as shelves.
func TestHomeShowsTheSourcesSections(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	fake(a).home = func() (*music.Browse, error) {
		return &music.Browse{Sections: []music.Section{
			{Title: "For You", Tracks: []music.Track{song("1", "一")}},
			{Title: "New Albums", Albums: []music.Album{{ID: "8", Name: "迷跡波"}}},
			{Title: "Popular", Playlists: []music.Playlist{{ID: "42", Name: "飙升榜"}}},
		}}, nil
	}
	a.loadHome(a.library)
	runPost(t, ch)
	tt := ui.NewTester(a.view, 1200, 1400)
	tt.Frame()
	if _, ok := tt.Find("For You"); !ok {
		t.Fatal("no feature card")
	}
	if err := tt.Click("迷跡波"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{page: pageAlbum, src: "fake", id: "8"}) {
		t.Fatalf("the album's card opened %+v", a.route)
	}
	tt.Key(0, ui.KeyBack)
	tt.Frame()
	if err := tt.Click("飙升榜"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{page: pagePlaylist, src: "fake", id: "42"}) {
		t.Fatalf("the playlist's card opened %+v", a.route)
	}
}

// browseApp's source answers with a page of what a page is called, which the
// test finds in asked.
func browseApp() (*app, chan func(), chan string) {
	a := newTestApp()
	ch := posts(a)
	without(a, "isLiked")
	asked := make(chan string, 8)
	fake(a).browse = func(page string) (*music.Browse, error) {
		asked <- page
		return &music.Browse{Title: "Page " + page, Sections: []music.Section{{Tracks: []music.Track{song(page+"-1", "Song of "+page)}}}}, nil
	}
	return a, ch, asked
}

// A section's See All opens the page with the rest of it, once, which back
// and forward go to and from without asking again.
func TestSeeAllOpensBrowsePage(t *testing.T) {
	a, ch, asked := browseApp()
	a.home = &music.Browse{Sections: []music.Section{{Title: "New Albums", Albums: []music.Album{{ID: "8", Name: "迷跡波"}}, MorePage: "albums"}}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("See All"); err != nil {
		t.Fatal(err)
	}
	browse := route{page: pageBrowse, src: "fake", id: "albums"}
	if a.route != browse {
		t.Fatalf("opened %+v", a.route)
	}
	if page := wait(t, asked, "the page"); page != "albums" {
		t.Fatalf("asked for %q", page)
	}
	runPost(t, ch)
	tt.Frame()
	if _, ok := tt.Find("Page albums"); !ok {
		t.Fatalf("the page shows %q", tt.Texts())
	}

	tt.Key(0, ui.KeyBack)
	tt.Frame()
	if a.route != (route{page: pageHome, src: "fake"}) {
		t.Fatalf("back went to %+v", a.route)
	}
	tt.Key(0, ui.KeyForward)
	tt.Frame()
	if a.route != browse {
		t.Fatalf("forward went to %+v", a.route)
	}
	if _, ok := tt.Find("Page albums"); !ok || len(asked) > 0 {
		t.Errorf("shows %q, asked %d more", tt.Texts(), len(asked))
	}
}

// A page a source made up, opened again a while after it loaded, is asked
// for anew, showing as it was until the answer comes. It was kept until the
// app restarted, so a page of songs played lately never caught up.
func TestBrowsePageFreshensWhenOpenedLater(t *testing.T) {
	a, ch, asked := browseApp()
	a.home = &music.Browse{Sections: []music.Section{{Title: "New Albums", Albums: []music.Album{{ID: "8", Name: "迷跡波"}}, MorePage: "albums"}}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("See All"); err != nil {
		t.Fatal(err)
	}
	wait(t, asked, "the page")
	runPost(t, ch)
	tt.Key(0, ui.KeyBack)
	tt.Frame()
	a.library.browses["albums"].at = time.Now().Add(-listsFresh - time.Second)
	tt.Key(0, ui.KeyForward)
	tt.Frame()
	if page := wait(t, asked, "the page again"); page != "albums" {
		t.Fatalf("asked for %q", page)
	}
	if _, ok := tt.Find("Page albums"); !ok {
		t.Errorf("showed %q while asking again", tt.Texts())
	}
	runPost(t, ch)
}

// A section's Link opens the page it names, on a page that a link led to too,
// and a track listed on such a page plays from there.
func TestLinkOpensBrowsePage(t *testing.T) {
	a, ch, asked := browseApp()
	a.home = &music.Browse{Sections: []music.Section{{Title: "Moods", Links: []music.Link{{Title: "Calm", Page: "calm"}}}}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Calm"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{page: pageBrowse, src: "fake", id: "calm"}) {
		t.Fatalf("opened %+v", a.route)
	}
	wait(t, asked, "the page")
	runPost(t, ch)
	tt.Frame()
	if err := tt.Click("Song of calm"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "calm-1" {
		t.Errorf("playing %+v", cur)
	}
}

// An entry a source adds to the sidebar opens the page it names, and is gone
// with the capability of browsing.
func TestNavItemOpensBrowsePage(t *testing.T) {
	a, _, asked := browseApp()
	fake(a).info.Navigation = []music.NavItem{{Title: "Top Songs", Page: "top", Icon: "chart"}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Top Songs"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{page: pageBrowse, src: "fake", id: "top"}) {
		t.Fatalf("opened %+v", a.route)
	}
	if page := wait(t, asked, "the page"); page != "top" {
		t.Fatalf("asked for %q", page)
	}
	without(a, "browse")
	tt.Frame()
	if _, ok := tt.Find("Top Songs"); ok {
		t.Error("the entry stayed without browsing")
	}
}

// A source's Navigation is its sidebar, in its order and by its names, leaving out
// what it doesn't list and what it can't do; with none it gets the app's pages.
func TestNavigationIsTheSidebar(t *testing.T) {
	a, _, _ := browseApp()
	f := fake(a)
	f.caps["stations"], f.caps["liked"], f.caps["shows"] = true, true, true
	f.info.Navigation = []music.NavItem{
		{Title: "Top Songs", Page: "top", Icon: "chart"},
		{Title: "My FM", Builtin: "stations"},
		{Builtin: "home"},
		{Title: "Not Possible", Builtin: "savedAlbums"},
		{Title: "Nonsense", Builtin: "nope"},
	}
	a.library.caps = probeCaps(f)
	without(a, "savedAlbums")
	got := func() []string {
		var labels []string
		for _, item := range a.sidebarItems() {
			labels = append(labels, item.label)
		}
		return labels
	}
	if labels := strings.Join(got(), ","); labels != "Top Songs,My FM,Home,Vault" {
		t.Fatalf("sidebar: %s", labels)
	}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("My FM"); err != nil {
		t.Fatal(err)
	}
	if a.route.page != pageStations {
		t.Fatalf("opened %+v", a.route)
	}
	if _, ok := tt.Find("Liked Songs"); ok {
		t.Error("an entry the source didn't list")
	}
	f.info.Navigation = nil
	if labels := strings.Join(got(), ","); labels != "Home,Liked Songs,Radio,Podcasts,Vault" {
		t.Fatalf("default sidebar: %s", labels)
	}
}

// With no Home of its own, a source's shows what it played lately, which plays,
// and its playlists, which open.
func TestHomeFallsBackToRecentAndPlaylists(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	without(a, "home", "isLiked")
	fake(a).recent = func() ([]music.Track, error) { return []music.Track{song("1", "一")}, nil }
	fake(a).playlists = func() ([]music.Playlist, error) { return []music.Playlist{{ID: "10", Name: "通勤", Mine: true}}, nil }
	a.loadHome(a.library)
	a.loadMine(a.library)
	until(t, ch, func() bool { return len(a.recent) > 0 && len(a.mine) > 0 })
	a.mineCollapsed = true // for the card to be the one thing showing it
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)
	if r, ok := tt.Find("通勤"); ok && r.Y+r.H/2 > 650 {
		tt.Scroll(800, 400, 0, r.Y+r.H/2-600)
		settled(tt)
	}
	if err := tt.Click("通勤"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{page: pagePlaylist, src: "fake", id: "10"}) {
		t.Errorf("opened %+v", a.route)
	}
	a.open(route{page: pageHome})
	tt.Frame()
	if err := tt.Click("一"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "1" {
		t.Fatalf("playing %+v", cur)
	}
}

// A source's own Home, slower than its playlists, has them show nowhere on it
// meanwhile: they showed as the fallback Home, which its sections then took the
// place of, moving everything at each launch.
func TestHomeWaitsForTheSourcesOwn(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	without(a, "isLiked")
	answer := make(chan struct{})
	fake(a).home = func() (*music.Browse, error) {
		<-answer
		return &music.Browse{Sections: []music.Section{{Title: "推荐歌单", Playlists: []music.Playlist{{ID: "20", Name: "夜跑"}}}}}, nil
	}
	fake(a).playlists = func() ([]music.Playlist, error) { return []music.Playlist{{ID: "10", Name: "通勤", Mine: true}}, nil }
	a.mineCollapsed = true // for the sidebar not to list it either
	a.loadHome(a.library)
	a.loadMine(a.library)
	until(t, ch, func() bool { return len(a.mine) > 0 })
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if tt.HasText("通勤") {
		t.Error("the playlists show while Home loads")
	}
	close(answer)
	until(t, ch, func() bool { return a.home != nil })
	tt.Frame()
	if !tt.HasText("夜跑") || tt.HasText("通勤") {
		t.Error("Home isn't the source's own")
	}
}

// A source's Home that has no sections falls back as one that has no Home does.
func TestHomeWithoutSectionsFallsBack(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	fake(a).home = func() (*music.Browse, error) { return &music.Browse{}, nil }
	fake(a).recent = func() ([]music.Track, error) { return []music.Track{song("1", "一")}, nil }
	a.loadHome(a.library)
	runPost(t, ch)
	if a.home != nil || len(a.recent) != 1 {
		t.Errorf("home %+v, recent %+v", a.home, a.recent)
	}
}

// With nothing at all to show, Home says so rather than loading on: and a
// source to sign in to offers that.
func TestHomeEmptyState(t *testing.T) {
	a := newTestApp()
	without(a, "signIn")
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if _, ok := tt.Find("Nothing here yet"); !ok {
		t.Fatalf("Home shows %q", tt.Texts())
	}

	a = newTestApp()
	tt = ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Sign In"); err != nil {
		t.Fatal(err)
	}
	if !a.signIn.open || a.signIn.lib != a.library {
		t.Errorf("the dialog is %+v", a.signIn)
	}
}

// The local files' empty Home asks for a music folder, by the dialog that tests
// replace.
func TestLocalEmptyHomeAddsFolder(t *testing.T) {
	asked := 0
	real := pickFolders
	pickFolders = func(*app, func([]string)) { asked++ }
	defer func() { pickFolders = real }()

	a := localApp(t)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Add a Music Folder"); err != nil {
		t.Fatal(err)
	}
	if asked != 1 {
		t.Errorf("asked for folders %d times", asked)
	}
}

// Home loads anew once it's been showing a while, but not while it's fresh.
func TestHomeFreshens(t *testing.T) {
	asked := make(chan struct{}, 4)
	a := newTestApp()
	fake(a).home = func() (*music.Browse, error) { asked <- struct{}{}; return nil, nil }

	a.homeAt = time.Now().Add(-homeFresh / 2)
	a.freshenHome()
	if a.homeLoading {
		t.Fatal("loaded Home anew while fresh")
	}
	a.homeAt = time.Now().Add(-2 * homeFresh)
	a.freshenHome()
	wait(t, asked, "Home")
}

// A plugin's Home stays as it was while it loads anew, and a browse page shown
// loads anew when its source says what it lists changed.
func TestLibraryChangedReloadsWhatShows(t *testing.T) {
	a, ch, asked := browseApp()
	a.browses["top"] = &browseData{page: &music.Browse{Title: "Old"}}
	a.browses["other"] = &browseData{page: &music.Browse{Title: "Other"}}
	a.home = &music.Browse{Sections: []music.Section{{Title: "Old Home"}}}
	a.route = route{page: pageBrowse, src: "fake", id: "top"}

	a.libraryChanged(a.library)
	if a.home == nil || a.browses["top"].page == nil || a.browses["top"].page.Title != "Old" {
		t.Errorf("what shows went: home %+v, page %+v", a.home, a.browses["top"].page)
	}
	if a.browses["other"] != nil {
		t.Error("a page not showing was kept")
	}
	if page := wait(t, asked, "the page shown"); page != "top" {
		t.Fatalf("asked for %q", page)
	}
	until(t, ch, func() bool { return a.browses["top"].page.Title == "Page top" })
}

// Continue Listening drives the current queue entry, not a separate Home player.
func TestContinueListeningControlsCurrentTrack(t *testing.T) {
	a := newTestApp()
	a.library.recent = []music.Track{song("7", "宝船", "DOUDOU")}
	a.pl.Cue(a.library.recent)
	a.pl.SetLyrics(nil)
	a.pl.Seek(65 * time.Second)
	tt := ui.NewTester(a.view, 1200, 900)
	settled(tt)
	if err := tt.Click("Resume"); err != nil {
		t.Fatal(err)
	}
	if !a.pl.Playing() || a.pl.Current().ID != "7" {
		t.Fatalf("playing=%v current=%+v", a.pl.Playing(), a.pl.Current())
	}
	tt.Frame()
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	if a.pl.Playing() {
		t.Error("Home left the current track playing")
	}
}

// A recent card likes its stable ID and opens the context actions of that same track.
func TestHomeRecentCardActions(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	without(a, "isLiked")
	likes := make(chan bool, 2)
	fake(a).like = func(id string, like bool) error {
		if id != "1" {
			t.Errorf("liked %q, want track 1", id)
		}
		likes <- like
		return nil
	}
	a.account = &music.Account{ID: "1"}
	a.library.recent = []music.Track{song("1", "一", "DOUDOU")}
	var copied string
	real := copyText
	copyText = func(s string) error { copied = s; return nil }
	defer func() { copyText = real }()
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	r, ok := tt.Find("一")
	if !ok {
		t.Fatal("no recent card")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if err := tt.Click("Like"); err != nil {
		t.Fatal(err)
	}
	if !a.liked["1"] {
		t.Fatal("the card did not like track 1 at once")
	}
	if like := wait(t, likes, "the card's like"); !like {
		t.Error("asked the source to unlike")
	}
	runPost(t, ch)
	tt.Frame()
	if err := tt.RightClick("一"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Copy Title"); err != nil {
		t.Fatalf("%v; menu %q", err, tt.Menu())
	}
	if copied != "一" {
		t.Errorf("copied %q, want the card's title", copied)
	}
}

// The local strip follows the real index and opens the real local songs route.
func TestHomeLocalLibraryUsesIndex(t *testing.T) {
	folder := t.TempDir()
	wav := make([]byte, 46)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], 38)
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], 8000)
	binary.LittleEndian.PutUint32(wav[28:], 8000)
	binary.LittleEndian.PutUint16(wav[32:], 1)
	binary.LittleEndian.PutUint16(wav[34:], 8)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], 2)
	wav[44], wav[45] = 128, 128
	if err := os.WriteFile(filepath.Join(folder, "silence.wav"), wav, 0o600); err != nil {
		t.Fatal(err)
	}

	a := localApp(t)
	tr := song("current", "Current")
	tr.Source = local.ID
	a.pl.Cue([]music.Track{tr})
	real := pickFolders
	pickFolders = func(_ *app, got func([]string)) { got([]string{folder}) }
	defer func() { pickFolders = real }()
	changed := make(chan struct{}, 8)
	a.local.OnChange(func() { changed <- struct{}{} })
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	if err := tt.Click("Open Local Library"); err != nil {
		t.Fatal(err)
	}
	for a.local.Scanning() {
		select {
		case <-changed:
		case <-time.After(2 * time.Second):
			t.Fatal("the local scan did not finish")
		}
	}
	if got := a.local.TrackCount(); got != 1 {
		t.Fatalf("indexed %d songs, want 1", got)
	}
	tt.Frame()
	if !tt.HasText(i18n.Songs(1)) {
		t.Fatalf("the strip does not show the index count: %q", tt.Texts())
	}
	if err := tt.Click("Open Local Library"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{page: pageVault, src: local.ID, id: string(local.VaultTotal)}) {
		t.Errorf("opened %+v", a.route)
	}
}

// Home insight opens the matching read-only audit filter and restores it through history.
func TestHomeInsightOpensVaultFilter(t *testing.T) {
	a := localApp(t)
	tr := song("current", "Current")
	tr.Source = local.ID
	a.pl.Cue([]music.Track{tr})
	two, one := int64(2), int64(1)
	a.vault.snapshot = &local.VaultSnapshot{Metrics: map[local.VaultMetricKey]local.VaultMetric{
		local.VaultTotal:  {Key: local.VaultTotal, Value: &two, State: local.VaultKnown},
		local.VaultCovers: {Key: local.VaultCovers, Value: &one, State: local.VaultKnown},
	}}
	a.vault.query, a.vault.availability, a.vault.selected = "stale", "missing", "stale"
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	if err := tt.Click("Missing Covers: open matching tracks"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	want := route{page: pageVault, src: local.ID, id: string(local.VaultCovers)}
	if a.route != want || a.vault.filter != local.VaultCovers || a.vault.query != "" || a.vault.availability != "" || a.vault.selected != "" {
		t.Fatalf("opened %+v with filter=%q query=%q availability=%q selected=%q", a.route, a.vault.filter, a.vault.query, a.vault.availability, a.vault.selected)
	}
	a.back()
	tt.Frame()
	a.goForward()
	tt.Frame()
	if a.route != want || a.vault.filter != local.VaultCovers {
		t.Fatalf("forward restored %+v with filter %q", a.route, a.vault.filter)
	}
}

// Home insight stays usable before the first Vault audit and opens the total filter.
func TestHomeInsightBeforeAudit(t *testing.T) {
	a := localApp(t)
	defer a.cancelVault()
	tr := song("current", "Current")
	tr.Source = local.ID
	a.pl.Cue([]music.Track{tr})
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	covers, ok := tt.AccessByRole(ui.RoleButton, "Missing Covers: open matching tracks")
	if !ok || !covers.Disabled || covers.Description == "" {
		t.Fatal("unaudited metrics must explain that they are unavailable")
	}
	if err := tt.Click("Total Tracks: open matching tracks"); err != nil {
		t.Fatal(err)
	}
	want := route{page: pageVault, src: local.ID, id: string(local.VaultTotal)}
	if a.route != want || a.vault.filter != local.VaultTotal {
		t.Fatalf("opened %+v with filter %q", a.route, a.vault.filter)
	}
}

// Home audit details expose the snapshot evidence and can be collapsed again.
func TestHomeInsightDetailsToggle(t *testing.T) {
	a := localApp(t)
	tr := song("current", "Current")
	tr.Source = local.ID
	a.pl.Cue([]music.Track{tr})
	value := int64(3)
	a.vault.snapshot = &local.VaultSnapshot{
		Total: 3,
		AsOf:  time.Date(2026, 11, 28, 8, 30, 0, 0, time.UTC),
		Metrics: map[local.VaultMetricKey]local.VaultMetric{
			local.VaultCovers: {Key: local.VaultCovers, Value: &value, State: local.VaultKnown, Detail: "3 indexed tracks have no embedded cover"},
		},
	}
	tt := ui.NewTester(a.view, 1440, 900)
	settled(tt)
	if err := tt.Click("View details"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.homeInsightOpen || !tt.HasText("3 indexed tracks have no embedded cover") {
		t.Fatal("Home details did not expose the audit evidence")
	}
	if err := tt.Click("Hide details"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeInsightOpen || tt.HasText("3 indexed tracks have no embedded cover") {
		t.Fatal("Home details did not collapse")
	}
}

// At compact width Home's real controls stay inside the window and open their surfaces.
func TestHomeNarrowKeepsControlsReachable(t *testing.T) {
	a := newTestApp()
	a.local = local.New(t.TempDir())
	a.library.recent = []music.Track{song("recent", "Recent")}
	cur := song("current", "Current")
	a.pl.Cue([]music.Track{cur})
	a.pl.Seek(65 * time.Second)
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, 900, 700)
	settled(tt)
	for _, label := range []string{"Resume", "Signal", "Open Local Library", "Recently Played", "Recent", "Open Signal", "Lyrics", "Queue", "Volume", "Progress"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("missing %q: %q", label, tt.Texts())
			continue
		}
		if r.X < -0.5 || r.X+r.W > 900.5 || r.Y < -0.5 || r.Y+r.H > 700.5 {
			t.Errorf("%s is outside the compact window: %v", label, r)
		}
	}
	if err := tt.Click("Signal"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.homeSignalOpen {
		t.Fatal("Home Signal did not open at compact width")
	}
	if r, ok := tt.Find("Format"); !ok || r.H <= 0 || r.X+r.W > 900.5 || r.Y+r.H > 700.5 {
		t.Fatalf("compact Signal fields are not visible: %v, present=%v", r, ok)
	}
	fields, fieldsOK := tt.Find("Playback information")
	output, outputOK := tt.Find("Output Settings")
	if !fieldsOK || !outputOK || fields.Y+fields.H > output.Y+0.5 {
		t.Fatalf("compact Playback Details scroll overlaps its footer: fields=%v output=%v", fields, output)
	}
	tt.Wheel(fields.X+fields.W/2, fields.Y+fields.H/2, 0, 1000)
	settled(tt)
	last, lastOK := tt.Find("Issue")
	if !lastOK || last.Y+last.H > output.Y+0.5 {
		t.Fatalf("scrolled Playback Details leaves its viewport: last=%v output=%v", last, output)
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.homeSignalOpen {
		t.Fatal("Home Signal did not close")
	}
}
