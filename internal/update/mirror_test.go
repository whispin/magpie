package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func updateHome(t *testing.T) {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
		t.Setenv(k, "")
	}
}

// #1886: CheckProxy's error, shown in the GUI and the CLI, names the
// proxy without its user and password.
func TestCheckProxyErrorShowsNoCredentials(t *testing.T) {
	for _, c := range []struct{ proxy, shown string }{
		{"ftp://alice:s3cret@10.0.0.2:21", `"ftp://10.0.0.2:21"`},
		{"socks4://ali%40ce:s3%3Acret@10.0.0.2:1080", `"socks4://10.0.0.2:1080"`},
		{"socks4://alice@10.0.0.2:1080", `"socks4://10.0.0.2:1080"`},
		{"http://alice:s3cret@", ""},
		{"alice:s3cret%zz@10.0.0.2:8080", ""},
	} {
		err := CheckProxy(c.proxy)
		if err == nil {
			t.Fatalf("%s taken as a proxy", c.proxy)
		}
		if c.shown != "" && !strings.Contains(err.Error(), c.shown) {
			t.Errorf("%s: %v, want it to name %s", c.proxy, err, c.shown)
		}
		for _, secret := range []string{"ali", "s3"} {
			if strings.Contains(err.Error(), secret) {
				t.Errorf("%s: %v shows %q", c.proxy, err, secret)
			}
		}
	}
}

// A download that fails through a mirror says it is the mirror's (#893):
// one that doesn't answer, answers 404, or sends another file, which is
// never kept; the GUI then offers GitHub itself. One from GitHub is no
// mirror's. Settings take a full https:// mirror only.
func TestMirrorFailuresAreTheMirrors(t *testing.T) {
	updateHome(t)
	body := []byte("new magpie")
	sum := sha256.Sum256(body)
	asset := Asset{URL: "https://github.com/yetone/magpie-releases/releases/download/v9.9.9/magpie-cli-linux-amd64", SHA256: hex.EncodeToString(sum[:])}
	tampered := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("not magpie")) }))
	defer tampered.Close()
	missing := httptest.NewServer(http.NotFoundHandler())
	defer missing.Close()
	// port 1 is refused at once and no test can listen on it, where a
	// closed server's port can be handed to the next server at once
	gone := "http://127.0.0.1:1/"
	for _, m := range []string{tampered.URL + "/", missing.URL + "/", gone} {
		path := filepath.Join(t.TempDir(), "magpie.new")
		err := fetch(WithMirror(context.Background(), m), asset, path)
		if err == nil || MirrorOf(err) != m || !strings.Contains(err.Error(), strings.TrimSuffix(m, "/")) {
			t.Errorf("through %s: %v (mirror %q)", m, err, MirrorOf(err))
		}
		if _, serr := os.Stat(path); !os.IsNotExist(serr) {
			t.Errorf("through %s the file was kept", m)
		}
	}
	// straight from a host that fails: no mirror's
	direct := Asset{URL: missing.URL + "/asset", SHA256: asset.SHA256}
	if err := fetch(context.Background(), direct, filepath.Join(t.TempDir(), "x")); err == nil || MirrorOf(err) != "" {
		t.Errorf("a direct failure: %v (mirror %q)", err, MirrorOf(err))
	}
	for _, bad := range []string{"", "http://mirror.example/", "mirror.example", "https://", "ftp://mirror.example/", "https://mirror.example/ x"} {
		if CheckMirrorURL(bad) == nil {
			t.Errorf("%q taken as a mirror", bad)
		}
	}
	for _, good := range []string{"https://mirror.example/", "https://mirror.example/gh", " https://mirror.example "} {
		if err := CheckMirrorURL(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
}
