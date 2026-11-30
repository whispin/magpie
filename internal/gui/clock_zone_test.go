package gui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
	"github.com/yetone/magpie/internal/testenv"
)

// The routes the times are set on outside the Settings save keep the
// zone the page sends with them: a ChatGPT account's own warm-up time.
func TestTimeRoutesKeepTheZone(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	if err := os.MkdirAll(settings.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	testenv.Zone(t, time.UTC)
	call := func(path, body string) {
		t.Helper()
		rec := httptest.NewRecorder()
		Handler(nil, nil).ServeHTTP(rec, httptest.NewRequest("POST", path, strings.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	call("/api/settings/codex-warm-at", `{"user":"A@example.com","at":"06:00","zone":"Asia/Shanghai"}`)
	s := settings.Load()
	if s.ClockIn(settings.ClockCodexWarmOf("a@example.com"), time.Local).String() != "Asia/Shanghai" {
		t.Fatalf("zones kept: %v", s.ClockZones)
	}
	// set with no zone (an older page), each is on the computer's clock
	if err := provider.SetCodexWarmAt("a@example.com", "07:00", ""); err != nil {
		t.Fatal(err)
	}
	if s := settings.Load(); s.ClockZones != nil {
		t.Fatalf("zones kept: %v", s.ClockZones)
	}
}
