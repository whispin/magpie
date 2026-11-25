package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An upstream change to a deleted exporter must not restore even a dormant
// implementation: saved settings must have no sender left to activate.
func TestPrivacyBuildContainsNoRetiredExporters(t *testing.T) {
	for _, name := range []string{"internal/stats", "internal/otlp", "plugins/observability", "plugins/otel"} {
		root := filepath.Join("..", "..", filepath.FromSlash(name))
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			if !entry.IsDir() {
				t.Errorf("retired telemetry exporter source restored: %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrivacyBuildContainsNoPartnerCollectionOrIconRelay(t *testing.T) {
	for _, name := range []string{"internal/provider/partner_events.go", "internal/iconproxy"} {
		path := filepath.Join("..", "..", filepath.FromSlash(name))
		if _, err := os.Stat(path); err == nil {
			t.Errorf("privacy-sensitive source restored: %s", path)
		} else if !os.IsNotExist(err) {
			t.Errorf("stat %s: %v", path, err)
		}
	}

	for _, dir := range []string{"provider", "gui", "cli", "tui", "library"} {
		root := filepath.Join("..", dir)
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, forbidden := range []string{"CountPartner(", "countPluginPartner(", "PartnerCounts(", `"POST /api/partner"`, `"POST /api/page"`, "iconproxy.URL(", "internal/iconproxy", "https://usemagpie.ai/api/icon"} {
				if strings.Contains(string(source), forbidden) {
					t.Errorf("privacy-sensitive path %q remains in %s", forbidden, path)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrivacyBuildContainsNoPartnerReportingInGUI(t *testing.T) {
	for _, name := range []string{
		"internal/gui/assets/app.js",
		"internal/gui/assets/pluginpartners.js",
		"internal/gui/assets/plugins.js",
		"internal/gui/assets/pluginweek.js",
		"internal/gui/assets/plugins/library/client.js",
	} {
		source, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"countPartner(", "pmCounts", "plugincounts.js", "plugins/counts", "usersOf", "likesOf", "api(\"partner\"", "api(\"page\""} {
			if strings.Contains(string(source), forbidden) {
				t.Errorf("partner reporting path %q remains in %s", forbidden, name)
			}
		}
	}
}

func TestPrivacyBuildContainsNoRemoteUpdateSenders(t *testing.T) {
	for _, name := range []string{
		"internal/provider/remote_update.go",
		"internal/cli/providers_cli.go",
		"internal/cli/serve_update.go",
		"internal/gui/update.go",
		"internal/gui/update_remote.go",
		"internal/gateway/remote_update.go",
	} {
		source, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"AskRemoteUpdate(", "UpdateRemotes(", "KeepRemotesUpdated(", "serveUpdateAsked(", "updateAsked(", "SetUpdater(", "selfUpdater"} {
			if strings.Contains(string(source), forbidden) {
				t.Errorf("retired automatic remote-update path %q remains in %s", forbidden, name)
			}
		}
	}
}

func TestPrivacyBuildContainsNoCoreFeedReaders(t *testing.T) {
	for _, name := range []string{"internal/update/fallback.go", "internal/update/source.go", "internal/gui/assets/updatesource.js", "internal/gui/stable_install.go"} {
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(name))); err == nil {
			t.Errorf("retired core update source restored: %s", name)
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}

func TestPrivacyBuildContainsNoPluginReporting(t *testing.T) {
	for _, name := range []string{
		"internal/gui/plugins_counts.go",
		"internal/gui/assets/plugincounts.js",
		"internal/plugin/public.go",
		"internal/library/market_public.go",
		"site/pluginstats.js",
	} {
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(name))); err == nil {
			t.Errorf("plugin installation reporting source restored: %s", name)
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}

func TestPrivacyBuildContainsNoNotificationUpload(t *testing.T) {
	for _, name := range []string{"internal/bark", "internal/gui/bark_daily.go", "internal/gui/bark_text.go", "internal/gui/assets/bark.js"} {
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(name))); err == nil {
			t.Errorf("automatic notification/statistics upload source restored: %s", name)
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}

func TestPrivacyBuildContainsNoRemoteArchiveMaintenance(t *testing.T) {
	for _, name := range []string{"internal/gateway/archive_bucket.go", "internal/davsync/archive.go"} {
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(name))); err == nil {
			t.Errorf("remote request archive source restored: %s", name)
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}
