package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/update"
)

// The AUR's magpie-bin installs /usr/bin/magpie, and with pkexec there
// magpie put its own download over the package's file on a restart, so
// pacman's database named one version and the disk had another, and the
// next yay upgrade wrote over it again (shuhai on Discord). A binary a
// package manager installed remains owned by it. This privacy build also
// leaves the release feed unasked, even when a legacy override is saved.
func TestUpdatePackagedLeavesItToTheManager(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/asset" {
			t.Errorf("a packaged binary downloaded the release")
		}
		json.NewEncoder(w).Encode(update.Release{Version: "0.1.11", URL: "https://github.com/yetone/magpie-releases/releases/tag/v0.1.11", Assets: map[string]update.Asset{
			update.BinaryAsset(): {URL: "http://" + r.Host + "/asset"},
		}})
	}))
	defer srv.Close()
	t.Setenv("MAGPIE_UPDATE_FEED", srv.URL)
	old := Version
	Version = "0.1.10"
	defer func() { Version = old }()
	wasE, wasP := canElevate, packagedBy
	defer func() { canElevate, packagedBy = wasE, wasP }()
	canElevate = func() bool { return true }

	dir := t.TempDir() // writable: ownership alone decides
	exe := filepath.Join(dir, "magpie")
	if err := os.WriteFile(exe, []byte("magpie"), 0o755); err != nil {
		t.Fatal(err)
	}
	packagedBy = func(string) *update.Packaged { return &update.Packaged{Manager: "pacman", Package: "magpie-bin"} }
	u := &updater{}
	u.placeExe(exe)
	if u.exe != "" || u.stuck != "package" || u.packaged == nil || u.packaged.Manager != "pacman" || u.packaged.Package != "magpie-bin" || u.packaged.Command() != "yay -S magpie-bin" {
		t.Fatalf("package ownership lost: exe %q, stuck %q, package %+v", u.exe, u.stuck, u.packaged)
	}
	u.check()
	j := u.json()
	if j.State != "latest" || j.Latest != "" || j.Error != "" || u.latest != nil || u.staged != "" {
		t.Fatalf("%+v %+v", j, j.Packaged)
	}
	if u.install(true) {
		t.Fatal("install put something in")
	}
	if b, _ := os.ReadFile(exe); string(b) != "magpie" {
		t.Fatalf("the package's file was changed: %q", b)
	}

	// An unmanaged binary is recognized too, but still asks no feed.
	packagedBy = func(string) *update.Packaged { return nil }
	u = &updater{}
	u.placeExe(exe)
	if u.exe != exe || u.stuck != "" {
		t.Fatalf("not packaged: exe %q, stuck %q", u.exe, u.stuck)
	}
	u.check()
	if j := u.json(); j.State != "latest" || j.Latest != "" || u.install(true) {
		t.Fatalf("unmanaged update was enabled: %+v", j)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("disabled updater made %d requests", got)
	}
}
