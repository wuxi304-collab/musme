package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
	"musme/internal/local"
)

// D4 frames show Vault, Lens and the queue drawer in light, dark and compact layouts.
func TestD4Frames(t *testing.T) {
	dir := framesDir(t)
	defer i18n.SetLanguage(i18n.English)
	for _, spec := range []struct {
		name          string
		kind          string
		width, height int
		dark, narrow  bool
	}{
		{"d4-vault-light.png", "vault", 1440, 900, false, false},
		{"d4-vault-dark.png", "vault", 1440, 900, true, false},
		{"d4-vault-narrow-light.png", "vault", 760, 800, false, true},
		{"d4-vault-narrow-dark.png", "vault", 760, 800, true, true},
		{"d4-lens-light.png", "lens", 1440, 900, false, false},
		{"d4-lens-dark.png", "lens", 1440, 900, true, false},
		{"d4-lens-narrow-light.png", "lens", 760, 800, false, true},
		{"d4-lens-narrow-dark.png", "lens", 760, 800, true, true},
		{"d4-queue-light.png", "queue", 1440, 900, false, false},
		{"d4-queue-dark.png", "queue", 1440, 900, true, false},
		{"d4-queue-narrow-light.png", "queue", 760, 800, false, true},
		{"d4-queue-narrow-dark.png", "queue", 760, 800, true, true},
	} {
		var a *app
		switch spec.kind {
		case "vault":
			a = vaultTestApp()
			giveCover(a, "cover:0", coverImage(ui.RGB(42, 88, 116), ui.RGB(210, 142, 92)))
			a.vault.snapshot.Tracks[0].Track.Album.ImageURL = "cover:0"
			a.vault.snapshot.Tracks[0].DuplicateRecording = true
			a.vault.snapshot.Tracks[1].DuplicateRecording = true
			two, one := int64(2), int64(1)
			a.vault.snapshot.Metrics[local.VaultLyrics] = local.VaultMetric{Key: local.VaultLyrics, Value: &one, State: local.VaultKnown, Detail: "1 timed · 0 untimed · 0 instrumental · 1 missing · 0 unreadable · 0 unknown"}
			a.vault.snapshot.Metrics[local.VaultDuplicates] = local.VaultMetric{Key: local.VaultDuplicates, Value: &two, State: local.VaultKnown, Detail: "Suspected only: 1 recording groups · 0 file groups"}
			a.vault.snapshot.Metrics[local.VaultAudio] = local.VaultMetric{Key: local.VaultAudio, Value: &one, State: local.VaultKnown, Detail: "Duration + size only; codec, sample rate and channels not scanned"}
		case "lens":
			a = newTestApp()
			a.pl.Cue(framesTracks(a))
			a.openLens()
			a.lens.query = "Queue"
			a.lens.items = a.lensCommands("Queue")
		default:
			a = newTestApp()
			a.pl.Cue(framesTracks(a))
			a.queueOpen = true
		}
		tt := ui.NewTester(a.view, spec.width, spec.height)
		tt.SetDark(spec.dark)
		settled(tt)
		if spec.narrow && spec.kind == "vault" {
			tt.Scroll(380, 500, 0, 520)
			settled(tt)
		}
		saveFrame(t, dir, spec.name, tt.Image())
	}
}
