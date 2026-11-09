package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// Old peers may ask this route, but even a full-access key cannot start an
// update in the privacy build. The original sharing and key guards remain.
func TestPrivacyRemoteUpdateIsInertAndRequiresAFullKey(t *testing.T) {
	t.Setenv("MAGPIE_ADDR", "")
	keys, secrets := newCaller(t, "Full", "Read only", "Held")
	if _, err := access.Update("access-key", access.Change{Key: keys[1].ID, ReadOnly: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := access.Update("limit-key", access.Change{Key: keys[2].ID, Limit: &access.Limit{Period: "day", Tokens: 1_000_000}}); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(settings.Settings{LAN: true, NoAutoUpdate: false, NoAutoDownload: false}); err != nil {
		t.Fatal(err)
	}
	h := lanGuard(New().Handler())
	do := func(from, host, origin, secret string) (int, string) {
		t.Helper()
		r := httptest.NewRequest("POST", provider.RemoteUpdatePath+"?version=v0.1.9999", nil)
		r.RemoteAddr, r.Host = from, host
		if origin != "" {
			r.Header.Set("Origin", origin)
			r.Header.Set("Sec-Fetch-Site", "cross-site")
			r.Header.Set("Sec-Fetch-Mode", "cors")
			r.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15")
		}
		if secret != "" {
			r.Header.Set("Authorization", "Bearer "+secret)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	const loop, lan, gw = "127.0.0.1:50123", "192.168.1.9:5000", "127.0.0.1:3425"
	for _, c := range []struct {
		why                        string
		from, host, origin, secret string
	}{
		{"this computer, no key", loop, gw, "", ""},
		{"a sandboxed frame, no key", loop, gw, "null", ""},
		{"an app's scheme, no key", loop, gw, "tauri://localhost", ""},
		{"a localhost page, no key", loop, gw, "http://evil.localhost:8080", ""},
		{"a rebound page, no key", loop, "evil.example:3425", "", ""},
		{"a foreign page, no key", loop, gw, "https://evil.example", ""},
		{"a foreign page with a full key", loop, gw, "https://evil.example", secrets[0]},
		{"another machine, no key", lan, gw, "", ""},
		{"another machine, wrong key", lan, gw, "", "sk-magpie-wrong"},
		{"a read-only key", lan, gw, "", secrets[1]},
		{"a read-only key here", loop, gw, "", secrets[1]},
		{"a held key", lan, gw, "", secrets[2]},
	} {
		if code, body := do(c.from, c.host, c.origin, c.secret); code < 400 || code == http.StatusNotFound || strings.Contains(body, `"updating"`) {
			t.Errorf("%s: %d %s", c.why, code, body)
		}
	}
	if code, body := do(lan, gw, "", secrets[1]); code != http.StatusForbidden || !strings.Contains(body, ReadOnlyCode) {
		t.Fatalf("read-only key: %d %s", code, body)
	}
	if code, body := do(lan, gw, "", secrets[2]); code != http.StatusForbidden || !strings.Contains(body, provider.KeyHeldCode) {
		t.Fatalf("held key: %d %s", code, body)
	}
	for _, from := range []string{loop, lan} {
		code, body := do(from, gw, "", secrets[0])
		var out provider.RemoteUpdate
		if code != http.StatusOK || json.Unmarshal([]byte(body), &out) != nil || out.State != "unsupported" || out.Why != "source" || out.Version != Version {
			t.Fatalf("full key cannot update from %s: %d %s", from, code, body)
		}
	}
	s := settings.Load()
	s.LAN = false
	if err := settings.Save(s); err != nil {
		t.Fatal(err)
	}
	if code, body := do(lan, gw, "", secrets[0]); code < 400 || code == http.StatusNotFound {
		t.Fatalf("not shared, another machine: %d %s", code, body)
	}
}
