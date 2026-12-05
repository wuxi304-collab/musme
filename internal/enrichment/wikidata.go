package enrichment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const wikidataProductionURL = "https://www.wikidata.org"

var (
	mediaWikiUserAgentPattern = regexp.MustCompile(`(?i)^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._+-]*\s+\(([^()\r\n]+)\)$`)
	mediaWikiEmailPattern     = regexp.MustCompile(`(?i)^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	wikidataQIDPattern        = regexp.MustCompile(`^Q[1-9][0-9]*$`)
	wikidataTimePattern       = regexp.MustCompile(`^([+-]?[0-9]{4,}-[0-9]{2}-[0-9]{2})T`)
)

type WikidataProvider struct {
	baseURL            string
	musicBrainzBaseURL string
	userAgent          string
}

var _ ArtistProfileProvider = (*WikidataProvider)(nil)

func NewWikidataProvider(userAgent string) (*WikidataProvider, error) {
	identified, err := validateMediaWikiUserAgent(userAgent)
	if err != nil {
		return nil, err
	}
	return &WikidataProvider{
		baseURL: wikidataProductionURL, musicBrainzBaseURL: musicBrainzBaseURL, userAgent: identified,
	}, nil
}

func (p *WikidataProvider) Info() ProviderInfo {
	return ProviderInfo{Name: "Wikidata", Requirements: []Requirement{}}
}

func (p *WikidataProvider) ArtistProfile(ctx context.Context, req Request, client HTTPDoer) (Answer[ArtistProfile], error) {
	qid, err := artistWikidataQID(ctx, client, p.baseURL, p.musicBrainzBaseURL, p.userAgent, "Wikidata", req)
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	entity, err := fetchWikidataEntity(ctx, client, p.baseURL, p.userAgent, "Wikidata", qid, "claims|labels|descriptions")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}

	name := localizedWikidataText(entity.Labels, "en", "zh")
	description := localizedWikidataText(entity.Descriptions, "en", "zh")
	if req.IncludeBiography {
		name = localizedWikidataText(entity.Labels, "zh", "en")
		description = localizedWikidataText(entity.Descriptions, "zh", "en")
	}
	born, err := wikidataBirthDate(entity, "Wikidata")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	labelLanguage, fallbackLanguage := "en", "zh"
	if req.IncludeBiography {
		labelLanguage, fallbackLanguage = "zh", "en"
	}
	labels, err := p.claimLabels(ctx, client, entity, labelLanguage, fallbackLanguage, "P27", "P136", "P106", "P1303")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	if name == "" && description == "" && born == "" && labels.first("P27") == "" {
		return Answer[ArtistProfile]{}, invalidProviderResponse("Wikidata", errors.New("incomplete Wikidata profile"))
	}
	sourcePage := wikidataEntityPage(qid)
	died, err := wikidataDateClaim(entity, "P570", "Wikidata")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	activeFrom, err := wikidataDateClaim(entity, "P2031", "Wikidata")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	activeTo, err := wikidataDateClaim(entity, "P2032", "Wikidata")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	website, err := wikidataURLClaim(entity, "P856")
	if err != nil {
		return Answer[ArtistProfile]{}, err
	}
	biography := description
	if req.IncludeBiography {
		if extract, page, err := p.wikipediaExtract(ctx, client, qid, req.Language); err == nil && extract != "" {
			biography, sourcePage = extract, page
		}
	}
	return Answer[ArtistProfile]{
		Data: ArtistProfile{
			Name: name, Biography: biography, Description: description,
			Born: born, Died: died, Country: labels.first("P27"),
			Genres: labels.values("P136"), Occupations: labels.values("P106"), Instruments: labels.values("P1303"),
			ActiveFrom: activeFrom, ActiveTo: activeTo, Website: website,
			SourcePage: sourcePage, QID: qid,
		},
		Candidate: CandidateIdentity{ArtistMBID: req.Identity.ArtistMBID, ArtistQID: qid, Artist: name},
		Provenance: Provenance{
			Provider:  "Wikidata",
			SourceURL: sourcePage,
		},
		AnswersRequest: true,
	}, nil
}

// claimLabels resolves country, genre, occupation and instrument claims in
// one request. Values keep their Wikidata order and omit missing labels.
func (p *WikidataProvider) claimLabels(ctx context.Context, client HTTPDoer, entity wikidataEntity, language, fallbackLanguage string, properties ...string) (wikidataClaimLabels, error) {
	result := make(wikidataClaimLabels)
	seen := make(map[string]bool)
	var ids []string
	for _, property := range properties {
		values, err := wikidataClaimValues(entity, property, "wikibase-entityid")
		if err != nil {
			return nil, invalidProviderResponse("Wikidata", err)
		}
		for _, raw := range values {
			id, present, err := decodeWikidataCountryID(raw)
			if err != nil {
				return nil, invalidProviderResponse("Wikidata", err)
			}
			if !present {
				continue
			}
			result[property] = append(result[property], id)
			if !seen[id] && len(ids) < 50 {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return result, nil
	}
	labels, err := fetchWikidataLabels(ctx, client, p.baseURL, p.userAgent, "Wikidata", ids)
	if err != nil {
		return nil, err
	}
	for property, qids := range result {
		resolved := make([]string, 0, len(qids))
		for _, qid := range qids {
			if label := localizedWikidataText(labels[qid], language, fallbackLanguage); label != "" {
				resolved = append(resolved, label)
			}
		}
		result[property] = resolved
	}
	return result, nil
}

type wikidataClaimLabels map[string][]string

func (l wikidataClaimLabels) values(property string) []string {
	return append([]string(nil), l[property]...)
}

func (l wikidataClaimLabels) first(property string) string {
	if values := l[property]; len(values) > 0 {
		return values[0]
	}
	return ""
}

type mediaWikiAPIError struct {
	Code string `json:"code"`
	Info string `json:"info"`
}

type wikidataText struct {
	Language string `json:"language"`
	Value    string `json:"value"`
}

type wikidataValue struct {
	Type  string          `json:"type"`
	Value json.RawMessage `json:"value"`
}

type wikidataSnak struct {
	Snaktype  string         `json:"snaktype"`
	Property  string         `json:"property"`
	Datavalue *wikidataValue `json:"datavalue"`
}

type wikidataClaim struct {
	Mainsnak wikidataSnak `json:"mainsnak"`
}

type wikidataEntity struct {
	ID           string                     `json:"id"`
	Type         string                     `json:"type"`
	Missing      *string                    `json:"missing"`
	Labels       map[string]wikidataText    `json:"labels"`
	Descriptions map[string]wikidataText    `json:"descriptions"`
	Sitelinks    map[string]wikidataSite    `json:"sitelinks"`
	Claims       map[string][]wikidataClaim `json:"claims"`
}

type wikidataSite struct {
	Site  string `json:"site"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

func validateMediaWikiUserAgent(value string) (string, error) {
	value = strings.TrimSpace(value)
	match := mediaWikiUserAgentPattern.FindStringSubmatch(value)
	if match == nil {
		return "", errors.New("enrichment: Wikimedia requires an identified application/version User-Agent with contact")
	}
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return "", errors.New("enrichment: Wikimedia User-Agent must be ASCII")
		}
	}
	contact := strings.TrimSpace(match[1])
	if mediaWikiEmailPattern.MatchString(contact) {
		return value, nil
	}
	parsed, err := url.Parse(contact)
	if err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != "" && parsed.User == nil {
		return value, nil
	}
	return "", errors.New("enrichment: Wikimedia User-Agent contact must be an email address or HTTP(S) URL")
}

