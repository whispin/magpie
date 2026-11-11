//go:build !nogui

package gui

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/settings"
)

func TestPrivacyLegacyBarkSettingsCannotUpload(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	var uploads atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uploads.Add(1)
		fmt.Fprint(w, `{"code":200}`)
	}))
	defer remote.Close()
	if err := os.MkdirAll(settings.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := fmt.Sprintf(`{"barkServer":%q,"barkKey":"synthetic-key","barkDaily":"00:00"}`, remote.URL)
	if err := os.WriteFile(settings.Path(), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	handler := Handler(nil, nil)
	for _, path := range []string{"/api/bark/test", "/api/settings/bark"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("POST", path, strings.NewReader(`{}`)))
		if rec.Code != http.StatusNotFound {
			t.Errorf("removed upload route %s answered %d", path, rec.Code)
		}
	}
	n := &notifier{err: errors.New("native notifications unavailable in test")}
	n.once.Do(func() {})
	for _, kind := range []string{"magpie-alert-", "magpie-signin-", turnNotice, maskNotice} {
		n.sendAs(kind, "private account and folder", "private usage statistics")
	}
	time.Sleep(100 * time.Millisecond)
	if got := uploads.Load(); got != 0 {
		t.Fatalf("legacy Bark configuration uploaded private notifications %d times", got)
	}
}
