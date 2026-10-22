package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/update"
)

// The waiting update's notes, shown before it is installed, leave out the
// download links.
func TestUpdateNotesWithoutInstall(t *testing.T) {
	u := &updater{state: "ready", latest: &update.Release{Version: "0.1.605", Notes: "## New Features\n\n- A thing. (#470)\n\n### Install\n\nDownload it."}}
	if j := u.json(); j.Notes != "## New Features\n\n- A thing. (#470)" {
		t.Fatalf("%q", j.Notes)
	}
}

// The dialog's checkbox posts to whatsnew/today.
func TestWhatsNewTodayRoute(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	// one day for the post and the check, so a run across midnight agrees
	oldToday := today
	t.Cleanup(func() { today = oldToday })
	today = func() string { return "2026-09-30" }
	mux := http.NewServeMux()
	whatsNewRoutes(mux)
	post := func(body string) int {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/whatsnew/today", strings.NewReader(body)))
		return rec.Code
	}
	if c := post(`{"on":true}`); c != http.StatusNoContent || !quietToday() {
		t.Fatalf("on: %d %v", c, quietToday())
	}
	if c := post(`{"on":false}`); c != http.StatusNoContent || quietToday() {
		t.Fatalf("off: %d %v", c, quietToday())
	}
	if c := post(`nope`); c != http.StatusBadRequest {
		t.Fatalf("bad body: %d", c)
	}
}
