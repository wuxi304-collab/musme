package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Request is one plugin call. Cookie arrives through the child's environment,
// never as an argv value or in the request log.
type Request struct {
	Action  string `json:"action"`
	ID      string `json:"id,omitempty"`
	Query   string `json:"query,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Offset  int    `json:"offset,omitempty"`
	Quality string `json:"quality,omitempty"`
	// Cookie is passed over the child's stdin, never argv. It is not echoed.
	Cookie string `json:"cookie,omitempty"`
}

// Response uses the same JSON field names as MusMe's JavaScript plugin API.
// Exactly one result field is set for ordinary calls.
type Response struct {
	Tracks    []Track    `json:"tracks,omitempty"`
	Albums    []Album    `json:"albums,omitempty"`
	Artists   []Artist   `json:"artists,omitempty"`
	Playlists []Playlist `json:"playlists,omitempty"`
	More      bool       `json:"more,omitempty"`

	AlbumPage *AlbumPage `json:"albumPage,omitempty"`
	// Playlist itself carries tracks, matching music.Playlist.
	PlaylistPage *Playlist `json:"playlistPage,omitempty"`
	Browse       *Browse   `json:"browse,omitempty"`
	Lyrics       *Lyrics   `json:"lyrics,omitempty"`
	Stream       *Stream   `json:"stream,omitempty"`

	Error *CallError `json:"error,omitempty"`
}

type CallError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// Track mirrors music.Track. Source is deliberately omitted: MusMe stamps the
// plugin ID. IDs remain bare NetEase IDs because the source provides the name.
type Track struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Artists     []Artist `json:"artists,omitempty"`
	Album       Album    `json:"album"`
	Duration    int64    `json:"duration"`
	URL         string   `json:"url,omitempty"`
	Unavailable bool     `json:"unavailable,omitempty"`
}

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Album struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	ImageURL string   `json:"imageUrl,omitempty"`
	Artists  []Artist `json:"artists,omitempty"`
}

type Playlist struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	ImageURL    string  `json:"imageUrl,omitempty"`
	Description string  `json:"description,omitempty"`
	Owner       string  `json:"owner,omitempty"`
	TrackCount  int     `json:"trackCount,omitempty"`
	Tracks      []Track `json:"tracks,omitempty"`
}

type AlbumPage struct {
	Album  Album   `json:"album"`
	Tracks []Track `json:"tracks,omitempty"`
}

type Browse struct {
	Title    string    `json:"title,omitempty"`
	Subtitle string    `json:"subtitle,omitempty"`
	Sections []Section `json:"sections,omitempty"`
}

type Section struct {
	Title     string     `json:"title,omitempty"`
	Tracks    []Track    `json:"tracks,omitempty"`
	Albums    []Album    `json:"albums,omitempty"`
	Playlists []Playlist `json:"playlists,omitempty"`
}

type Lyrics struct {
	LRC    string `json:"lrc,omitempty"`
	Source string `json:"source,omitempty"`
}

type Stream struct {
	URL     string `json:"url"`
	Type    string `json:"type"`
	Quality string `json:"quality,omitempty"`
	BitRate int    `json:"bitRate,omitempty"`
	Size    int64  `json:"size,omitempty"`
}

func decodeRequest(r io.Reader) (Request, error) {
	dec := json.NewDecoder(io.LimitReader(r, 1<<20))
	var req Request
	if err := dec.Decode(&req); err != nil {
		return req, fmt.Errorf("invalid request: %w", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return req, errors.New("expected exactly one JSON request")
	}
	req.Action = strings.TrimSpace(req.Action)
	req.ID = strings.TrimSpace(req.ID)
	req.Query = strings.TrimSpace(req.Query)
	return req, nil
}