func requireArtistMBID(provider string, req Request) error {
	if !uuidPattern.MatchString(req.Identity.ArtistMBID) {
		return invalidProviderResponse(provider, errors.New("a valid artist MBID is required"))
	}
	return nil
}

// artistWikidataQID prefers a previously resolved QID. The app only stores a
// QID after an exact artist-name match; a caller-supplied QID is still checked
// against a returned label before anything is attributed to the local artist.
func artistWikidataQID(ctx context.Context, client HTTPDoer, wikidataBase, musicBrainzBase, userAgent, provider string, req Request) (string, error) {
	if qid := strings.TrimSpace(req.Identity.ArtistQID); qid != "" {
		if !wikidataQIDPattern.MatchString(qid) {
			return "", invalidProviderResponse(provider, errors.New("invalid artist Wikidata QID"))
		}
		if req.Identity.ArtistMBID != "" {
			if err := requireArtistMBID(provider, req); err != nil {
				return "", err
			}
		}
		return qid, nil
	}
	if err := requireArtistMBID(provider, req); err != nil {
		return "", err
	}
	return resolveWikidataQID(ctx, client, musicBrainzBase, userAgent, provider, req.Identity.ArtistMBID)
}

type musicBrainzArtistRelation struct {
	Type string `json:"type"`
	URL  *struct {
		Resource string `json:"resource"`
	} `json:"url"`
}

