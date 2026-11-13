package provider

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/plugin"
)

// PluginIcon is the icon a plugin's provider shows: the picture its plugin
// gives it (the auth hook's icon, or package.json's magpie.icon), kept as
// a picture given by hand is, else the one the plugin market gives it.
func PluginIcon(pp plugin.Provider) string {
	if ic := pluginOwnIcon(pp.Icon); ic != "" {
		return ic
	}
	return MarketIcon(plugin.Icon(pp.Spec, pp.ID))
}

// MarketIcon is an icon the plugin market (registry.json) gives, as the
// page can show it. A bundled icon's name is given as it is. A picture
// (an https URL or a data:image URI) uses embedded data or a local cache,
// as a plugin's own picture does, and is "" until it is in: the page never
// loads a remote URL itself, and an icon("https://…") would look for a
// bundled file of that name.
func MarketIcon(said string) string {
	if MarketPicture(said) {
		return pluginOwnIcon(said)
	}
	return said
}

// MarketPicture is whether a market icon is a picture to fetch or decode
// (anything with a scheme or a path in it) rather than a bundled icon's
// name.
func MarketPicture(said string) bool { return strings.ContainsAny(said, ":/") }

// PluginOwnIcon is the Icon value of a picture a plugin gave (a data:image
// URI or an https URL), "" while there is none to show: an agent a
// plugin adds shows it as a provider's does.
func PluginOwnIcon(said string) string { return pluginOwnIcon(said) }

// plugIcons are the pictures plugins gave, by their hash: the Icon value
// each is kept as, and when an embedded picture was last tried.
var plugIcons struct {
	sync.Mutex
	from  string // the file they were read from
	kept  map[string]string
	tried map[string]time.Time
	// seen is when each kept icon's file was last found on disk: within
	// iconSeenFor it is not looked for again. /api/providers asks for
	// every plugin provider's icon, and a stat each was a fifth of its
	// time on a real account's 26 providers
	seen map[string]time.Time
}

// iconSeenFor is how long a kept icon found on disk is taken to be there
// still: one removed is noticed within it.
const iconSeenFor = time.Minute

func plugIconsPath() string { return filepath.Join(filepath.Dir(Path()), "plugin-icons.json") }

func loadPlugIcons() {
	if plugIcons.from == plugIconsPath() {
		return
	}
	plugIcons.from = plugIconsPath()
	plugIcons.kept, plugIcons.tried, plugIcons.seen = map[string]string{}, map[string]time.Time{}, map[string]time.Time{}
	if b, err := os.ReadFile(plugIcons.from); err == nil {
		_ = json.Unmarshal(b, &plugIcons.kept)
	}
}

func keepPlugIcon(k, icon string) {
	plugIcons.kept[k] = icon
	delete(plugIcons.tried, k)
	if b, err := json.Marshal(plugIcons.kept); err == nil {
		_ = os.MkdirAll(filepath.Dir(plugIcons.from), 0o755)
		_ = os.WriteFile(plugIcons.from, b, 0o644)
	}
}

// pluginOwnIcon is the Icon value of the picture a plugin gave, "" while
// there is none to show. A data:image URI is kept at once. A URL may use
// an already cached picture but never triggers a download: displaying a
// plugin must not disclose this computer to an icon server.
func pluginOwnIcon(said string) string {
	if said == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(said))
	k := hex.EncodeToString(sum[:16])
	plugIcons.Lock()
	defer plugIcons.Unlock()
	loadPlugIcons()
	if ic := plugIcons.kept[k]; ic != "" {
		if t, ok := plugIcons.seen[k]; ok && time.Since(t) < iconSeenFor {
			return ic
		}
		if f := IconFile(strings.TrimPrefix(ic, iconPrefix)); f != "" {
			if _, err := os.Stat(f); err == nil {
				plugIcons.seen[k] = time.Now()
				return ic
			}
		}
		delete(plugIcons.seen, k)
	}
	if t, ok := plugIcons.tried[k]; ok && time.Since(t) < time.Hour {
		return ""
	}
	plugIcons.tried[k] = time.Now()
	if len(said) > 11 && strings.EqualFold(said[:11], "data:image/") {
		if b := dataURI(said[len("data:"):]); b != nil {
			if ic, err := StoreIcon(b); err == nil {
				keepPlugIcon(k, ic)
				return ic
			}
		}
		return ""
	}
	return ""
}

// RepoIcons are the Icon values of the pictures plugins not installed yet
// give in their package.json (repositories tagged magpie-plugin), checked
// and kept as an installed plugin's are: "" where there is none to show.
// Only embedded pictures and existing local caches are used. The wait
// argument remains for callers, but this build starts no remote downloads.
func RepoIcons(said []string, _ time.Duration) []string {
	out := make([]string, len(said))
	for i, s := range said {
		out[i] = pluginOwnIcon(s)
	}
	return out
}

// keptPluginIcons are the names of the stored pictures plugins gave, which
// pruneIcons leaves.
func keptPluginIcons() []string {
	plugIcons.Lock()
	defer plugIcons.Unlock()
	loadPlugIcons()
	var out []string
	for _, ic := range plugIcons.kept {
		if name, ok := strings.CutPrefix(ic, iconPrefix); ok {
			out = append(out, name)
		}
	}
	return out
}
