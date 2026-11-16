package gui

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Inspect the actual embedded executable assets, not translations or a
// list of controls: a dormant sender must not return with an upstream merge.
func TestPrivacyEmbeddedAssetsContainNoTelemetrySender(t *testing.T) {
	sender := regexp.MustCompile(`(?i)posthog\s*\.|cloudflareinsights\.com|navigator\.sendBeacon\s*\(|sentry\.init\s*\(|session_recording|enable_heatmaps`)
	files := 0
	err := fs.WalkDir(assets, "assets", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".js") && !strings.HasSuffix(name, ".html") {
			return nil
		}
		b, err := assets.ReadFile(name)
		if err != nil {
			return err
		}
		files++
		if hit := sender.Find(b); hit != nil {
			t.Errorf("%s contains a telemetry sender: %s", name, hit)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("no embedded executable assets inspected")
	}
}

func TestPrivacyPastedProviderDoesNotFetchIcons(t *testing.T) {
	b, err := assets.ReadFile("assets/pasteread.js")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "icons/favicon") {
		t.Fatal("pasted provider setup fetches an external icon before confirmation")
	}
}
