package enrichment

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// ResolveUniqueArtist finds an MBID only when MusicBrainz has exactly one
// current artist whose name or alias matches the requested display name.
// Ambiguous names return ErrArtistIdentity rather than a popular guess.
func ResolveUniqueArtist(ctx context.Context, client HTTPDoer, userAgent, baseURL, name string) (CandidateIdentity, error) {
	name = strings.TrimSpace(name)
	if Normalize(name) == "" {
		return CandidateIdentity{}, ErrArtistIdentity
	}
	if baseURL == "" {
		baseURL = musicBrainzBaseURL
	}
	query := url.Values{
		"query":  {`artist:"` + strings.ReplaceAll(name, `"`, "") + `"`},
		"fmt":    {"json"},
		"limit":  {"20"},
		"offset": {"0"},
	}
	endpoint, err := providerURL(strings.TrimRight(baseURL, "/")+"/ws/2/artist", query)
	if err != nil {
		return CandidateIdentity{}, err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return CandidateIdentity{}, invalidProviderResponse("MusicBrainz", errors.New("invalid artist search request"))
	}
	identified, err := validateProviderUserAgent("MusicBrainz", userAgent)
	if err != nil {
		return CandidateIdentity{}, err
	}
	request.Header.Set("User-Agent", identified)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Artists []struct {
			ID             string `json:"id"`
			Name           string `json:"name"`
			Disambiguation string `json:"disambiguation"`
			Aliases        []struct {
				Name    string `json:"name"`
				Locale  string `json:"locale"`
				Primary bool   `json:"primary"`
			} `json:"aliases"`
		} `json:"artists"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return CandidateIdentity{}, err
	}
	seen := make(map[string]bool)
	var matches []CandidateIdentity
	for _, artist := range response.Artists {
		if !uuidPattern.MatchString(artist.ID) || seen[artist.ID] {
			continue
		}
		names := []string{artist.Name}
		for _, alias := range artist.Aliases {
			names = append(names, alias.Name)
		}
		exact := false
		for _, candidateName := range names {
			if Normalize(candidateName) == Normalize(name) {
				exact = true
				break
			}
		}
		if !exact {
			continue
		}
		seen[artist.ID] = true
		matches = append(matches, CandidateIdentity{ArtistMBID: artist.ID, Artist: artist.Name})
	}
	if len(matches) != 1 {
		return CandidateIdentity{}, ErrArtistIdentity
	}
	return matches[0], nil
}
