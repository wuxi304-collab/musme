package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	enrich "musme/internal/enrichment"
	"musme/internal/local"
	"musme/internal/music"
)

// artistInfoState belongs to one exact source/artist pair. It never stores UI
// elements or contexts, and a generation prevents an old lookup from
// overwriting a later retry.
type artistInfoState struct {
	loading   bool
	attempted bool
	gen       uint64
	status    string
	err       string
	loaded    bool
}

func artistInfoKey(source, artistID string) string { return source + "\x00" + artistID }

func (a *app) artistInfoFor(source, artistID string) *artistInfoState {
	if a.artistInfo == nil {
		a.artistInfo = make(map[string]*artistInfoState)
	}
	key := artistInfoKey(source, artistID)
	state := a.artistInfo[key]
	if state == nil {
		state = &artistInfoState{}
		a.artistInfo[key] = state
	}
	return state
}

func (a *app) enrichArtistRequest(tr *music.Track, artist music.Artist, profile artistProfile) enrich.Request {
	req := enrich.Request{
		Identity: enrich.Identity{TrackID: "artist:" + artistInfoKey(tr.Source, artist.ID), ArtistID: artist.ID},
		Artist:   artist.Name,
		Artists:  []string{artist.Name},
		Language: a.settings.Language,
	}
	if req.Artist == "" && tr != nil {
		req.Artist = tr.ArtistNames()
	}
	if tr != nil {
		req.Title, req.Album = tr.Name, tr.Album.Name
	}
	// Reuse a previously audited local recording only when the artist credit
	// and ID agree. This supplies canonical MBIDs without scanning the library.
	if tr != nil && tr.Source == local.ID && a.vault.snapshot != nil {
		for _, track := range a.vault.snapshot.Tracks {
			for _, localArtist := range track.Track.Artists {
				if localArtist.ID == artist.ID && artist.ID != "" || sameArtistProfileName(localArtist.Name, artist.Name) {
					candidate := enrichmentRequest(track)
					if a.enrichment.store != nil {
						if merged, err := enrichmentRequestWithState(track, a.enrichment.store); err == nil {
							candidate = merged
						}
					}
					req.Identity.ArtistMBID = candidate.Identity.ArtistMBID
					req.Identity.ArtistQID = candidate.Identity.ArtistQID
					goto identified
				}
			}
		}
	}
identified:
	return profile.request(req)
}

func (a *app) ensureArtistInfo(tr *music.Track, artist music.Artist) {
	if tr == nil {
		return
	}
	if artist.ID == "" {
		if id, current, ok := currentArtistIdentity(tr); ok {
			artist = current
			if artist.ID == "" {
				artist.ID = id.id
			}
		}
	}
	if artist.ID == "" {
		artist.ID = "name:" + artistProfileKey(artist.Name)
	}
	if artist.Name == "" {
		artist.Name = tr.ArtistNames()
	}
	if artist.Name == "" {
		return
	}
	state := a.artistInfoFor(tr.Source, artist.ID)
	if state.attempted || state.loading {
		return
	}
	profile, ok := a.profileFor(artist.Name)
	if ok && profile.QID != "" && len(profile.Genres) > 0 && len(a.portraitsForTrack(tr)) > 0 {
		state.attempted = true
		return
	}
	state.attempted = true
	a.refreshArtistInfo(tr, artist)
}

