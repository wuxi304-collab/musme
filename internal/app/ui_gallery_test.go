package app

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	enrich "musme/internal/enrichment"
	"musme/internal/music"
)

// The artist gallery joins only the exact source and artist ID, never a same-name artist.
func TestArtistGalleryScopesIdentityAndActions(t *testing.T) {
	a := galleryApp(t)
	pool := a.enrichment.gallery
	first := galleryFixture("fake", "artist", "one", "Photographer", "CC BY-SA 4.0")
	otherSource := first
	otherSource.Source, otherSource.ID = "other", "other-source"
	otherArtist := first
	otherArtist.ArtistID, otherArtist.ID = "same-name", "other-artist"
	for _, image := range []enrich.GalleryImage{first, otherSource, otherArtist} {
		if err := pool.Add(image); err != nil {
			t.Fatal(err)
		}
	}
	a.art.art[sized(first.ThumbnailURL, 480)] = galleryBitmap(color.RGBA{90, 110, 150, 255})
	a.art.art[sized(first.ThumbnailURL, 1000)] = galleryBitmap(color.RGBA{90, 110, 150, 255})
	tt := ui.NewTester(a.view, 1200, 850)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("Images"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	texts := strings.Join(tt.Texts(), "\n")
	for _, shown := range []string{"1 images", first.Creator, first.License, first.Provider, "1200 × 800"} {
		if !strings.Contains(texts, shown) {
			t.Fatalf("gallery omitted the selected image's %q: %q", shown, texts)
		}
	}
	for _, hidden := range []string{otherSource.ID, otherArtist.ID, first.ContentSHA256} {
		if strings.Contains(texts, hidden) {
			t.Fatalf("gallery exposed unrelated or technical content %q: %q", hidden, texts)
		}
	}
	var copied string
	real := copyText
	copyText = func(s string) error { copied = s; return nil }
	defer func() { copyText = real }()
	if err := tt.RightClick(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Copy Source Page"); err != nil {
		t.Fatal(err)
	}
	if copied != first.SourcePage {
		t.Fatalf("copied %q, want %q", copied, first.SourcePage)
	}
}

// Favoriting persists the exact image and changes its order without touching its recency.
func TestArtistGalleryPersistsFavoriteWithoutRecencyChange(t *testing.T) {
	a := galleryApp(t)
	pool := a.enrichment.gallery
	first := galleryFixture("fake", "artist", "one", "Photographer", "CC BY-SA 4.0")
	second := galleryFixture("fake", "artist", "two", "Photographer", "CC BY-SA 4.0")
	second.RecencyAt = first.RecencyAt.Add(-time.Hour)
	for _, image := range []enrich.GalleryImage{first, second} {
		if err := pool.Add(image); err != nil {
			t.Fatal(err)
		}
		cacheGalleryBitmap(a, image)
	}
	tt := ui.NewTester(a.view, 1200, 850)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("Images"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(second.ID); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	ch := posts(a)
	if err := tt.Click("Favorite"); err != nil {
		t.Fatal(err)
	}
	until(t, ch, func() bool {
		got, ok := pool.Get(second.Source, second.ArtistID, second.ID)
		return ok && got.Favorite && !a.enrichment.galleryBusy
	})
	got, _ := pool.Get(second.Source, second.ArtistID, second.ID)
	if !got.RecencyAt.Equal(second.RecencyAt) {
		t.Fatalf("favorite changed recency to %v", got.RecencyAt)
	}
	listed := pool.List("fake", "artist")
	if len(listed) != 2 || listed[0].ID != second.ID {
		t.Fatalf("favorite order=%+v", listed)
	}
}

// Cached images remain available in Artist Portrait even without an indexed source archive.
func TestArtistPortraitGalleryWithoutIndexedArchive(t *testing.T) {
	a := galleryApp(t)
	image := galleryFixture("fake", "artist", "portrait", "Photographer", "CC BY 4.0")
	if err := a.enrichment.gallery.Add(image); err != nil {
		t.Fatal(err)
	}
	cacheGalleryBitmap(a, image)
	current := song("current", "Current Song", "Artist")
	current.Source = "fake"
	current.Artists[0].ID = "artist"
	a.pl.Cue([]music.Track{current})
	a.pl.SetLyrics(nil)
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaPortraitID
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	if err := tt.Click("Images"); err != nil {
		t.Fatalf("%v; visible text=%q", err, tt.Texts())
	}
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "1 images") {
		t.Fatalf("portrait gallery has no cached image: %q", tt.Texts())
	}
	if info, ok := tt.Access("Album"); ok && info.Bounds.W > 0 {
		t.Fatalf("album content remained visible under Images tab: %+v", info.Bounds)
	}
}

// The gallery keeps its source details and controls readable in both native themes.
func TestArtistGalleryFrames(t *testing.T) {
	dir := framesDir(t)
	a := galleryApp(t)
	for i, id := range []string{"one", "two", "three"} {
		image := galleryFixture("fake", "artist", id, "Verified Photographer", "CC BY-SA 4.0")
		image.RecencyAt = image.RecencyAt.Add(time.Duration(i) * time.Hour)
		if err := a.enrichment.gallery.Add(image); err != nil {
			t.Fatal(err)
		}
		cacheGalleryBitmap(a, image)
	}
	tt := ui.NewTester(a.view, 1200, 850)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("Images"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	assertGalleryVisible(t, tt)
	saveFrame(t, dir, "artist-gallery-light.png", tt.Image())
	tt.SetDark(true)
	tt.Frame()
	assertGalleryVisible(t, tt)
	saveFrame(t, dir, "artist-gallery-dark.png", tt.Image())

	current := song("current", "Current Song", "Same Name")
	current.Source = "fake"
	current.Artists[0].ID = "artist"
	a.pl.Cue([]music.Track{current})
	a.pl.SetLyrics(nil)
	a.nowPlaying, a.npPane = true, paneStage
	a.settings.StageStyle = cinemaPortraitID
	settled(tt)
	if err := tt.Click("Images"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	assertGalleryVisible(t, tt)
	saveFrame(t, dir, "artist-portrait-gallery.png", tt.Image())
}

func assertGalleryVisible(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, name := range []string{"one", "two", "three"} {
		info, ok := tt.Access(name)
		if !ok || info.Bounds.W < 140 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 1200 {
			t.Fatalf("image %q is not fully visible: found=%v bounds=%+v", name, ok, info.Bounds)
		}
	}
	for _, name := range []string{"Favorite", "Source"} {
		info, ok := tt.Access(name)
		if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 1200 || info.Bounds.Y+info.Bounds.H > 725 {
			t.Fatalf("gallery action %q is obscured: found=%v bounds=%+v", name, ok, info.Bounds)
		}
	}
	for _, name := range []string{"Verified Photographer", "CC BY-SA 4.0", "1200 × 800", "2026-11-01"} {
		info, ok := tt.Find(name)
		if !ok || info.X < 0 || info.X+info.W > 1200 || info.Y+info.H > 725 {
			t.Fatalf("gallery detail %q is obscured: found=%v bounds=%+v", name, ok, info)
		}
	}
}

func galleryApp(t *testing.T) *app {
	t.Helper()
	a := newTestApp()
	artist := music.Artist{ID: "artist", Name: "Same Name"}
	a.route = route{page: pageArtist, src: "fake", id: artist.ID}
	a.library.artists[artist.ID] = &artistData{page: &music.ArtistPage{
		Artist: artist,
		Tracks: []music.Track{song("song", "Song", artist.Name)},
		Albums: []music.Album{{ID: "album", Name: "Album"}},
	}}
	a.enrichment.gallery = enrich.NewPool(nil)
	return a
}

func galleryFixture(source, artistID, id, creator, license string) enrich.GalleryImage {
	stamp := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	hash := sha256.Sum256([]byte(source + "\x00" + artistID + "\x00" + id))
	page := "https://example.com/artists/" + artistID + "/images/" + id
	return enrich.GalleryImage{
		ID: id, Source: source, ArtistID: artistID, Kind: enrich.GalleryAvatar,
		URL: page + ".jpg", ThumbnailURL: page + "-thumb.jpg", Creator: creator,
		License: license, SourcePage: page, Provider: "Wikimedia Commons",
		ContentSHA256: hex.EncodeToString(hash[:]), Width: 1200, Height: 800,
		AddedAt: stamp, RecencyAt: stamp,
		Provenance: enrich.Provenance{Provider: "Wikimedia Commons", SourceURL: page, RetrievedAt: stamp, Native: true},
	}
}

func cacheGalleryBitmap(a *app, image enrich.GalleryImage) {
	color := color.RGBA{80, 100, 140, 255}
	a.art.art[sized(image.ThumbnailURL, 480)] = galleryBitmap(color)
	a.art.art[sized(image.ThumbnailURL, 1000)] = galleryBitmap(color)
	a.art.art[sized(image.URL, 900)] = galleryBitmap(color)
}

func galleryBitmap(color color.RGBA) *artwork {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetRGBA(x, y, color)
		}
	}
	return &artwork{bmp: ui.NewBitmap(img), used: time.Now(), size: 32 * 32 * 4}
}
