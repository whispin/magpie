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
	for _, name := range []string{
		"internal/update/fallback.go",
		"internal/update/source.go",
		"internal/update/hook.go",
		"internal/settings/updatehook.go",
		"internal/gui/assets/updatesource.js",
		"internal/gui/assets/updatehook.js",
		"internal/gui/stable_install.go",
	} {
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

func TestPrivacyReleaseRunsOnlyOnMainPush(t *testing.T) {
	path := filepath.Join("..", "..", ".github", "workflows", "release.yml")
	workflow, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := string(workflow)
	header, _, ok := strings.Cut(source, "jobs:")
	if !ok {
		t.Fatal("release workflow has no jobs")
	}
	if !strings.Contains(header, "push:") || !strings.Contains(header, "branches: [main]") || strings.Contains(header, "workflow_dispatch") {
		t.Errorf("release runs outside pushes to main:\n%s", header)
	}
	if !strings.Contains(source, "if: github.event_name == 'push' \u0026\u0026 github.ref == 'refs/heads/main'") {
		t.Error("release job is not guarded to pushes of main")
	}
}

func TestReleasePublishesWindowsDesktopWithoutCLI(t *testing.T) {
	path := filepath.Join("..", "..", ".github", "workflows", "release.yml")
	workflow, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := string(workflow)
	start := strings.Index(source, "  build-windows:")
	if start < 0 {
		t.Fatal("release workflow has no Windows desktop job")
	}
	end := strings.Index(source[start:], "  build-linux:")
	if end < 0 {
		t.Fatal("Windows desktop job is not followed by the Linux job")
	}
	job := source[start : start+end]
	if !strings.Contains(job, "make release-windows") {
		t.Error("Windows job does not build the desktop binaries")
	}
	// Windows still ships the desktop app only. The terminal-only CLI is
	// Linux's (build-linux-cli, release-cli TARGETS=linux/…): the Windows
	// .exe releases are the GUI, and a magpie-cli-*.exe beside them would be
	// picked up by updates as a second, GUI-less Windows build.
	if strings.Contains(source, "release-cli TARGETS=\"windows/") || strings.Contains(source, "magpie-cli-windows") {
		t.Error("release workflow builds Windows CLI binaries")
	}
	if !strings.Contains(source, "needs: [meta, build-windows, build-linux, build-linux-cli, build-darwin]") {
		t.Error("release job does not depend on the Windows desktop build")
	}
	if !strings.Contains(job, "path: dist/magpie-windows-*.exe") {
		t.Error("Windows job does not limit its artifact to Windows desktop binaries")
	}
}

func TestReleasePublishesLinuxCLIForBothArches(t *testing.T) {
	path := filepath.Join("..", "..", ".github", "workflows", "release.yml")
	workflow, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := string(workflow)
	start := strings.Index(source, "  build-linux-cli:")
	if start < 0 {
		t.Fatal("release workflow has no Linux CLI job")
	}
	end := strings.Index(source[start:], "  build-darwin:")
	if end < 0 {
		t.Fatal("Linux CLI job is not followed by the macOS job")
	}
	job := source[start : start+end]
	for _, want := range []string{
		"goarch: amd64",
		"goarch: arm64",
		"make release-cli TARGETS=\"${{ matrix.goos }}/${{ matrix.goarch }}\"",
		"CGO_ENABLED: '0'",
		"path: dist/magpie-cli-${{ matrix.goos }}-${{ matrix.goarch }}",
	} {
		if !strings.Contains(job, want) {
			t.Errorf("Linux CLI job lacks %q", want)
		}
	}
	// the release job has to wait for them, or the assets never ship
	if !strings.Contains(source, "needs: [meta, build-windows, build-linux, build-linux-cli, build-darwin]") {
		t.Error("release job does not depend on the Linux CLI build")
	}
}

func TestPrivacyBuildContainsNoGroupShareReporting(t *testing.T) {
	for _, name := range []string{
		"internal/groupshare/groupshare.go",
		"internal/gui/groups_share.go",
		"internal/gui/assets/plugins/routing/client.js",
		"internal/gui/assets/plugins/routing/routing.css",
	} {
		source, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"Report(", "Like(", "Liked(", "/api/groups/report", "/api/groups/like", "groups/like", "rt-gal-like", "rt-ggal-like", "stats.InstallID"} {
			if strings.Contains(string(source), forbidden) {
				t.Errorf("shared-group reporting path %q remains in %s", forbidden, name)
			}
		}
	}
	chatpush, err := os.ReadFile(filepath.Join("..", "..", "internal", "chatpush", "chatpush.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(chatpush), "usemagpie.ai") {
		t.Error("chatpush still references usemagpie.ai")
	}
}
