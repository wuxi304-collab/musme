package app

import (
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"musme/internal/music"
)

// Album Archive plays the exact source's indexed track, fills in that source
// for source answers, and does not borrow an equal album ID from another source.
func TestAlbumArchivePlaysIndexedSourceTrack(t *testing.T) {
	a := newTestApp()
	lib := a.library
	album := music.Album{ID: "shared-album", Name: "Indexed Album"}
	current := song("outside", "Outside Song")
	current.Source, current.Album = "fake", album
	tracks := []music.Track{song("one", "Archive One"), song("two", "Archive Two"), song("missing", "Archive Missing")}
	for i := range tracks {
		tracks[i].Album = album
	}
	tracks[2].Unavailable = true
	lib.albums[album.ID] = &albumData{album: &music.AlbumPage{Album: album, Tracks: tracks}}
	other := addFake(a, newFakeSource("other"))
	other.albums[album.ID] = &albumData{album: &music.AlbumPage{
		Album:  album,
		Tracks: []music.Track{song("wrong", "Wrong Source Song")},
	}}
	a.pl.Cue([]music.Track{current})
	a.pl.SetLyrics(nil)
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaAlbumID
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	if err := tt.Click("Archive Two"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	got := a.pl.Current()
	if got == nil || got.ID != "two" || got.Source != "fake" {
		t.Fatalf("Album Archive played %+v, want fake/two", got)
	}
	queue := a.pl.Queue()
	if len(queue) != len(tracks) {
		t.Fatalf("Album Archive played a queue of %d tracks, want %d", len(queue), len(tracks))
	}
	for _, track := range queue {
		if track.Source != "fake" {
			t.Errorf("archive queue track %q has source %q, want fake", track.ID, track.Source)
		}
	}
	if tracks[0].Source != "" {
		t.Errorf("building the archive mutated the source's cached answer to %q", tracks[0].Source)
	}
	if err := tt.Click("Archive Missing"); err != nil {
		t.Fatalf("%v; visible text=%q", err, tt.Texts())
	}
	tt.Frame()
	if got := a.pl.Current(); got == nil || got.ID != "two" {
		t.Errorf("an unavailable archive track played: %+v", got)
	}
}

// Loading an unindexed album is an explicit source request, and its returned
// tracks become playable only after the source answer reaches the app.
func TestAlbumArchiveLoadsOnRequest(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	album := music.Album{ID: "album", Name: "Unindexed Album"}
	current := song("outside", "Outside Song")
	current.Source, current.Album = "fake", album
	fake(a).album = func(id string) (*music.AlbumPage, error) {
		if id != album.ID {
			return nil, fmt.Errorf("loaded album %q, want %q", id, album.ID)
		}
		return &music.AlbumPage{Album: album, Tracks: []music.Track{song("loaded", "Loaded Archive Song")}}, nil
	}
	a.pl.Cue([]music.Track{current})
	a.pl.SetLyrics(nil)
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaAlbumID
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	if dir := os.Getenv("MM_FRAMES"); dir != "" {
		saveFrame(t, dir, "album-archive-unindexed.png", tt.Image())
	}
	if d := a.library.albums[album.ID]; d != nil && d.album != nil {
		t.Fatal("the archive loaded before it was requested")
	}
	if err := tt.Click("Load Music Info"); err != nil {
		t.Fatalf("%v; visible text=%q", err, tt.Texts())
	}
	until(t, ch, func() bool {
		d := a.library.albums[album.ID]
		return d != nil && d.album != nil
	})
	tt.Frame()
	if err := tt.Click("Loaded Archive Song"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.pl.Current(); got == nil || got.ID != "loaded" || got.Source != "fake" {
		t.Fatalf("loaded archive song is %+v, want fake/loaded", got)
	}
}

// Artist Portrait's archive switches to the exact artist's indexed songs and
// plays them through that artist's source, not a same-ID artist elsewhere.
func TestArtistArchivePlaysIndexedSongs(t *testing.T) {
	SetVerifiedPortraitProvider(nil)
	defer SetVerifiedPortraitProvider(nil)
	a := newTestApp()
	artist := music.Artist{ID: "shared-artist", Name: "Indexed Artist"}
	current := song("outside", "Outside Song", "Indexed Artist")
	current.Source = "fake"
	current.Artists[0].ID = artist.ID
	a.library.artists[artist.ID] = &artistData{page: &music.ArtistPage{
		Artist: artist,
		Tracks: []music.Track{song("artist-song", "Artist Archive Song")},
		Albums: []music.Album{{ID: "artist-album", Name: "Artist Album"}},
	}}
	other := addFake(a, newFakeSource("other"))
	other.artists[artist.ID] = &artistData{page: &music.ArtistPage{
		Artist: artist,
		Tracks: []music.Track{song("wrong", "Wrong Artist Song")},
	}}
	a.pl.Cue([]music.Track{current})
	a.pl.SetLyrics(nil)
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaPortraitID
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	if err := tt.Click("Songs"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Artist Archive Song"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.pl.Current(); got == nil || got.ID != "artist-song" || got.Source != "fake" {
		t.Fatalf("artist archive played %+v, want fake/artist-song", got)
	}
}
