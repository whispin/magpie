package davsync

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// Configuring encrypted S3 backup must never upload private requests.
func TestRequestArchiveNeverUploadsToS3(t *testing.T) {
	newComputer(t).use(t)
	f, srv := newFakeS3(t)
	if err := Configure(f.config(srv)); err != nil {
		t.Fatal(err)
	}

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"c1","object":"chat.completion","model":"m1","choices":[{"index":0,"message":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "fake", Name: "Fake", Key: "vendor-key", Models: []string{"m1"}, Chat: up.URL + "/v1"}); err != nil {
		t.Fatal(err)
	}
	s := gateway.New()
	post := func() string {
		req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"fake/m1","messages":[{"role":"user","content":"hi"}]}`))
		req.Header.Set("Authorization", "Bearer gw-secret-123")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return rec.Header().Get(gateway.ArchiveHeader)
	}
	archived := func() (n int) {
		f.mu.Lock()
		defer f.mu.Unlock()
		for k := range f.objects {
			if strings.HasPrefix(k, "team x+y/magpie/archive/") {
				n++
			}
		}
		return n
	}

	// off
	if id := post(); id != "" {
		t.Fatalf("an archive id while off: %q", id)
	}
	time.Sleep(200 * time.Millisecond)
	if n := archived(); n != 0 {
		t.Fatalf("%d uploaded while off", n)
	}

	// The legacy synced switch must never upload request bodies.
	if err := settings.Save(settings.Settings{RequestArchive: true}); err != nil {
		t.Fatal(err)
	}
	if id := post(); id != "" {
		t.Fatalf("legacy S3 archive enabled: %s", id)
	}
	time.Sleep(200 * time.Millisecond)
	if n := archived(); n != 0 {
		t.Fatalf("%d private requests uploaded", n)
	}
}
