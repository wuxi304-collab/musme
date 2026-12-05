package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/guohuiyuan/music-lib/model"
	"github.com/guohuiyuan/music-lib/netease"
)

const pageSize = 10

// provider is the part of music-lib used by the adapter. Tests replace it with
// a fake; production uses one cookie-backed Netease instance per invocation.
type provider interface {
	Search(string) ([]model.Song, error)
	SearchAlbum(string) ([]model.Playlist, error)
	SearchPlaylist(string) ([]model.Playlist, error)
	GetAlbumSongs(string) ([]model.Song, error)
	ParseAlbum(string) (*model.Playlist, []model.Song, error)
	GetPlaylistSongs(string) ([]model.Song, error)
	ParsePlaylist(string) (*model.Playlist, []model.Song, error)
	GetRecommendedPlaylists() ([]model.Playlist, error)
	GetLyrics(*model.Song) (string, error)
	GetDownloadURLWithQuality(*model.Song, string) (string, error)
}

type adapter struct {
	provider provider
}

func newAdapter(cookie string) *adapter {
	return &adapter{provider: netease.New(cookie)}
}

func (a *adapter) handle(req Request) (Response, error) {
	switch req.Action {
	case "ping":
		return Response{}, nil
	case "search":
		return a.search(req)
	case "album":
		if !validNumericID(req.ID) {
			return Response{}, &callFailure{code: "unavailable", message: "invalid NetEase album ID"}
		}
		info, songs, err := a.provider.ParseAlbum("https://music.163.com/#/album?id=" + req.ID)
		if err != nil {
			return Response{}, providerError(err)
		}
		album := Album{ID: req.ID, Name: "NetEase album"}
		if info != nil {
			album = albumsFrom([]model.Playlist{*info})[0]
		}
		return Response{AlbumPage: &AlbumPage{Album: album, Tracks: tracks(songs)}}, nil
	case "playlist":
		if !validNumericID(req.ID) {
			return Response{}, &callFailure{code: "unavailable", message: "invalid NetEase playlist ID"}
		}
		info, songs, err := a.provider.ParsePlaylist("https://music.163.com/#/playlist?id=" + req.ID)
		if err != nil {
			return Response{}, providerError(err)
		}
		pl := Playlist{ID: req.ID, Name: "NetEase playlist"}
		if info != nil {
			pl = playlists([]model.Playlist{*info})[0]
		}
		pl.Tracks = tracks(songs)
		return Response{PlaylistPage: &pl}, nil
	case "home":
		pls, err := a.provider.GetRecommendedPlaylists()
		if err != nil {
			return Response{}, providerError(err)
		}
		return Response{Browse: &Browse{
			Title: "NetEase",
			Sections: []Section{{
				Title:     "Recommended playlists",
				Playlists: playlists(pls),
			}},
		}}, nil
	case "browse":
		if req.ID != "discover" {
			return Response{}, &callFailure{code: "unavailable", message: "no such NetEase page"}
		}
		return Response{Browse: &Browse{
			Title:       "Discover NetEase",
			Subtitle:    "Use Search to find songs, albums and playlists. Recommendations appear when NetEase returns them.",
			Sections:    []Section{},
		}}, nil
	case "lyrics":
		if !validNumericID(req.ID) {
			return Response{}, &callFailure{code: "unavailable", message: "invalid NetEase song ID"}
		}
		song := songForID(req.ID)
		lrc, err := a.provider.GetLyrics(song)
		if err != nil {
			return Response{}, providerError(err)
		}
		return Response{Lyrics: &Lyrics{LRC: lrc, Source: "NetEase Cloud Music"}}, nil
	case "stream":
		return a.stream(req)
	default:
		return Response{}, &callFailure{code: "unsupported", message: "unknown action: " + req.Action}
	}
}

func (a *adapter) search(req Request) (Response, error) {
	if req.Query == "" {
		return Response{}, &callFailure{code: "setup", message: "search query is empty"}
	}
	// music-lib v1.1.2 searches the first page only. Never claim a next page we
	// cannot fetch; offset is accepted for protocol compatibility.
	if req.Offset > 0 {
		return Response{More: false}, nil
	}
	switch req.Kind {
	case "tracks", "":
		songs, err := a.provider.Search(req.Query)
		if err != nil {
			return Response{}, providerError(err)
		}
		return Response{Tracks: tracks(songs), More: false}, nil
	case "albums":
		albums, err := a.provider.SearchAlbum(req.Query)
		if err != nil {
			return Response{}, providerError(err)
		}
		return Response{Albums: albumsFrom(albums), More: false}, nil
	case "playlists":
		pls, err := a.provider.SearchPlaylist(req.Query)
		if err != nil {
			return Response{}, providerError(err)
		}
		return Response{Playlists: playlists(pls), More: false}, nil
	case "artists":
		return Response{}, &callFailure{code: "unsupported", message: "NetEase artist search is not available in this adapter yet"}
	default:
		return Response{}, &callFailure{code: "unsupported", message: "unsupported search kind: " + req.Kind}
	}
}

