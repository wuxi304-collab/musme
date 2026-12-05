package enrichment

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const commonsProductionURL = "https://commons.wikimedia.org"

var commonsHTMLTagPattern = regexp.MustCompile(`<[^>]*>`)

type CommonsProvider struct {
	baseURL            string
	wikidataBaseURL    string
	musicBrainzBaseURL string
	userAgent          string
}

var (
	_ ArtistImageProvider    = (*CommonsProvider)(nil)
	_ ArtistImageSetProvider = (*CommonsProvider)(nil)
)

func NewCommonsProvider(userAgent string) (*CommonsProvider, error) {
	identified, err := validateMediaWikiUserAgent(userAgent)
	if err != nil {
		return nil, err
	}
	return &CommonsProvider{
		baseURL: commonsProductionURL, wikidataBaseURL: wikidataProductionURL,
		musicBrainzBaseURL: musicBrainzBaseURL, userAgent: identified,
	}, nil
}

func (p *CommonsProvider) Info() ProviderInfo {
	return ProviderInfo{Name: "Wikimedia Commons", Requirements: []Requirement{NeedArtistMBID}}
}

func (p *CommonsProvider) ArtistImage(ctx context.Context, req Request, client HTTPDoer) (Answer[ArtistImage], error) {
	// Keep the strict P18 path used by automatic track enrichment. A QID is
	// accepted only together with an exact MBID; gallery discovery below can
	// use a previously saved QID without MusicBrainz.
	if err := requireArtistMBID(p.Info().Name, req); err != nil {
		return Answer[ArtistImage]{}, err
	}
	qid, err := resolveWikidataQID(ctx, client, p.musicBrainzBaseURL, p.userAgent, p.Info().Name, req.Identity.ArtistMBID)
	if err != nil {
		return Answer[ArtistImage]{}, err
	}
	entity, err := fetchWikidataEntity(ctx, client, p.wikidataBaseURL, p.userAgent, p.Info().Name, qid, "claims|labels")
	if err != nil {
		return Answer[ArtistImage]{}, err
	}
	filename, err := wikidataImageFilename(entity, p.Info().Name)
	if err != nil {
		return Answer[ArtistImage]{}, err
	}
	if filename == "" {
		return Answer[ArtistImage]{}, &ProviderError{Provider: p.Info().Name, Kind: ErrorNotFound, Err: errors.New("Wikidata entity has no P18 image")}
	}
	image, sourcePage, err := p.imageInfo(ctx, client, filename)
	if err != nil {
		return Answer[ArtistImage]{}, err
	}
	return commonsAnswer(req, qid, localizedWikidataText(entity.Labels, "en", "zh"), image, sourcePage, true), nil
}

// ArtistImages discovers attributed media tied to the exact Wikidata artist.
// P18 is the portrait of record; P180 search adds photographs depicting that
// same entity. No free-text artist-name image search is used.
func (p *CommonsProvider) ArtistImages(ctx context.Context, req Request, client HTTPDoer) ([]Answer[ArtistImage], error) {
	qid, err := artistWikidataQID(ctx, client, p.wikidataBaseURL, p.musicBrainzBaseURL, p.userAgent, p.Info().Name, req)
	if err != nil {
		return nil, err
	}
	entity, err := fetchWikidataEntity(ctx, client, p.wikidataBaseURL, p.userAgent, p.Info().Name, qid, "claims|labels")
	if err != nil {
		return nil, err
	}
	preferred, err := wikidataImageFilenames(entity, p.Info().Name)
	if err != nil {
		return nil, err
	}
	preferredTitles := make(map[string]bool)
	for _, filename := range preferred {
		preferredTitles[commonsTitleKey("File:"+filename)] = true
	}
	filenames := append([]string(nil), preferred...)
	if req.IncludeBiography { // explicit gallery lookup, not automatic single-image work
		depicting, err := p.commonsDepictions(ctx, client, qid)
		if err == nil {
			filenames = append(filenames, depicting...)
		}
	}
	seenTitles := make(map[string]bool)
	var titles []string
	for _, filename := range filenames {
		title := "File:" + filename
		key := commonsTitleKey(title)
		if filename == "" || seenTitles[key] || !commonsTitleAcceptable(title) {
			continue
		}
		seenTitles[key] = true
		titles = append(titles, title)
		if len(titles) == 40 {
			break
		}
	}
	if len(titles) == 0 {
		return nil, nil
	}
	images, err := p.imageInfoBatch(ctx, client, titles, preferredTitles)
	if err != nil {
		return nil, err
	}
	artistName := localizedWikidataText(entity.Labels, "zh", "en")
	answers := make([]Answer[ArtistImage], 0, len(images))
	for _, image := range images {
		if image.Author == "" || image.License == "" || image.DescriptionURL == "" || image.ThumbnailURL == "" || !commonsTitleAcceptable(image.Title) {
			continue
		}
		preferred := preferredTitles[commonsTitleKey(image.Title)]
		answers = append(answers, commonsAnswer(req, qid, artistName, image, image.DescriptionURL, preferred))
		if len(answers) >= 24 {
			break
		}
	}
	return answers, nil
}

