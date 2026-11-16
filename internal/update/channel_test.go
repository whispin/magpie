package update

import (
	"fmt"
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

// stableFor saves Settings' Update channel for one test and puts the one
// before back after it.
func stableFor(t *testing.T, channel string) {
	t.Helper()
	before := settings.Load()
	s := before
	s.UpdateChannel = channel
	if err := settings.Save(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { settings.Save(before) })
}

// What's new after a Stable update is every release since the one
// installed, read as one list: the cap of 40 is every version's only.
func TestStableNotesAreAll(t *testing.T) {
	var notes []Note
	for i := 1; i <= 120; i++ {
		notes = append(notes, Note{Version: fmt.Sprintf("0.1.%d", 1000+i), Notes: fmt.Sprintf("- change %d", i)})
	}
	stableFor(t, "")
	if got := Between(notes, "0.1.1000", "0.1.1120"); len(got) != MaxNotes || got[0].Version != "0.1.1120" {
		t.Fatalf("every version: %d notes, first %s", len(got), got[0].Version)
	}
	stableFor(t, settings.UpdateStable)
	got := Between(notes, "0.1.1000", "0.1.1120")
	if len(got) != 120 || got[0].Version != "0.1.1120" || got[119].Version != "0.1.1001" {
		t.Fatalf("stable: %d notes", len(got))
	}
	if MostNotes() != StableMaxNotes {
		t.Fatalf("MostNotes on stable: %d", MostNotes())
	}
	// Daily's update is a day of releases, read as one list too
	stableFor(t, settings.UpdateDaily)
	if got := Between(notes, "0.1.1000", "0.1.1120"); len(got) != 120 || MostNotes() != StableMaxNotes {
		t.Fatalf("daily: %d notes, MostNotes %d", len(got), MostNotes())
	}
}

// Settings take "stable", "daily" or nothing; anything else is refused, and the
// value is kept as saved.
func TestUpdateChannelSaved(t *testing.T) {
	stableFor(t, settings.UpdateStable)
	if got := settings.Load().UpdateChannel; got != "stable" || !Stable() {
		t.Fatalf("saved stable, read %q", got)
	}
	stableFor(t, settings.UpdateDaily)
	if got := settings.Load().UpdateChannel; got != "daily" || Stable() || Channel() != "daily" {
		t.Fatalf("saved daily, read %q", got)
	}
	stableFor(t, settings.UpdateStable)
	for _, bad := range []string{"Stable", "beta", "every", " stable", "Daily", "weekly"} {
		s := settings.Load()
		s.UpdateChannel = bad
		if err := settings.Save(s); err == nil {
			t.Errorf("%q was saved", bad)
		}
	}
	if got := settings.Load().UpdateChannel; got != "stable" {
		t.Fatalf("a refused save changed it: %q", got)
	}
}