func (a *app) refreshArtistInfo(tr *music.Track, artist music.Artist) {
	if tr == nil || artist.ID == "" {
		return
	}
	state := a.artistInfoFor(tr.Source, artist.ID)
	if state.loading {
		return
	}
	state.attempted = true
	if a.enrichmentOffline() {
		state.err = T("Offline. Saved artist information is still available.")
		return
	}
	if !a.settings.EnrichmentEnabled {
		state.err = T("Turn on Allow Online Enrichment in Settings to fetch artist details.")
		return
	}
	profile, _ := a.profileFor(artist.Name)
	req := a.enrichArtistRequest(tr, artist, profile)
	service := a.enrichment.service
	store := a.enrichment.store
	gallery := a.enrichment.gallery
	offline := a.enrichmentOffline()
	state.loading, state.err, state.status = true, "", T("Loading biography and photos…")
	state.gen++
	gen := state.gen
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		if service == nil {
			var err error
			service, store, err = makeEnrichmentService()
			if err != nil {
				a.finishArtistInfo(tr.Source, artist.ID, gen, err)
				return
			}
			service.SetOffline(offline)
		}
		if service == nil {
			a.finishArtistInfo(tr.Source, artist.ID, gen, errors.New("enrichment service unavailable"))
			return
		}
		if store != nil && a.enrichment.store == nil {
			a.post(func() { a.enrichment.service, a.enrichment.store = service, store })
		}
		var galleryPool *enrich.Pool
		if gallery != nil {
			galleryPool = gallery
		} else if pool, galleryErr := makeEnrichmentGallery(); galleryErr == nil {
			galleryPool = pool
			a.post(func() {
				if a.enrichment.gallery == nil {
					a.enrichment.gallery = pool
				}
			})
		}
		req.IncludeBiography = true
		var err error
		if req.Identity.ArtistMBID == "" && req.Identity.ArtistQID == "" {
			candidate, resolveErr := enrich.ResolveUniqueArtist(ctx, enrich.NewHTTPClient(20*time.Second, 2<<20, false, nil), "musme/2.0 (https://github.com/egoist/mygo-music)", "https://musicbrainz.org", req.Artist)
			if resolveErr != nil {
				err = resolveErr
			} else {
				req.Identity.ArtistMBID = candidate.ArtistMBID
				if req.Artist == "" {
					req.Artist = candidate.Artist
				}
			}
		}
		var profileErr error
		var result enrich.Result[enrich.ArtistProfile]
		if err == nil {
			result, profileErr = service.ArtistProfile(ctx, req)
		} else {
			profileErr = err
		}
		if profileErr == nil && result.Found && result.Match.Decision == enrich.AutoApply {
			data := result.Data
			req.Identity.ArtistQID = firstNonEmpty(data.QID, req.Identity.ArtistQID)
			// The resolver and profile provider only return an exact MBID.
			saved := mergeArtistProfile(profile, data, result.Provenance.SourceURL, time.Now())
			saved.Name = firstNonEmpty(artist.Name, saved.Name)
			saved.Aliases = appendUniqueStrings(saved.Aliases, profile.Aliases, []string{profile.Name, data.Name, artist.Name})
			profileErr = saveArtistProfile(saved)
		} else if profileErr == nil {
			profileErr = enrich.ErrArtistIdentity
		}
		// A biography failure must not prevent an exact QID/MBID from finding
		// photos. Keep the two results separate and report both honestly.
		var imported, failed int
		var imageErr error
		if req.Identity.ArtistQID != "" || req.Identity.ArtistMBID != "" {
			var answers []enrich.Answer[enrich.ArtistImage]
			answers, imageErr = service.ArtistImageSet(ctx, req)
			if imageErr != nil {
				failed++
			} else if galleryPool != nil {
				client := enrich.NewHTTPClient(20*time.Second, 8<<20, false, nil)
				for _, answer := range answers {
					if imported >= 12 {
						break
					}
					if answer.Data.URL == "" || answer.Provenance.Provider == "" {
						continue
					}
					already := false
					for _, image := range galleryPool.List(tr.Source, artist.ID) {
						if image.URL == answer.Data.URL {
							already = true
							break
						}
					}
					if already {
						continue
					}
					if _, cacheErr := enrich.CacheArtistImage(ctx, client, galleryPool, tr.Source, artist.ID, answer.Provenance.Provider, answer.Data); cacheErr != nil {
						failed++
					} else {
						imported++
					}
				}
			}
		}
		hadPhotos := galleryPool != nil && len(galleryPool.List(tr.Source, artist.ID)) > 0
		if profileErr == nil && imageErr == nil && failed > 0 && imported == 0 && !hadPhotos {
			imageErr = errors.New("photos could not be downloaded")
		}
		a.post(func() {
			current := a.artistInfoFor(tr.Source, artist.ID)
			if current.gen != gen {
				return
			}
			current.loading = false
			current.loaded = profileErr == nil || imported > 0 || hadPhotos
			switch {
			case profileErr != nil:
				current.err = a.artistInfoError(profileErr)
				if imported > 0 || hadPhotos {
					current.status = T("Photos updated. Biography could not be refreshed.")
				}
			case imageErr != nil:
				current.err = a.artistInfoError(imageErr)
			case failed > 0:
				current.status = T("Profile updated. Some photos could not be downloaded.")
			default:
				current.err = ""
				current.status = ""
			}
			a.profiles.checked = time.Time{}
			a.loadArtistProfiles()
			a.redraw()
		})
	}()
}

func (a *app) finishArtistInfo(source, artistID string, gen uint64, err error) {
	a.post(func() {
		state := a.artistInfoFor(source, artistID)
		if state.gen != gen {
			return
		}
		state.loading = false
		state.err = a.artistInfoError(err)
		a.redraw()
	})
}

func (a *app) artistInfoError(err error) string {
	var providerErr *enrich.ProviderError
	if errors.As(err, &providerErr) {
		switch providerErr.Kind {
		case enrich.ErrorNotFound:
			return T("No verified biography or photos were found for this exact artist.")
		case enrich.ErrorRateLimited:
			return T("The source is busy. Try again in a moment.")
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return T("The request timed out. Saved information is still available; try again.")
	}
	return T("Couldn't load more artist details. Check the connection and try again.")
}

func appendUniqueStrings(values ...[]string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, group := range values {
		for _, value := range group {
			value = strings.TrimSpace(value)
			key := artistProfileKey(value)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, value)
		}
	}
	return out
}

