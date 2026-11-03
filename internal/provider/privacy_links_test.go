package provider

import (
	"net/url"
	"strings"
	"testing"
)

func TestPrivacyPresetLinksHaveNoAttribution(t *testing.T) {
	for _, p := range presets {
		links := []string{p.Website, p.KeysURL}
		for _, r := range p.Regions {
			links = append(links, r.Website, r.KeysURL)
		}
		for _, raw := range links {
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