func resolveWikidataQID(ctx context.Context, client HTTPDoer, baseURL, userAgent, provider, artistMBID string) (string, error) {
	request, _, err := newMusicBrainzJSONRequest(baseURL, userAgent, "artist", artistMBID, "url-rels")
	if err != nil {
		return "", err
	}
	var response struct {
		ID        string                      `json:"id"`
		Relations []musicBrainzArtistRelation `json:"relations"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return "", err
	}
	if response.ID == "" || response.ID != strings.TrimSpace(response.ID) || !sameID(response.ID, artistMBID) {
		return "", invalidProviderResponse(provider, errors.New("MusicBrainz returned a different or missing artist MBID"))
	}
	qid := ""
	for _, relation := range response.Relations {
		if relation.Type != "wikidata" {
			continue
		}
		if relation.URL == nil {
			return "", invalidProviderResponse(provider, errors.New("Wikidata relation has no URL"))
		}
		candidate, err := wikidataQIDFromRelationURL(relation.URL.Resource)
		if err != nil {
			return "", invalidProviderResponse(provider, err)
		}
		if qid != "" && qid != candidate {
			return "", invalidProviderResponse(provider, errors.New("MusicBrainz returned contradictory Wikidata relations"))
		}
		qid = candidate
	}
	if qid == "" {
		return "", &ProviderError{Provider: provider, Kind: ErrorNotFound, Err: errors.New("artist has no Wikidata relation")}
	}
	return qid, nil
}

func wikidataQIDFromRelationURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host != "www.wikidata.org" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("invalid Wikidata relation URL")
	}
	id, ok := strings.CutPrefix(parsed.Path, "/wiki/")
	if !ok || strings.Contains(id, "/") || !wikidataQIDPattern.MatchString(id) {
		return "", errors.New("invalid Wikidata relation QID")
	}
	return id, nil
}

func fetchWikidataEntity(ctx context.Context, client HTTPDoer, baseURL, userAgent, provider, id, props string) (wikidataEntity, error) {
	query := url.Values{
		"action":    {"wbgetentities"},
		"ids":       {id},
		"props":     {props},
		"languages": {"en|zh"},
		"format":    {"json"},
	}
	endpoint, err := providerURL(strings.TrimRight(baseURL, "/")+"/w/api.php", query)
	if err != nil {
		return wikidataEntity{}, err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return wikidataEntity{}, invalidProviderResponse(provider, errors.New("invalid Wikidata request"))
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Error    *mediaWikiAPIError        `json:"error"`
		Entities map[string]wikidataEntity `json:"entities"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return wikidataEntity{}, err
	}
	if response.Error != nil {
		return wikidataEntity{}, invalidProviderResponse(provider, errors.New("Wikidata API error"))
	}
	entity, ok := response.Entities[id]
	if !ok {
		return wikidataEntity{}, invalidProviderResponse(provider, errors.New("Wikidata response omits the requested entity"))
	}
	if entity.Missing != nil {
		return wikidataEntity{}, &ProviderError{Provider: provider, Kind: ErrorNotFound, Err: errors.New("Wikidata entity not found")}
	}
	if entity.ID == "" || entity.ID != id || entity.Type != "" && entity.Type != "item" {
		return wikidataEntity{}, invalidProviderResponse(provider, errors.New("Wikidata response has a different entity identity"))
	}
	return entity, nil
}

