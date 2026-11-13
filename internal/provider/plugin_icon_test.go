package provider

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/plugin"
)

// Embedded pictures and existing local caches remain usable without
// asking a plugin's icon server which computers are displaying it.
func TestPluginOwnIcon(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("MAGPIE_PLUGIN_MARKET", "off")
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	ic := PluginIcon(plugin.Provider{ID: "google", Spec: "lemon-plugin", Icon: data})
	if !strings.HasPrefix(ic, "file:") {
		t.Fatalf("data URI icon = %q", ic)
	}
	if f := IconFile(strings.TrimPrefix(ic, "file:")); f == "" {
		t.Fatalf("%q isn't a stored picture", ic)
	}
	if got := PluginIcon(plugin.Provider{ID: "google", Spec: "lemon-plugin"}); got != "gemini-color" {
		t.Errorf("no icon given = %q", got)
	}
	pp := plugin.Provider{ID: "lemon", Spec: "lemon-plugin", Icon: "https://lemon.example/icon.png"}
	if got := PluginIcon(pp); got != "" {
		t.Errorf("uncached remote icon = %q", got)
	}
	// A cache left by an earlier version is local data, not a new fetch.
	sum := sha256.Sum256([]byte(pp.Icon))
	plugIcons.Lock()
	keepPlugIcon(hex.EncodeToString(sum[:16]), ic)
	plugIcons.Unlock()
	if got := PluginIcon(pp); got != ic {
		t.Errorf("cached remote icon = %q, want %q", got, ic)
	}
	big := "data:image/png;base64," + base64.StdEncoding.EncodeToString(append(png, make([]byte, MaxIcon)...))
	for _, bad := range []string{"http://lemon.example/icon.png", "javascript:alert(1)", "data:text/html,<b>x</b>", "https://127.0.0.1/icon.png", "https://localhost/icon.png", "file:///etc/passwd", big} {
		if got := PluginIcon(plugin.Provider{ID: "lemon", Spec: "lemon-plugin", Icon: bad}); got != "" {
			t.Errorf("%.40q taken as %q", bad, got)
		}
	}
	plugIcons.Lock()
	plugIcons.from = ""
	plugIcons.Unlock()
	old := time.Now().Add(-2 * time.Hour)
	for _, name := range keptPluginIcons() {
		os.Chtimes(IconFile(name), old, old)
	}
	pruneIcons(file{})
	if got := PluginIcon(pp); got != ic {
		t.Errorf("after a restart and a prune = %q, want %q", got, ic)
	}
}

func TestRepoIconsUseEmbeddedPictures(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	got := RepoIcons([]string{"https://gaccode.example/favicon.png", "", data}, time.Second)
	if got[0] != "" || got[1] != "" || !strings.HasPrefix(got[2], "file:") {
		t.Fatalf("repository icons = %q", got)
	}
}

// /api/providers asks for every plugin provider's icon on each answer: a
// kept icon found on disk isn't looked for again within iconSeenFor, and
// one removed is given up (and fetched again) once that has passed.
func TestKeptIconNotLookedForEachAsk(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("MAGPIE_PLUGIN_MARKET", "off")

	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	pp := plugin.Provider{ID: "lemon", Spec: "lemon-plugin", Icon: data}
	ic := PluginIcon(pp)
	if !strings.HasPrefix(ic, "file:") {
		t.Fatalf("icon = %q", ic)
	}
	if again := PluginIcon(pp); again != ic {
		t.Fatalf("asked again = %q, want %q", again, ic)
	}
	f := IconFile(strings.TrimPrefix(ic, "file:"))
	if err := os.Remove(f); err != nil {
		t.Fatal(err)
	}
	// within the minute: the file isn't looked for, so nothing finds it
	// gone and stores the picture again
	if got := PluginIcon(pp); got != ic {
		t.Errorf("removed within iconSeenFor = %q, want %q", got, ic)
	}
	if _, err := os.Stat(f); err == nil {
		t.Errorf("the file was looked for within iconSeenFor and stored again")
	}
	// past it: looked for, gone, and the data URI stored again
	plugIcons.Lock()
	for k := range plugIcons.seen {
		plugIcons.seen[k] = time.Now().Add(-iconSeenFor - time.Second)
	}
	plugIcons.tried = map[string]time.Time{}
	plugIcons.Unlock()
	if got := PluginIcon(pp); !strings.HasPrefix(got, "file:") {
		t.Errorf("past iconSeenFor = %q", got)
	} else if _, err := os.Stat(IconFile(strings.TrimPrefix(got, "file:"))); err != nil {
		t.Errorf("stored again: %v", err)
	}
}
