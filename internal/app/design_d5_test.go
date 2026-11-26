package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
	"musme/internal/local"
	"musme/internal/lyrics"
	"musme/internal/music"
)

type d5Size struct {
	width, height int
}

type d5Evidence struct {
	Filename       string `json:"filename"`
	Surface        string `json:"surface"`
	Theme          string `json:"theme"`
	LogicalWidth   int    `json:"logical_width"`
	LogicalHeight  int    `json:"logical_height"`
	PixelWidth     int    `json:"pixel_width"`
	PixelHeight    int    `json:"pixel_height"`
	SHA256         string `json:"sha256"`
	TestName       string `json:"test_name"`
	GenerationTime string `json:"generation_time"`
}

// D5 records seven surfaces plus empty Home at three sizes in both themes, checking geometry before each capture.
func TestDesignD5Matrix(t *testing.T) {
	dir := framesDir(t)
	defer i18n.SetLanguage(i18n.English)
	sizes := []d5Size{{1280, 800}, {1440, 900}, {1920, 1080}}
	surfaces := []string{"home", "song-list", "playback-stage", "signal", "vault", "lens", "lab"}
	manifest := make([]d5Evidence, 0, len(surfaces)*2*len(sizes)+2*len(sizes))
	for _, surface := range surfaces {
		for _, theme := range []string{"light", "dark"} {
			for _, size := range sizes {
				name := fmt.Sprintf("d5-%s-%s-%dx%d", surface, theme, size.width, size.height)
				t.Run(name, func(t *testing.T) {
					a, view, anchor := d5Surface(t, surface)
					tt := ui.NewTesterWith(view, size.width, size.height, ui.TesterOptions{Dark: theme == "dark"})
					settled(tt)
					switch surface {
					case "song-list":
						if err := tt.Click("Northern Lights"); err != nil {
							t.Fatal(err)
						}
					case "playback-stage":
						if err := tt.Click("Stage"); err != nil {
							t.Fatal(err)
						}
					case "signal":
						if err := tt.Click("Open Signal"); err != nil {
							t.Fatal(err)
						}
					case "lens":
						tt.Key(ui.Cmd, ui.KeyK)
					}
					settled(tt)
					settled(tt)
					d5SurfaceState(t, a, tt, surface)
					d5Geometry(t, tt, size.width, size.height, anchor)
					img := tt.Image()
					if got := img.Bounds().Size(); got.X != size.width || got.Y != size.height {
						t.Fatalf("image size %v, want %dx%d logical pixels", got, size.width, size.height)
					}
					filename := name + ".png"
					saveFrame(t, dir, filename, img)
					path := filepath.Join(dir, filename)
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					cfg, err := png.DecodeConfig(bytes.NewReader(data))
					if err != nil {
						t.Fatalf("decode %s: %v", filename, err)
					}
					sum := sha256.Sum256(data)
					manifest = append(manifest, d5Evidence{
						Filename: filename, Surface: surface, Theme: theme,
						LogicalWidth: size.width, LogicalHeight: size.height,
						PixelWidth: cfg.Width, PixelHeight: cfg.Height,
						SHA256: hex.EncodeToString(sum[:]), TestName: t.Name(),
						GenerationTime: time.Now().UTC().Format(time.RFC3339Nano),
					})
				})
			}
		}
	}
	// Empty Home uses the same theme/size matrix as the populated Home captures.
	for _, theme := range []string{"light", "dark"} {
		for _, size := range sizes {
			name := fmt.Sprintf("d5-home-empty-%s-%dx%d", theme, size.width, size.height)
			t.Run(name, func(t *testing.T) {
				a := localApp(t)
				tt := ui.NewTesterWith(a.view, size.width, size.height, ui.TesterOptions{Dark: theme == "dark"})
				settled(tt)
				d5Geometry(t, tt, size.width, size.height, "Add a Music Folder")
				img := tt.Image()
				if got := img.Bounds().Size(); got.X != size.width || got.Y != size.height {
					t.Fatalf("image size %v, want %dx%d logical pixels", got, size.width, size.height)
				}
				filename := name + ".png"
				saveFrame(t, dir, filename, img)
				data, err := os.ReadFile(filepath.Join(dir, filename))
				if err != nil {
					t.Fatal(err)
				}
				cfg, err := png.DecodeConfig(bytes.NewReader(data))
				if err != nil {
					t.Fatalf("decode %s: %v", filename, err)
				}
				sum := sha256.Sum256(data)
				manifest = append(manifest, d5Evidence{
					Filename: filename, Surface: "home-empty", Theme: theme,
					LogicalWidth: size.width, LogicalHeight: size.height,
					PixelWidth: cfg.Width, PixelHeight: cfg.Height,
					SHA256: hex.EncodeToString(sum[:]), TestName: t.Name(),
					GenerationTime: time.Now().UTC().Format(time.RFC3339Nano),
				})
			})
		}
	}
	if len(manifest) != 48 {
		t.Fatalf("generated %d evidence entries, want 48", len(manifest))
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(dir, "d5-manifest.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func d5Surface(t *testing.T, surface string) (*app, func(*ui.Context), string) {
	t.Helper()
	switch surface {
	case "home", "signal":
		a := newTestApp()
		without(a, "isLiked")
		a.account = &music.Account{ID: "1", Name: "Alex"}
		a.local = local.New(t.TempDir())
		tracks := framesTracks(a)[:4]
		a.library.recent = tracks
		a.library.mine = []music.Playlist{{ID: "10", Name: "Evening Walks", ImageURL: "cover:0", Mine: true}}
		a.liked = map[string]bool{"1": true}
		a.pl.Cue(tracks)
		a.pl.SetLyrics(nil)
		a.pl.Seek(75 * time.Second)
		if surface == "signal" {
			return a, a.view, "Signal Fields"
		}
		return a, a.view, "Continue Listening"
	case "song-list":
		a := newTestApp()
		without(a, "isLiked")
		tracks := framesTracks(a)
		a.library.likedList = tracks
		a.library.likedPaged.loaded = true
		a.library.liked = map[string]bool{"1": true}
		a.route = route{page: pageLiked, src: "fake"}
		return a, a.view, "Northern Lights"
	case "playback-stage":
		a := newTestApp()
		a.pl.Cue(framesTracks(a))
		a.pl.SetLyrics(lyrics.Build(
			"[00:04.00]The sky goes green at the edges\n[00:09.00]And everyone stops to look\n[00:14.00]Nobody says a word\n[00:20.00]We stay until the morning",
			"[00:04.00]天边泛起绿光\n[00:09.00]所有人都停下来看\n[00:14.00]没有人说话\n[00:20.00]我们一直留到清晨",
		))
		a.pl.Hold(14 * time.Second)
		a.nowPlaying, a.npPane = true, paneLyrics
		return a, a.view, "Stage"
	case "vault":
		a := vaultTestApp()
		giveCover(a, "cover:0", coverImage(ui.RGB(42, 88, 116), ui.RGB(210, 142, 92)))
		a.vault.snapshot.Tracks[0].Track.Album.ImageURL = "cover:0"
		a.vault.snapshot.Tracks[0].DuplicateRecording = true
		a.vault.snapshot.Tracks[1].DuplicateRecording = true
		two, one := int64(2), int64(1)
		a.vault.snapshot.Metrics[local.VaultLyrics] = local.VaultMetric{Key: local.VaultLyrics, Value: &one, State: local.VaultKnown, Detail: "1 timed · 0 untimed · 0 instrumental · 1 missing · 0 unreadable · 0 unknown"}
		a.vault.snapshot.Metrics[local.VaultDuplicates] = local.VaultMetric{Key: local.VaultDuplicates, Value: &two, State: local.VaultKnown, Detail: "Suspected only: 1 recording groups · 0 file groups"}
		a.vault.snapshot.Metrics[local.VaultAudio] = local.VaultMetric{Key: local.VaultAudio, Value: &one, State: local.VaultKnown, Detail: "Duration + size only; codec, sample rate and channels not scanned"}
		return a, a.view, "Total Tracks"
	case "lens":
		a := newTestApp()
		a.pl.Cue(framesTracks(a))
		return a, a.view, "Lens Search"
	case "lab":
		a := newTestApp()
		a.settingsPage = "experiments"
		a.settings.Smoke, a.settings.Fog, a.settings.GrowFromCover = true, true, true
		return a, a.settingsView, "Demo Preview"
	default:
		t.Fatalf("unknown D5 surface %q", surface)
		return nil, nil, ""
	}
}

func d5SurfaceState(t *testing.T, a *app, tt *ui.Tester, surface string) {
	t.Helper()
	switch surface {
	case "home":
		if a.route.page != pageHome || len(a.library.recent) == 0 || a.pl.Current() == nil {
			t.Fatalf("populated Home state: route=%v recent=%d current=%v", a.route.page, len(a.library.recent), a.pl.Current())
		}
	case "song-list":
		if cur := a.pl.Current(); cur == nil || cur.ID != "1" || a.route.page != pageLiked {
			t.Fatalf("song row playback: current=%v route=%v", cur, a.route.page)
		}
	case "playback-stage":
		if a.npPane != paneStage || !a.npAtRest(true) || a.npT != 1 {
			t.Fatalf("stage did not settle open: pane=%v progress=%v", a.npPane, a.npT)
		}
	case "signal":
		if !a.signalOpen || a.homeSignalOpen || a.volumeOpen {
			t.Fatalf("Signal state: player=%v home=%v volume=%v", a.signalOpen, a.homeSignalOpen, a.volumeOpen)
		}
	case "vault":
		if a.route.page != pageVault || a.vault.snapshot == nil || a.vault.snapshot.Total != 2 || a.vault.selected != "first" {
			t.Fatalf("Vault state: route=%v snapshot=%+v selected=%q", a.route.page, a.vault.snapshot, a.vault.selected)
		}
	case "lens":
		if !a.lens.open || len(a.lens.items) == 0 || !tt.Focused("Lens Search") {
			t.Fatalf("Lens state: open=%v items=%d focused=%v", a.lens.open, len(a.lens.items), tt.Focused("Lens Search"))
		}
	case "lab":
		if a.settingsPage != "experiments" || !a.settings.Smoke || !a.settings.Fog || !a.settings.GrowFromCover {
			t.Fatalf("Lab state: page=%q smoke=%v fog=%v morph=%v", a.settingsPage, a.settings.Smoke, a.settings.Fog, a.settings.GrowFromCover)
		}
	}
}

// d5Geometry requires a visible substantive anchor and no semantic element extending past either side of the window.
func d5Geometry(t *testing.T, tt *ui.Tester, width, height int, anchor string) {
	t.Helper()
	info, ok := tt.Access(anchor)
	if !ok {
		t.Fatalf("missing substantive element %q", anchor)
	}
	r := info.Bounds
	if info.Offscreen || r.W < 40 || r.H < 12 || r.X < -0.5 || r.Y < -0.5 || r.X+r.W > float32(width)+0.5 || r.Y+r.H > float32(height)+0.5 {
		t.Fatalf("substantive element %q is not visibly inside %dx%d: %+v", anchor, width, height, info)
	}
	img := tt.Image()
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	if img.RGBAAt(x, y).A == 0 {
		t.Fatalf("substantive element %q is transparent at its center", anchor)
	}
	for _, node := range tt.AccessAll() {
		b := node.Bounds
		if node.Offscreen || b.W <= 0 || b.H <= 0 {
			continue
		}
		if b.X < -0.5 || b.X+b.W > float32(width)+0.5 {
			t.Errorf("horizontal overflow from %q (%v): %v in %dx%d", node.Name, node.Role, b, width, height)
		}
	}
}
