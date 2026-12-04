package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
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

// Settings' What's new with an update waiting lists every release after
// the one running up to it, not the update's alone (小八 on Discord: on
// 0.1.1398 with 0.1.1409 waiting, it showed 0.1.1409 and then 0.1.1398 and
// older), and only those: the releases the last update brought are
// installed (AlanWang1027713 on X: on 0.1.5475 upgraded from 0.1.5455 with
// 0.1.5477 waiting, Since the last update ran from 0.1.5456 under a Not
// installed yet heading of 0.1.5476 – 0.1.5477). The site's list is the
// shape magpie-releases had that day, with 0.1.1407 never released and
// each note's Install section.
func TestWhatsNewListsEveryReleaseUpToTheWaitingUpdate(t *testing.T) {
	t.Skip("update checks are removed from this privacy build (update.ErrDisabled)")
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	var list []update.Note
	for v := 1411; v >= 1396; v-- {
		if v == 1407 {
			continue
		}
		s := strconv.Itoa(v)
		list = append(list, update.Note{
			Version: "0.1." + s,
			Notes:   "## Bug Fixes\n\n- fix " + s + "\n\n## Install\n\n- macOS: [magpie-0.1." + s + "-mac-arm64.dmg](https://github.com/yetone/magpie-releases/releases/download/v0.1." + s + "/magpie-0.1." + s + "-mac-arm64.dmg)",
			URL:     "https://github.com/yetone/magpie-releases/releases/tag/v0.1." + s,
		})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"releases": list})
	}))
	defer srv.Close()
	t.Setenv("MAGPIE_NOTES_FEED", srv.URL)
	t.Setenv("MAGPIE_UPDATE_FEED", "http://127.0.0.1:1/")
	oldV, oldNews, oldUp := Version, news, updates
	t.Cleanup(func() { Version, news, updates = oldV, oldNews, oldUp })
	Version = "0.1.1398"
	// upgraded to 0.1.1398 from 0.1.1395 earlier: those since are kept too
	news = &whatsNew{after: "0.1.1395", pending: true, shown: true}
	mux := http.NewServeMux()
	whatsNewRoutes(mux)
	ask := func() whatsNewJSON {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/whatsnew?all=1&lang=en", nil))
		var j whatsNewJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
			t.Fatal(rec.Code, rec.Body.String(), err)
		}
		return j
	}
	got := func(j whatsNewJSON) (vs []string, pending []string) {
		for _, r := range j.Releases {
			vs = append(vs, r.Version)
			if r.Pending {
				pending = append(pending, r.Version)
			}
		}
		return
	}
	for _, state := range []string{"ready", "available", "downloading", "found"} {
		updates = &updater{state: state, notesIn: "en", latest: &update.Release{Version: "0.1.1409", Notes: "## Bug Fixes\n\n- fix 1409"}}
		vs, pending := got(ask())
		want := []string{"0.1.1409", "0.1.1408", "0.1.1406", "0.1.1405", "0.1.1404", "0.1.1403", "0.1.1402", "0.1.1401", "0.1.1400", "0.1.1399"}
		if !slices.Equal(pending, want) {
			t.Fatalf("%s: pending %v, want %v", state, pending, want)
		}
		// the installed 0.1.1398 and the 0.1.1396 and 0.1.1397 before it
		// are not in it
		if j := ask(); !slices.Equal(vs, want) || j.Total != 0 || j.Current != "0.1.1398" {
			t.Fatalf("%s: listed %v (total %d, current %s), want %v", state, vs, j.Total, j.Current, want)
		}
	}
	// nothing waiting: the last update's, none pending
	updates = &updater{state: "latest", notesIn: "en"}
	if vs, pending := got(ask()); !slices.Equal(vs, []string{"0.1.1398", "0.1.1397", "0.1.1396"}) || pending != nil {
		t.Fatalf("latest: %v pending %v", vs, pending)
	}
	// the site out of reach: the update's own notes alone
	news.notes = map[string][]update.Note{"en": {{Version: "0.1.1398", Notes: "- fix 1398"}}}
	srv.Close()
	updates = &updater{state: "ready", notesIn: "en", latest: &update.Release{Version: "0.1.1409", Notes: "## Bug Fixes\n\n- fix 1409", URL: "u"}}
	if vs, pending := got(ask()); !slices.Equal(vs, []string{"0.1.1409"}) || !slices.Equal(pending, []string{"0.1.1409"}) {
		t.Fatalf("offline: %v pending %v", vs, pending)
	}
	// nothing waiting, offline: the kept ones
	updates = &updater{state: "latest", notesIn: "en"}
	if vs, pending := got(ask()); !slices.Equal(vs, []string{"0.1.1398"}) || pending != nil {
		t.Fatalf("latest: %v pending %v", vs, pending)
	}
}