func (a *adapter) stream(req Request) (Response, error) {
	if !validNumericID(req.ID) {
		return Response{}, &callFailure{code: "unavailable", message: "invalid NetEase song ID"}
	}
	song := songForID(req.ID)
	quality := audioQuality(req.Quality)
	u, err := a.provider.GetDownloadURLWithQuality(song, quality)
	if err != nil {
		return Response{}, providerError(err)
	}
	if strings.TrimSpace(u) == "" {
		return Response{}, &callFailure{code: "unavailable", message: "NetEase returned no playable URL"}
	}
	ext := strings.ToLower(strings.TrimPrefix(song.Ext, "."))
	if ext == "" {
		ext = "mp3"
	}
	if ext == "flac" {
		quality = "lossless"
	}
	return Response{Stream: &Stream{
		URL: u, Type: ext, Quality: quality, BitRate: song.Bitrate, Size: song.Size,
	}}, nil
}

func songForID(id string) *model.Song {
	return &model.Song{
		ID: id, Source: "netease", Extra: map[string]string{"song_id": id},
	}
}

func audioQuality(appQuality string) string {
	switch appQuality {
	case "lossless":
		return "lossless"
	case "high":
		return "higher"
	default:
		return "standard"
	}
}

func tracks(songs []model.Song) []Track {
	out := make([]Track, 0, len(songs))
	for _, s := range songs {
		id := strings.TrimSpace(s.ID)
		if id == "" {
			continue
		}
		// music-lib's Song.Artist is a display string, not a stable artist ID.
		// Leave artist IDs empty rather than fabricating navigation targets.
		names := splitArtists(s.Artist)
		artists := make([]Artist, 0, len(names))
		for _, name := range names {
			artists = append(artists, Artist{Name: name})
		}
		albumID := strings.TrimSpace(s.AlbumID)
		out = append(out, Track{
			ID:      id,
			Name:    s.Name,
			Artists: artists,
			Album: Album{
				ID:       albumID,
				Name:     s.Album,
				ImageURL: s.Cover,
			},
			Duration: int64(s.Duration) * 1000,
			URL:      s.Link,
			// Search already hides songs with no playback privilege. Mark VIP
			// results unavailable only when music-lib positively says invalid.
			Unavailable: s.IsInvalid,
		})
	}
	return out
}

func splitArtists(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == '、' || r == ',' || r == '/' || r == ';'
	})
}

func albumsFrom(items []model.Playlist) []Album {
	out := make([]Album, 0, len(items))
	for _, p := range items {
		if p.ID == "" {
			continue
		}
		out = append(out, Album{
			ID:       p.ID,
			Name:     p.Name,
			ImageURL: p.Cover,
			Artists:  []Artist{{Name: p.Creator}},
		})
	}
	return out
}

func playlists(items []model.Playlist) []Playlist {
	out := make([]Playlist, 0, len(items))
	for _, p := range items {
		if p.ID == "" {
			continue
		}
		out = append(out, Playlist{
			ID:          p.ID,
			Name:        p.Name,
			ImageURL:    p.Cover,
			Description: p.Description,
			Owner:       p.Creator,
			TrackCount:  p.TrackCount,
		})
	}
	return out
}

func validNumericID(id string) bool {
	if id == "" {
		return false
	}
	_, err := strconv.ParseInt(id, 10, 64)
	return err == nil
}

type callFailure struct {
	code    string
	message string
	cause   error
}

func (e *callFailure) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.code, e.message, e.cause)
	}
	return e.message
}

func (e *callFailure) Unwrap() error { return e.cause }

func providerError(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	code := ""
	switch {
	case strings.Contains(msg, "cookie"), strings.Contains(msg, "login"), strings.Contains(msg, "account"):
		code = "signIn"
	case strings.Contains(msg, "copyright"), strings.Contains(msg, " unavailable"),
		strings.Contains(msg, "no playable"), strings.Contains(msg, "quality"):
		code = "unavailable"
	case strings.Contains(msg, "not supported"), strings.Contains(msg, "unsupported"):
		code = "unsupported"
	}
	return &callFailure{code: code, message: safeProviderMessage(err), cause: err}
}

func safeProviderMessage(err error) string {
	msg := err.Error()
	// music-lib errors should not include cookies, but keep this boundary so a
	// future malformed request cannot echo credential material into the UI.
	for _, marker := range []string{"MUSIC_U=", "__csrf=", "Cookie:", "cookie="} {
		if i := strings.Index(msg, marker); i >= 0 {
			msg = msg[:i] + "[redacted]"
		}
	}
	if len(msg) > 500 {
		msg = msg[:500]
	}
	return msg
}
