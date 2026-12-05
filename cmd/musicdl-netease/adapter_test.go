package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/guohuiyuan/music-lib/model"
)

type fakeProvider struct {
	songs       []model.Song
	albums      []model.Playlist
	playlists   []model.Playlist
	lyrics      string
	streamURL   string
	streamExt   string
	err         error
	lastQuality string
	lastSong    *model.Song
}

func (f *fakeProvider) Search(string) ([]model.Song, error) { return f.songs, f.err }
func (f *fakeProvider) SearchAlbum(string) ([]model.Playlist, error) {
	return f.albums, f.err
}
func (f *fakeProvider) SearchPlaylist(string) ([]model.Playlist, error) {
	return f.playlists, f.err
}
func (f *fakeProvider) GetAlbumSongs(string) ([]model.Song, error) { return f.songs, f.err }
func (f *fakeProvider) ParseAlbum(string) (*model.Playlist, []model.Song, error) {
	return &model.Playlist{ID: "al1", Name: "Album", Cover: "https://img/al.jpg", Creator: "Singer"}, f.songs, f.err
}
func (f *fakeProvider) GetPlaylistSongs(string) ([]model.Song, error) { return f.songs, f.err }
func (f *fakeProvider) ParsePlaylist(string) (*model.Playlist, []model.Song, error) {
	return &model.Playlist{ID: "pl1", Name: "List", Cover: "https://img/pl.jpg", TrackCount: 1}, f.songs, f.err
}
func (f *fakeProvider) GetRecommendedPlaylists() ([]model.Playlist, error) {
	return f.playlists, f.err
}
func (f *fakeProvider) GetLyrics(s *model.Song) (string, error) {
	f.lastSong = s
	return f.lyrics, f.err
}
func (f *fakeProvider) GetDownloadURLWithQuality(s *model.Song, quality string) (string, error) {
	f.lastSong, f.lastQuality = s, quality
	s.Ext = f.streamExt
	return f.streamURL, f.err
}

func testAdapter() (*adapter, *fakeProvider) {
	f := &fakeProvider{
		songs: []model.Song{{
			ID: "123", Name: "Song", Artist: "A、B", Album: "Record", AlbumID: "al1",
			Duration: 201, Cover: "https://img/cover.jpg", Link: "https://music.163.com/song/123",
		}},
		streamURL: "https://audio.example/song.flac", streamExt: "flac",
	}
	return &adapter{provider: f}, f
}

func TestSearchConvertsSongsToMusMeTracks(t *testing.T) {
	a, _ := testAdapter()
	resp, err := a.handle(Request{Action: "search", Kind: "tracks", Query: "song"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Tracks) != 1 {
		t.Fatalf("tracks = %d", len(resp.Tracks))
	}
	got := resp.Tracks[0]
	if got.ID != "123" || got.Duration != 201000 {
		t.Fatalf("id/duration = %q/%d", got.ID, got.Duration)
	}
	if len(got.Artists) != 2 || got.Artists[0].Name != "A" || got.Artists[1].Name != "B" {
		t.Fatalf("artists = %#v", got.Artists)
	}
	if got.Album.ID != "al1" || got.Album.ImageURL == "" {
		t.Fatalf("album = %#v", got.Album)
	}
}

func TestSearchOffsetDoesNotInventNextPage(t *testing.T) {
	a, f := testAdapter()
	resp, err := a.handle(Request{Action: "search", Kind: "tracks", Query: "song", Offset: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Tracks) != 0 || resp.More {
		t.Fatalf("offset page = %#v", resp)
	}
	if len(f.songs) != 1 {
		t.Fatal("fake setup changed")
	}
}

func TestPlaylistResponseContainsTracks(t *testing.T) {
	a, _ := testAdapter()
	resp, err := a.handle(Request{Action: "playlist", ID: "123"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.PlaylistPage == nil || resp.PlaylistPage.Name != "List" {
		t.Fatalf("playlist = %#v", resp.PlaylistPage)
	}
	if len(resp.PlaylistPage.Tracks) != 1 || resp.PlaylistPage.Tracks[0].ID != "123" {
		t.Fatalf("playlist tracks = %#v", resp.PlaylistPage.Tracks)
	}
}

func TestStreamMapsQualityAndFormat(t *testing.T) {
	for app, want := range map[string]string{"standard": "standard", "high": "higher", "lossless": "lossless"} {
		a, f := testAdapter()
		resp, err := a.handle(Request{Action: "stream", ID: "123", Quality: app})
		if err != nil {
			t.Fatalf("%s: %v", app, err)
		}
		if f.lastQuality != want {
			t.Errorf("%s mapped to %q, want %q", app, f.lastQuality, want)
		}
		if resp.Stream.Type != "flac" || resp.Stream.Quality != "lossless" {
			t.Errorf("%s stream = %#v", app, resp.Stream)
		}
		if f.lastSong.Extra["song_id"] != "123" {
			t.Errorf("song identity = %#v", f.lastSong)
		}
	}
}

func TestStreamRejectsInvalidIDAndEmptyURL(t *testing.T) {
	a, f := testAdapter()
	if _, err := a.handle(Request{Action: "stream", ID: "../secret"}); err == nil {
		t.Fatal("invalid ID accepted")
	}
	f.streamURL = ""
	if _, err := a.handle(Request{Action: "stream", ID: "123"}); err == nil {
		t.Fatal("empty URL accepted")
	}
}

func TestProviderErrorsMapAndRedactCookie(t *testing.T) {
	a, f := testAdapter()
	f.err = errors.New("request failed: Cookie: MUSIC_U=secret-token at https://music.163.com")
	_, err := a.handle(Request{Action: "search", Kind: "tracks", Query: "x"})
	if err == nil {
		t.Fatal("provider error ignored")
	}
	failure := err.(*callFailure)
	if failure.code != "signIn" {
		t.Fatalf("code = %q", failure.code)
	}
	msg := safeProviderMessage(err)
	if strings.Contains(msg, "secret-token") {
		t.Fatalf("cookie leaked in %q", msg)
	}
}

func TestRunEncodesErrorEnvelope(t *testing.T) {
	a := newAdapter("")
	_ = a
	var out bytes.Buffer
	req := `{"action":"search","kind":"artists","query":"x"}` + "\n"
	if err := run(strings.NewReader(req), &out); err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if resp.Error == nil || resp.Error.Code != "unsupported" {
		t.Fatalf("error = %#v", resp.Error)
	}
}
