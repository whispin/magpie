package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivacyWebsiteCannotReadLocalTheme(t *testing.T) {
	fresh(t)
	t.Setenv("MAGPIE_SITE_ORIGIN", "https://custom.example")
	t.Setenv("MAGPIE_OMARCHY", "1")
	h := lanGuard(New().Handler())
	for _, origin := range []string{"https://usemagpie.ai", "https://www.usemagpie.ai", "https://custom.example", ""} {
		for _, method := range []string{http.MethodGet, http.MethodOptions} {
			r := httptest.NewRequest(method, "/v1/magpie/omarchy", nil)
			r.RemoteAddr = "127.0.0.1:5000"
			r.Host = "127.0.0.1:3425"
			r.Header.Set("Origin", origin)
			r.Header.Set("Access-Control-Request-Private-Network", "true")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
				t.Errorf("%s from %q exposes the retired theme route: %d", method, origin, w.Code)
			}
			if w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("Access-Control-Allow-Private-Network") != "" || strings.Contains(w.Body.String(), "\"vars\"") {
				t.Errorf("%s from %q exposes local metadata: %v %s", method, origin, w.Header(), w.Body)
			}
		}
	}
}
