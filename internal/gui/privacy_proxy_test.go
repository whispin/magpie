package gui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivacyProxyDiagnosticsDoNotExposeNetworkIdentity(t *testing.T) {
	h := Handler(nil, nil)
	// A cancelled request also prevents the old diagnostic from reaching a
	// real server. A registered old route still handles it instead of 404.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, path := range []string{"/api/proxy/check", "/api/proxies/test"} {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader(`{}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusNotFound {
			t.Errorf("retired external IP diagnostic %s answered %d, want 404", path, w.Code)
		}
	}
}
