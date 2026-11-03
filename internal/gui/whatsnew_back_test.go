package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yetone/magpie/internal/update"
)

// Settings' older ranges would ask the release site. This build never does:
// a range comes back empty, and a source build has no releases either.
func TestWhatsNewBackRanges(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	reqs := 0
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		reqs++
	}))
	defer srv.Close()
	t.Setenv("MAGPIE_NOTES_FEED", srv.URL)
	t.Setenv("MAGPIE_UPDATE_FEED", srv.URL)
	oldV, oldNews, oldUp := Version, news, updates
	t.Cleanup(func() { Version, news, updates = oldV, oldNews, oldUp })
	Version = "0.1.1410"
	news = &whatsNew{after: "0.1.1408", pending: true, shown: true}
	updates = &updater{state: "latest", notesIn: "en"}
	mux := http.NewServeMux()
	whatsNewRoutes(mux)
	ask := func(q string) whatsNewJSON {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/whatsnew?all=1&lang=en"+q, nil))
		var j whatsNewJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
			t.Fatal(rec.Code, rec.Body.String(), err)
		}
		return j
	}
	for _, q := range []string{"", "&last=10", "&last=20", "&last=50", "&last=100", "&last=7"} {
		if j := ask(q); len(j.Releases) != 0 || j.Error != "" {
			t.Fatalf("%s: %+v, want no releases and no error", q, j)
		}
	}
	if reqs != 0 {
		t.Fatalf("release notes contacted the site %d times", reqs)
	}
	Version = "dev"
	if j := ask("&last=10"); len(j.Releases) != 0 || j.URL != "" {
		t.Fatalf("dev: %+v", j)
	}
	if !update.Released("0.1.1410") || update.Released("dev") {
		t.Fatal("release detection changed")
	}
}