func fetchWikidataLabels(ctx context.Context, client HTTPDoer, baseURL, userAgent, provider string, ids []string) (map[string]map[string]wikidataText, error) {
	query := url.Values{
		"action":    {"wbgetentities"},
		"ids":       {strings.Join(ids, "|")},
		"props":     {"labels"},
		"languages": {"en|zh"},
		"format":    {"json"},
	}
	endpoint, err := providerURL(strings.TrimRight(baseURL, "/")+"/w/api.php", query)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, invalidProviderResponse(provider, errors.New("invalid Wikidata label request"))
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Error    *mediaWikiAPIError        `json:"error"`
		Entities map[string]wikidataEntity `json:"entities"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return nil, invalidProviderResponse(provider, errors.New("Wikidata label API error"))
	}
	if response.Entities == nil {
		return nil, invalidProviderResponse(provider, errors.New("Wikidata label response omits entities"))
	}
	labels := make(map[string]map[string]wikidataText, len(response.Entities))
	for key, entity := range response.Entities {
		if entity.Missing != nil {
			continue
		}
		if entity.ID == "" || !sameID(entity.ID, key) {
			return nil, invalidProviderResponse(provider, errors.New("Wikidata label response has a different entity identity"))
		}
		labels[key] = entity.Labels
	}
	return labels, nil
}

func localizedWikidataText(texts map[string]wikidataText, languages ...string) string {
	for _, language := range languages {
		if text := strings.TrimSpace(texts[language].Value); text != "" {
			return text
		}
	}
	return ""
}

func wikidataClaimValues(entity wikidataEntity, property, valueType string) ([]json.RawMessage, error) {
	claims, exists := entity.Claims[property]
	if !exists {
		return nil, nil
	}
	values := make([]json.RawMessage, 0, len(claims))
	for _, claim := range claims {
		snak := claim.Mainsnak
		if snak.Snaktype == "novalue" || snak.Snaktype == "somevalue" {
			continue
		}
		if snak.Snaktype != "" && snak.Snaktype != "value" {
			return nil, errors.New("unsupported Wikidata claim snak type")
		}
		if snak.Datavalue == nil || snak.Datavalue.Type != valueType || len(snak.Datavalue.Value) == 0 || string(snak.Datavalue.Value) == "null" {
			return nil, errors.New("incomplete Wikidata claim value")
		}
		values = append(values, snak.Datavalue.Value)
	}
	return values, nil
}

func wikidataBirthDate(entity wikidataEntity, provider string) (string, error) {
	return wikidataDateClaim(entity, "P569", provider)
}

func wikidataDateClaim(entity wikidataEntity, property, provider string) (string, error) {
	values, err := wikidataClaimValues(entity, property, "time")
	if err != nil {
		return "", invalidProviderResponse(provider, err)
	}
	for _, raw := range values {
		var value struct {
			Time      string `json:"time"`
			Precision int    `json:"precision"`
		}
		if err := json.Unmarshal(raw, &value); err != nil {
			return "", invalidProviderResponse(provider, errors.New("invalid Wikidata date"))
		}
		match := wikidataTimePattern.FindStringSubmatch(value.Time)
		if match == nil {
			return "", invalidProviderResponse(provider, errors.New("invalid Wikidata date"))
		}
		date := strings.TrimPrefix(match[1], "+")
		if _, err := time.Parse("2006-01-02", date); err != nil {
			if value.Precision >= 9 && len(date) >= 4 {
				return date[:4], nil
			}
			return "", invalidProviderResponse(provider, errors.New("invalid Wikidata date"))
		}
		return date, nil
	}
	return "", nil
}

func wikidataURLClaim(entity wikidataEntity, property string) (string, error) {
	values, err := wikidataClaimValues(entity, property, "string")
	if err != nil {
		return "", invalidProviderResponse("Wikidata", err)
	}
	for _, raw := range values {
		var website string
		if err := json.Unmarshal(raw, &website); err != nil {
			return "", invalidProviderResponse("Wikidata", errors.New("invalid Wikidata website"))
		}
		parsed, err := url.Parse(strings.TrimSpace(website))
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
			continue
		}
		return parsed.String(), nil
	}
	return "", nil
}

// wikipediaExtract follows the exact entity's sitelink. It is deliberately
// best-effort: a missing article must not discard structured artist facts.
func (p *WikidataProvider) wikipediaExtract(ctx context.Context, client HTTPDoer, qid, language string) (string, string, error) {
	entity, err := fetchWikidataEntity(ctx, client, p.baseURL, p.userAgent, "Wikidata", qid, "sitelinks")
	if err != nil {
		return "", "", err
	}
	languages := []string{"zh", "en"}
	if strings.HasPrefix(strings.ToLower(language), "zh") {
		languages = []string{"zh", "en"}
	} else if language != "" {
		languages = []string{strings.ToLower(language), "en"}
	}
	var site wikidataSite
	for _, lang := range languages {
		if candidate := entity.Sitelinks[lang+"wiki"]; strings.TrimSpace(candidate.Title) != "" {
			site = candidate
			break
		}
	}
	if site.Title == "" {
		return "", "", &ProviderError{Provider: "Wikipedia", Kind: ErrorNotFound, Err: errors.New("artist has no Wikipedia article")}
	}
	lang := strings.TrimSuffix(site.Site, "wiki")
	if lang == "" {
		lang = languages[0]
	}
	base := "https://" + lang + ".wikipedia.org"
	query := url.Values{
		"action":      {"query"},
		"prop":        {"extracts|info"},
		"exintro":     {"1"},
		"explaintext": {"1"},
		"inprop":      {"url"},
		"redirects":   {"1"},
		"titles":      {site.Title},
		"format":      {"json"},
	}
	endpoint, err := providerURL(base+"/w/api.php", query)
	if err != nil {
		return "", "", err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return "", "", invalidProviderResponse("Wikipedia", errors.New("invalid Wikipedia request"))
	}
	request.Header.Set("User-Agent", p.userAgent)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Error *mediaWikiAPIError `json:"error"`
		Query *struct {
			Pages map[string]struct {
				Extract string `json:"extract"`
				FullURL string `json:"fullurl"`
				Missing *bool  `json:"missing"`
				Title   string `json:"title"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return "", "", err
	}
	if response.Error != nil || response.Query == nil {
		return "", "", invalidProviderResponse("Wikipedia", errors.New("Wikipedia API error"))
	}
	for _, page := range response.Query.Pages {
		text := strings.TrimSpace(page.Extract)
		if page.Missing != nil || text == "" {
			continue
		}
		if page.FullURL != "" {
			return text, page.FullURL, nil
		}
		return text, base + "/wiki/" + url.PathEscape(page.Title), nil
	}
	return "", "", &ProviderError{Provider: "Wikipedia", Kind: ErrorNotFound, Err: errors.New("Wikipedia article has no intro")}
}

func decodeWikidataCountryID(raw json.RawMessage) (string, bool, error) {
	var value struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false, errors.New("invalid Wikidata country identifier")
	}
	if value.ID == "" {
		return "", false, nil
	}
	if !wikidataQIDPattern.MatchString(value.ID) {
		return "", false, errors.New("invalid Wikidata country identifier")
	}
	return value.ID, true, nil
}

func wikidataEntityPage(id string) string {
	return wikidataProductionURL + "/wiki/" + url.PathEscape(id)
}

func invalidProviderResponse(provider string, err error) error {
	return &ProviderError{Provider: provider, Kind: ErrorInvalid, Err: err}
}
