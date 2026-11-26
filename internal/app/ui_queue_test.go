package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/music"
)

func queueApp() (*app, []music.Track) {
	a := newTestApp()
	tracks := []music.Track{song("current", "Current"), song("second", "Second"), song("third", "Third")}
	for i := range tracks {
		tracks[i].Source = "fake"
	}
	a.pl.Cue(tracks)
	return a, tracks
}

func focusQueueRow(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for range 20 {
		if tt.Focused(label) {
			return
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
	}
	t.Fatalf("could not focus queue row %q", label)
}

// Queue row focus follows the song through reorder and removal, so Enter never plays its former neighbor.
func TestQueueDrawerFocusFollowsTrack(t *testing.T) {
	for _, action := range []string{"move", "remove"} {
		t.Run(action, func(t *testing.T) {
			a, _ := queueApp()
			a.queueOpen = true
			tt := ui.NewTester(a.view, 1100, 760)
			tt.Frame()
			label, want := "Second", "second"
			if action == "move" {
				focusQueueRow(t, tt, label)
				if !a.pl.MoveInQueue(1, 2) {
					t.Fatal("move failed")
				}
			} else {
				label, want = "Third", "third"
				focusQueueRow(t, tt, label)
				if !a.pl.RemoveFromQueue(1) {
					t.Fatal("remove failed")
				}
			}
			tt.Frame()
			if !tt.Focused(label) {
				t.Fatalf("focus no longer follows %q after %s", label, action)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if cur := a.pl.Current(); cur == nil || cur.ID != want {
				t.Fatalf("Enter played %+v, want %s", cur, want)
			}
		})
	}
}

// The player bar's Queue button opens the real drawer without covering the page with Now Playing.
func TestQueueDrawerOpensAndCloses(t *testing.T) {
	a, _ := queueApp()
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if err := tt.Click("Queue"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.queueOpen || a.nowPlaying {
		t.Fatalf("queue=%v nowPlaying=%v", a.queueOpen, a.nowPlaying)
	}
	if !tt.HasText("Current") || !tt.HasText("Clear Upcoming") {
		t.Fatalf("drawer shows %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.queueOpen {
		t.Fatal("Escape left the queue drawer open")
	}
}

// Clicking a playable queue row jumps the single player to that track.
func TestQueueDrawerRowJumps(t *testing.T) {
	a, _ := queueApp()
	a.queueOpen = true
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "second" {
		t.Fatalf("playing %+v", cur)
	}
}

// A long queue title stays inside the compact drawer instead of covering its actions.
func TestQueueDrawerLongTitleStaysInsideCompactDrawer(t *testing.T) {
	a, tracks := queueApp()
	tracks[1].Name = "A very long song title that must remain on one line inside the compact queue drawer"
	a.pl.Cue(tracks)
	a.queueOpen = true
	tt := ui.NewTester(a.view, 760, 800)
	tt.Frame()
	r, ok := tt.Find(tracks[1].Name)
	if !ok {
		t.Fatal("long queue title is missing")
	}
	if r.X < 0 || r.X+r.W > 748 {
		t.Fatalf("long queue title is outside the drawer: %+v", r)
	}
}

// The drawer's context actions reorder and remove real queue rows without restarting the current track.
func TestQueueDrawerContextActions(t *testing.T) {
	a, _ := queueApp()
	a.queueOpen = true
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if err := tt.RightClick("Second"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Move Down in Queue"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if order, _ := a.pl.PlayOrder(); !reflect.DeepEqual(order, []int{0, 2, 1}) {
		t.Fatalf("order after moving down: %v", order)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "current" {
		t.Fatalf("current changed to %+v", cur)
	}
	if err := tt.RightClick("Second"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Play Next"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if order, _ := a.pl.PlayOrder(); !reflect.DeepEqual(order, []int{0, 1, 2}) {
		t.Fatalf("order after play next: %v", order)
	}
	if err := tt.RightClick("Third"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove from Queue"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if order, _ := a.pl.PlayOrder(); !reflect.DeepEqual(order, []int{0, 1}) {
		t.Fatalf("order after removal: %v", order)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "current" {
		t.Fatalf("current changed to %+v", cur)
	}
}

// Clearing upcoming rows keeps the current track and closes no other player state.
func TestQueueDrawerClearUpcoming(t *testing.T) {
	a, _ := queueApp()
	a.queueOpen = true
	tt := ui.NewTester(a.view, 760, 800)
	tt.Frame()
	r, ok := tt.Find("Clear Upcoming")
	if !ok {
		t.Fatal("compact clear action is missing")
	}
	if r.X < 0 || r.X+r.W > 760 {
		t.Fatalf("compact clear action is outside the window: %+v", r)
	}
	if err := tt.Click("Clear Upcoming"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if queue := a.pl.Queue(); len(queue) != 1 || queue[0].ID != "current" {
		t.Fatalf("queue after clear: %+v", queue)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "current" {
		t.Fatalf("current changed to %+v", cur)
	}
}

// The drawer restores focus to its Queue button when Escape closes it.
func TestQueueDrawerRestoresFocus(t *testing.T) {
	a, _ := queueApp()
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if err := tt.Click("Queue"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if a.queueOpen || !tt.Focused("Queue") {
		t.Fatalf("queue=%v, Queue focused=%v", a.queueOpen, tt.Focused("Queue"))
	}
}

// Clicking the backdrop closes the drawer without opening another player pane.
func TestQueueDrawerBackdropCloses(t *testing.T) {
	a, _ := queueApp()
	a.queueOpen = true
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	tt.ClickAt(20, 400)
	tt.Frame()
	if a.queueOpen || a.nowPlaying {
		t.Fatalf("queue=%v nowPlaying=%v", a.queueOpen, a.nowPlaying)
	}
}

// An unavailable upcoming row can still be removed, while the current row cannot.
func TestQueueDrawerRemovalRules(t *testing.T) {
	a, tracks := queueApp()
	tracks[1].Unavailable = true
	a.pl.Cue(tracks)
	a.queueOpen = true
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if err := tt.RightClick("Second"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove from Queue"); err != nil {
		t.Fatalf("%v; menu %q", err, tt.Menu())
	}
	tt.Frame()
	if q := a.pl.Queue(); len(q) != 2 || q[1].ID != "third" {
		t.Fatalf("queue after removing unavailable row: %+v", q)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "current" {
		t.Fatalf("playing %+v", cur)
	}
	if err := tt.RightClick("Current"); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"Remove from Queue", "Move Up in Queue", "Move Down in Queue"} {
		if err := tt.ChooseMenuItem(action); err == nil {
			t.Errorf("offered %s for the current row", action)
		}
	}
}

// A song menu adds a real queue row and suppresses the same stable track twice.
func TestSongMenuAddToQueueSkipsDuplicate(t *testing.T) {
	a := editTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	for range 2 {
		if err := tt.RightClick("宝船"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem("Add to Queue"); err != nil {
			t.Fatalf("%v; menu %q", err, tt.Menu())
		}
		tt.Frame()
	}
	if q := a.pl.Queue(); len(q) != 1 || q[0].ID != "2" {
		t.Fatalf("queue after duplicate adds: %+v", q)
	}
}

// An unavailable queue row cannot replace the current track.
func TestQueueDrawerUnavailableRowDoesNotPlay(t *testing.T) {
	a, tracks := queueApp()
	tracks[1].Unavailable = true
	a.pl.Cue(tracks)
	a.queueOpen = true
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "current" {
		t.Fatalf("playing %+v", cur)
	}
}