func commonsAnswer(req Request, qid, artistName string, image commonsImageInfo, sourcePage string, preferred bool) Answer[ArtistImage] {
	kind := commonsImageKind(image.Title, preferred)
	return Answer[ArtistImage]{
		Data: ArtistImage{
			URL: image.URL, ThumbnailURL: image.ThumbnailURL, MIMEType: image.MIMEType,
			Width: image.Width, Height: image.Height, Type: kind,
			Author: image.Author, License: image.License, LicenseURL: image.LicenseURL,
			Credit:     strings.TrimSpace(strings.Join([]string{image.Author, image.License}, " · ")),
			CapturedAt: image.DateTime, SourcePage: sourcePage, QID: qid,
		},
		Candidate:      CandidateIdentity{ArtistMBID: req.Identity.ArtistMBID, ArtistQID: qid, Artist: artistName},
		Provenance:     Provenance{Provider: "Wikimedia Commons", SourceURL: sourcePage, Author: image.Author, License: image.License, LicenseURL: image.LicenseURL},
		AnswersRequest: true,
	}
}

func (p *CommonsProvider) commonsDepictions(ctx context.Context, client HTTPDoer, qid string) ([]string, error) {
	query := url.Values{
		"action": {"query"}, "list": {"search"}, "srsearch": {"haswbstatement:P180=" + qid},
		"srnamespace": {"6"}, "srlimit": {"30"}, "format": {"json"},
	}
	endpoint, err := providerURL(strings.TrimRight(p.baseURL, "/")+"/w/api.php", query)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, invalidProviderResponse(p.Info().Name, errors.New("invalid Commons search request"))
	}
	request.Header.Set("User-Agent", p.userAgent)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Error *mediaWikiAPIError `json:"error"`
		Query *struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return nil, err
	}
	if response.Error != nil || response.Query == nil {
		return nil, invalidProviderResponse(p.Info().Name, errors.New("Commons search API error"))
	}
	names := make([]string, 0, len(response.Query.Search))
	for _, result := range response.Query.Search {
		if strings.HasPrefix(result.Title, "File:") {
			names = append(names, strings.TrimPrefix(result.Title, "File:"))
		}
	}
	return names, nil
}

