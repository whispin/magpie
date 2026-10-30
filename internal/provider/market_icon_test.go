package provider

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/plugin"
)

// Market pictures use embedded data or a local cache, never a new URL fetch.
func TestPrivacyMarketIconsNeverFetch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version":1,"plugins":[
			{"package":"@magpie-community/agent-kilo","name":"Kilo Code","kind":"agent","community":true,"icon":"https://kilo.example/kilo.png","providers":["kilo-p"]},
			{"package":"@magpie-community/opencode-copilot-auth","name":"GitHub Copilot","icon":"githubcopilot","providers":["github-copilot"],"community":true},
			{"package":"@magpie-community/opencode-plain-auth","name":"Plain","icon":"http://plain.example/x.png","providers":["plain"],"community":true}
		]}`))
	}))
	defer srv.Close()
	t.Setenv("MAGPIE_PLUGIN_MARKET", srv.URL)
	plugin.RefreshMarket()
	t.Cleanup(plugin.RefreshMarket)
	plugin.Market(context.Background())

	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	fake := &privacyIconTransport{}
	was := iconClient
	iconClient = func() *http.Client { return &http.Client{Transport: fake} }
	t.Cleanup(func() { iconClient = was })
	kilo := plugin.Provider{ID: "kilo-p", Spec: "@magpie-community/agent-kilo"}
	got := PluginIcon(kilo)
	if strings.Contains(got, "://") {
		t.Fatalf("the market's https icon went to the page as %q", got)
	}
	if got != "" {
		t.Fatalf("uncached market icon = %q", got)
	}
	if ic := PluginOwnIcon("https://kilo.example/kilo.png"); ic != "" {
		t.Errorf("remote own icon = %q", ic)
	}
	if icons := RepoIcons([]string{"https://kilo.example/kilo.png"}, time.Second); icons[0] != "" {
		t.Errorf("remote repo icon = %q", icons)
	}
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	if ic := MarketIcon(data); !strings.HasPrefix(ic, "file:") {
		t.Errorf("embedded market icon = %q", ic)
	}
	if ic := MarketIcon(plugin.Icon(kilo.Spec, kilo.ID)); ic != got {
		t.Errorf("MarketIcon = %q, PluginIcon = %q", ic, got)
	}
	if ic := PluginIcon(plugin.Provider{ID: "github-copilot", Spec: "@magpie-community/opencode-copilot-auth"}); ic != "githubcopilot" {
		t.Errorf("a bundled name = %q", ic)
	}
	if ic := PluginIcon(plugin.Provider{ID: "plain", Spec: "@magpie-community/opencode-plain-auth"}); ic != "" {
		t.Errorf("plain http = %q, want refused", ic)
	}
	if n := fake.calls.Load(); n != 0 {
		t.Errorf("fetched %d times", n)
	}
}
