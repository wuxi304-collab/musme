package local

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"

	"musme/internal/i18n"
	"musme/internal/music"
)

// ErrNoMatchingTracks means a playlist file held no path to a track in the
// local catalog. Nothing was created for it.
var ErrNoMatchingTracks = errors.New("no playlist entries match the local library")

// ImportPlaylistResult reports what an import kept and what it left out.
// Entries counts resource lines, not comments or EXTINF directives.
type ImportPlaylistResult struct {
	Playlist *music.Playlist
	Entries  int
	Added    int
	Skipped  int
}

// ExportPlaylistResult reports the tracks written and the stored IDs that had
// no available local file to write.
type ExportPlaylistResult struct {
	Path    string
	Tracks  int
	Skipped int
}

// ImportPlaylistFile creates one playlist from an M3U/M3U8 file. Relative
// paths are resolved beside the playlist. Only paths already in the local
// catalog are accepted: a song with the same title elsewhere is not a match.
// The app's playlists do not repeat a track, so later occurrences are skipped.
func (s *Source) ImportPlaylistFile(path string) (ImportPlaylistResult, error) {
	var result ImportPlaylistResult
	data, err := os.ReadFile(path)
	if err != nil {
		return result, err
	}

	base := filepath.Dir(path)
	cat := s.cat.Load()
	byPath := playlistPathIndex(cat)
	seen := make(map[string]bool)
	var ids []string
	for _, line := range playlistLines(data) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		result.Entries++
		location, ok := playlistResourcePath(line, base)
		if !ok {
			// Remote URLs and malformed URIs cannot be imported into the
			// local source.
			result.Skipped++
			continue
		}
		it := byPath[playlistPathKey(location)]
		if it == nil || it.Ghost || it.Path == "" || seen[it.id] {
			result.Skipped++
			continue
		}
		seen[it.id] = true
		ids = append(ids, it.id)
	}
	if len(ids) == 0 {
		return result, ErrNoMatchingTracks
	}

	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	name = strings.TrimSpace(name)
	if name == "" {
		name = i18n.T("Imported Playlist")
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return result, err
	}
	id := hex.EncodeToString(random[:])
	err = s.change(func() error {
		s.lib.Playlists = append(s.lib.Playlists, playlist{ID: id, Name: name, Tracks: ids})
		return nil
	}, true)
	if err != nil {
		return result, err
	}

	tracks := cat.resolve(ids)
	result.Added = len(ids)
	result.Skipped = result.Entries - result.Added
	result.Playlist = &music.Playlist{
		ID:         id,
		Name:       name,
		Mine:       true,
		TrackCount: len(ids),
		Tracks:     tracks,
	}
	return result, nil
}

// ExportPlaylistFile writes a UTF-8 M3U8 playlist. Paths are relative to the
// exported file when both locations share a drive; unavailable tracks are
// counted and omitted rather than replaced with another song.
func (s *Source) ExportPlaylistFile(id, path string) (ExportPlaylistResult, error) {
	s.mu.RLock()
	p := s.lib.playlist(id)
	var name string
	var ids []string
	if p != nil {
		name, ids = p.Name, append([]string(nil), p.Tracks...)
	}
	s.mu.RUnlock()
	if p == nil {
		return ExportPlaylistResult{}, noPlaylist(id)
	}

	cat := s.cat.Load()
	dir := filepath.Dir(path)
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	if name = strings.TrimSpace(name); name != "" && !strings.ContainsAny(name, "\r\n") {
		b.WriteString("#PLAYLIST:")
		b.WriteString(name)
		b.WriteByte('\n')
	}

	result := ExportPlaylistResult{Path: path}
	for _, trackID := range ids {
		it, ok := cat.byID[trackID]
		if !ok || it.Ghost || it.Path == "" || strings.ContainsAny(it.Path, "\r\n") {
			result.Skipped++
			continue
		}
		location := it.Path
		if rel, err := filepath.Rel(dir, it.Path); err == nil {
			location = rel
		}
		location = filepath.ToSlash(location)
		if strings.HasPrefix(location, "#") {
			location = "./" + location
		}

		seconds := it.Duration / 1000
		fmt.Fprintf(&b, "#EXTINF:%d,%s - %s\n", seconds, playlistText(it.Artist), playlistText(it.Title))
		b.WriteString(location)
		b.WriteByte('\n')
		result.Tracks++
	}
	if err := writeAtomic(path, []byte(b.String())); err != nil {
		return result, err
	}
	return result, nil
}

// playlistLines decodes the legacy encodings found in Windows M3U files and
// returns resource lines and directives alike, in file order.
func playlistLines(data []byte) []string {
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	text := string(data)
	if !utf8.Valid(data) {
		if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(data); err == nil && utf8.Valid(decoded) && !bytes.ContainsRune(decoded, utf8.RuneError) {
			text = string(decoded)
		} else {
			// Keep the original bytes in the Go string. A Unix path can still
			// match them; on Windows an unsupported legacy code page may not.
			text = string(data)
		}
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(strings.TrimSuffix(lines[i], "\r"))
	}
	return lines
}

// playlistResourcePath turns one non-comment line into a local absolute path.
// The second result is false for remote URLs and malformed URIs.
func playlistResourcePath(line, base string) (string, bool) {
	if filepath.IsAbs(line) {
		return cleanPath(line), true
	}
	if strings.HasPrefix(strings.ToLower(line), "file:") {
		u, err := url.Parse(line)
		if err != nil || u.Scheme != "file" || u.Host != "" && u.Host != "localhost" || u.Path == "" {
			return "", false
		}
		path, err := url.PathUnescape(u.Path)
		if err != nil {
			return "", false
		}
		if runtime.GOOS == "windows" {
			path = strings.TrimPrefix(path, "/")
		}
		return cleanPath(filepath.FromSlash(path)), true
	}
	if u, err := url.Parse(line); err == nil && u.IsAbs() {
		return "", false
	}

	path := filepath.FromSlash(line)
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	return cleanPath(path), true
}

// playlistPathIndex allows the common Windows and macOS case differences
// between a playlist and the indexed path, while still requiring the same
// file location.
func playlistPathIndex(cat *catalog) map[string]*item {
	index := make(map[string]*item, len(cat.items))
	for _, it := range cat.items {
		index[it.Path] = it
		index[playlistPathKey(it.Path)] = it
	}
	return index
}

func playlistPathKey(path string) string {
	path = cleanPath(path)
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(path)
	}
	return path
}

func playlistText(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