func (p *CommonsProvider) imageInfo(ctx context.Context, client HTTPDoer, filename string) (commonsImageInfo, string, error) {
	const provider = "Wikimedia Commons"
	query := url.Values{
		"action": {"query"}, "titles": {"File:" + filename}, "prop": {"imageinfo"},
		"iiprop": {"url|extmetadata|size|mime"}, "iiurlwidth": {"1200"}, "format": {"json"},
	}
	endpoint, err := providerURL(strings.TrimRight(p.baseURL, "/")+"/w/api.php", query)
	if err != nil {
		return commonsImageInfo{}, "", err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return commonsImageInfo{}, "", invalidProviderResponse(provider, errors.New("invalid Commons request"))
	}
	request.Header.Set("User-Agent", p.userAgent)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Error *mediaWikiAPIError `json:"error"`
		Query *struct {
			Pages map[string]commonsPage `json:"pages"`
		} `json:"query"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return commonsImageInfo{}, "", err
	}
	if response.Error != nil {
		return commonsImageInfo{}, "", invalidProviderResponse(provider, errors.New("Commons API error"))
	}
	if response.Query == nil || len(response.Query.Pages) != 1 {
		return commonsImageInfo{}, "", invalidProviderResponse(provider, errors.New("incomplete Commons page response"))
	}
	var page commonsPage
	for _, candidate := range response.Query.Pages {
		page = candidate
	}
	if page.Missing != nil {
		return commonsImageInfo{}, "", &ProviderError{Provider: provider, Kind: ErrorNotFound, Err: errors.New("Commons file not found")}
	}
	expectedTitle := "File:" + filename
	if page.Title == "" || !strings.EqualFold(strings.ReplaceAll(page.Title, "_", " "), strings.ReplaceAll(expectedTitle, "_", " ")) {
		return commonsImageInfo{}, "", invalidProviderResponse(provider, errors.New("Commons response has a different file title"))
	}
	if len(page.ImageInfo) != 1 {
		return commonsImageInfo{}, "", invalidProviderResponse(provider, errors.New("incomplete Commons image information"))
	}
	image := page.ImageInfo[0]
	image.Author = commonsMetadataText(image.ExtMetadata.Artist)
	image.License = commonsMetadataText(image.ExtMetadata.LicenseShortName)
	if image.License == "" {
		image.License = commonsMetadataText(image.ExtMetadata.License)
	}
	image.LicenseURL = commonsMetadataURL(image.ExtMetadata.LicenseURL)
	if !commonsValidImage(image) || image.ThumbnailURL == "" {
		return commonsImageInfo{}, "", invalidProviderResponse(provider, errors.New("incomplete Commons image information"))
	}
	return image, image.DescriptionURL, nil
}

// imageInfoBatch asks Commons for at most 40 exact file titles in one call.
// A bad or missing individual file is skipped; a malformed API response is not.
func (p *CommonsProvider) imageInfoBatch(ctx context.Context, client HTTPDoer, titles []string, preferredTitles map[string]bool) ([]commonsImageInfo, error) {
	const provider = "Wikimedia Commons"
	query := url.Values{
		"action": {"query"}, "titles": {strings.Join(titles, "|")}, "prop": {"imageinfo"},
		"iiprop": {"url|extmetadata|size|mime"}, "iiurlwidth": {"1200"}, "format": {"json"},
	}
	endpoint, err := providerURL(strings.TrimRight(p.baseURL, "/")+"/w/api.php", query)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, invalidProviderResponse(provider, errors.New("invalid Commons request"))
	}
	request.Header.Set("User-Agent", p.userAgent)
	request.Header.Set("Accept", "application/json")
	var response struct {
		Error *mediaWikiAPIError `json:"error"`
		Query *struct {
			Pages map[string]commonsPage `json:"pages"`
		} `json:"query"`
	}
	if err := doProviderJSON(ctx, client, request, &response); err != nil {
		return nil, err
	}
	if response.Error != nil || response.Query == nil {
		return nil, invalidProviderResponse(provider, errors.New("Commons API error"))
	}
	requested := make(map[string]bool, len(titles))
	for _, title := range titles {
		requested[commonsTitleKey(title)] = true
	}
	images := make([]commonsImageInfo, 0, len(response.Query.Pages))
	for _, page := range response.Query.Pages {
		if page.Missing != nil || !requested[commonsTitleKey(page.Title)] || len(page.ImageInfo) == 0 {
			continue
		}
		image := page.ImageInfo[0]
		image.Title = page.Title
		image.Author = commonsMetadataText(image.ExtMetadata.Artist)
		image.License = commonsMetadataText(image.ExtMetadata.LicenseShortName)
		if image.License == "" {
			image.License = commonsMetadataText(image.ExtMetadata.License)
		}
		image.LicenseURL = commonsMetadataURL(image.ExtMetadata.LicenseURL)
		if captured := commonsMetadataText(image.ExtMetadata.DateTimeOriginal); captured != "" {
			image.DateTime = captured
		}
		if !commonsValidImage(image) {
			continue
		}
		images = append(images, image)
	}
	sort.SliceStable(images, func(i, j int) bool {
		leftPreferred := preferredTitles[commonsTitleKey(images[i].Title)]
		rightPreferred := preferredTitles[commonsTitleKey(images[j].Title)]
		if leftPreferred != rightPreferred {
			return leftPreferred
		}
		return commonsTitleKey(images[i].Title) < commonsTitleKey(images[j].Title)
	})
	return images, nil
}

func commonsValidImage(image commonsImageInfo) bool {
	if strings.TrimSpace(image.URL) == "" || image.Width <= 0 || image.Height <= 0 || strings.TrimSpace(image.DescriptionURL) == "" || image.Author == "" || image.License == "" {
		return false
	}
	if image.MIMEType != "image/jpeg" && image.MIMEType != "image/png" && image.MIMEType != "image/webp" {
		return false
	}
	for _, raw := range []string{image.URL, image.DescriptionURL} {
		parsed, err := url.Parse(raw)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil {
			return false
		}
	}
	if image.ThumbnailURL != "" {
		parsed, err := url.Parse(image.ThumbnailURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil {
			return false
		}
	}
	return true
}

func commonsTitleKey(title string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(title), "_", " "))
}

func commonsTitleAcceptable(title string) bool {
	name := commonsTitleKey(title)
	if !strings.HasPrefix(name, "file:") {
		return false
	}
	for _, blocked := range []string{
		"logo", "icon", "map", "location", "signature", "autograph", "stamp", "coin",
		"wax", "madame tussaud", "album cover", "single cover", "record cover", "poster",
		"ticket", "sheet music", "score", "plaque", "statue", "sculpture", "graveyard", "grave",
	} {
		if strings.Contains(name, blocked) {
			return false
		}
	}
	return true
}

func commonsImageKind(title string, preferred bool) string {
	name := commonsTitleKey(title)
	if preferred {
		return "artist"
	}
	if strings.Contains(name, "concert") || strings.Contains(name, "tour") || strings.Contains(name, "stage") || strings.Contains(name, "festival") {
		return string(GalleryStage)
	}
	return "artist"
}

func commonsMetadataURL(metadata commonsMetadata) string {
	raw := strings.TrimSpace(html.UnescapeString(metadata.Value))
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	return parsed.String()
}

type commonsPage struct {
	Title     string             `json:"title"`
	Missing   *string            `json:"missing"`
	ImageInfo []commonsImageInfo `json:"imageinfo"`
}

type commonsImageInfo struct {
	Title          string             `json:"-"`
	DateTime       string             `json:"timestamp"`
	URL            string             `json:"url"`
	ThumbnailURL   string             `json:"thumburl"`
	MIMEType       string             `json:"mime"`
	Width          int                `json:"width"`
	Height         int                `json:"height"`
	DescriptionURL string             `json:"descriptionurl"`
	Author         string             `json:"-"`
	License        string             `json:"-"`
	LicenseURL     string             `json:"-"`
	ExtMetadata    commonsExtMetadata `json:"extmetadata"`
}

type commonsExtMetadata struct {
	Artist           commonsMetadata `json:"Artist"`
	LicenseShortName commonsMetadata `json:"LicenseShortName"`
	License          commonsMetadata `json:"License"`
	LicenseURL       commonsMetadata `json:"LicenseUrl"`
	DateTimeOriginal commonsMetadata `json:"DateTimeOriginal"`
}

type commonsMetadata struct {
	Value string `json:"value"`
}

func wikidataImageFilename(entity wikidataEntity, provider string) (string, error) {
	filenames, err := wikidataImageFilenames(entity, provider)
	if err != nil || len(filenames) == 0 {
		return "", err
	}
	return filenames[0], nil
}

func wikidataImageFilenames(entity wikidataEntity, provider string) ([]string, error) {
	values, err := wikidataClaimValues(entity, "P18", "string")
	if err != nil {
		return nil, invalidProviderResponse(provider, err)
	}
	var filenames []string
	for _, raw := range values {
		var filename string
		if err := json.Unmarshal(raw, &filename); err != nil {
			return nil, invalidProviderResponse(provider, errors.New("invalid Wikidata image filename"))
		}
		if filename = strings.TrimSpace(filename); filename != "" {
			filenames = append(filenames, filename)
		}
	}
	return filenames, nil
}

func commonsMetadataText(metadata commonsMetadata) string {
	text := commonsHTMLTagPattern.ReplaceAllString(metadata.Value, "")
	text = html.UnescapeString(text)
	return strings.Join(strings.Fields(text), " ")
}
