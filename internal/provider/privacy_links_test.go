package provider

import (
	"net/url"
	"strings"
	"testing"
)

func TestPrivacyPresetLinksHaveNoAttribution(t *testing.T) {
	for _, p := range presets {
		for _, raw := range []string{p.Website, p.KeysURL} {
			if raw == "" {
				continue
			}
			u, err := url.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			for key := range u.Query() {
				if k := strings.ToLower(key); k == "aff" || k == "ref" || strings.HasPrefix(k, "utm_") {
					t.Errorf("%s sends attribution in %s", p.ID, raw)
				}
			}
		}
	}
}