type artistFact struct {
	label string
	value string
}

// artistInfoPanel is shared by the ordinary artist page and Cinema. It reads
// saved facts immediately; network work starts only from its explicit button.
func (a *app) artistInfoPanel(c *ui.Context, source string, artist music.Artist, tr *music.Track, dark bool) {
	if artist.ID == "" {
		if tr != nil {
			if id, current, ok := currentArtistIdentity(tr); ok {
				artist = current
				if artist.ID == "" {
					artist.ID = id.id
				}
			}
		}
		if artist.ID == "" && artist.Name != "" {
			artist.ID = "name:" + artistProfileKey(artist.Name)
		}
	}
	if artist.ID == "" || artist.Name == "" && tr == nil {
		return
	}
	if artist.Name == "" {
		artist.Name = tr.ArtistNames()
	}
	state := a.artistInfoFor(source, artist.ID)
	profile, _ := a.profileFor(artist.Name)
	text, muted := a.galleryText(dark), a.galleryMuted(dark)
	accent := a.pal.accent
	if dark {
		accent = cinemaCopper
	}
	view := ui.Column(c.Key("artist-facts-" + source + "-" + artist.ID)).WidthPercent(100).MinWidth(0).Gap(5)
	view.Children(func() {
		bio := strings.TrimSpace(profile.Biography)
		if bio == "" {
			bio = strings.TrimSpace(profile.Description)
		}
		if bio != "" {
			ui.Text(c, bio).FontSize(12.5).TextColor(muted).MaxLines(2).LineHeight(1.5)
		}
		facts := artistFacts(profile)
		var summary []string
		for _, fact := range facts {
			if fact.label == T("Born") || fact.label == T("Country") {
				summary = append(summary, fact.value)
			}
		}
		if len(summary) > 0 {
			ui.Text(c, strings.Join(summary, " · ")).FontSize(11).TextColor(text.Alpha(0.55)).MaxLines(1)
		}
		hasFullProfile := len(facts) > 0 || profile.SourceURL != ""
		var fullProfile ui.CollapsibleParts
		if hasFullProfile {
			open := ui.Local(view, "full-profile", func() *bool { return new(bool) })
			fullProfile = ui.CollapsibleBase(c.Key("artist-full-profile"), *open)
		}
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			label := T("More photos & info")
			if state.loading {
				label = T("Loading…")
			}
			button := pillButton(c.Key("refresh-artist-info"), iconGlobe, label, accent.Alpha(0.12), accent)
			button.Height(34).Disabled(state.loading)
			if button.Clicked() && tr != nil {
				a.refreshArtistInfo(tr, artist)
			}
			if hasFullProfile {
				fullProfile.Trigger.AlignItems(ui.Center).MinHeight(34).Children(func() {
					ui.Text(c, T("Full profile and sources")).FontSize(11).FontWeight(650).TextColor(accent)
					ui.Icon(c, iconDown).Size(11, 11).TextColor(accent)
				})
			}
		})
		if hasFullProfile {
			fullProfile.Panel(func() {
				ui.Column(c).Gap(6).Padding(4, 0, 2, 0).Children(func() {
					for _, fact := range facts {
						ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
							ui.Text(c, fact.label).FontSize(10.5).FontWeight(700).TextColor(text.Alpha(0.55)).Width(68).Shrink(0)
							ui.Text(c, fact.value).FontSize(11.5).TextColor(text.Alpha(0.82)).Grow(1).Shrink(1).MinWidth(0).LineHeight(1.45)
						})
					}
					if profile.Website != "" {
						ui.Link(c, T("Official website"), profile.Website).FontSize(11).TextColor(accent)
					}
					if profile.SourceURL != "" {
						ui.Link(c, T("View source"), profile.SourceURL).FontSize(11).TextColor(accent)
					}
				})
			})
		}
		if state.err != "" {
			ui.Text(c, state.err).FontSize(11).TextColor(ui.Hex("#E0A37A")).MaxLines(2).LineHeight(1.4)
		} else if state.status != "" {
			ui.Text(c, state.status).FontSize(11).TextColor(muted).MaxLines(2)
		}
	})
}

func artistFacts(profile artistProfile) []artistFact {
	var facts []artistFact
	add := func(label, value string) {
		if value = strings.TrimSpace(value); value != "" {
			facts = append(facts, artistFact{label, value})
		}
	}
	add(T("Born"), profile.Born)
	if profile.Died != "" {
		add(T("Died"), profile.Died)
	}
	add(T("Country"), profile.Country)
	add(T("Genres"), strings.Join(profile.Genres, " / "))
	add(T("Occupations"), strings.Join(profile.Occupations, " / "))
	add(T("Instruments"), strings.Join(profile.Instruments, " / "))
	active := profile.ActiveFrom
	if profile.ActiveTo != "" {
		active += "–" + profile.ActiveTo
	}
	add(T("Years active"), active)
	return facts
}
