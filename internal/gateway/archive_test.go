package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

// archiveBytes reads the real local archive after its writer has finished.
func archiveBytes(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	filepath.Walk(LocalArchive().Dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(path, ".json") {
			rel, e := filepath.Rel(LocalArchive().Dir, path)
			if e != nil {
				t.Fatal(e)
			}
			data, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			out["archive/"+filepath.ToSlash(rel)] = data
		}
		return nil
	})
	return out
}

// archiveVendor answers a chat request, with a cookie of its own, and
// keeps nothing of what it was sent.
type archiveVendor struct{}

func (archiveVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	io.ReadAll(r.Body)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Set-Cookie", "vendor_session=abc123; HttpOnly")
	io.WriteString(w, `{"id":"c1","object":"chat.completion","model":"m1","choices":[{"index":0,"message":{"role":"assistant","content":"done"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`)
}

const archiveKey = "sk-proj-abcdefghijklmnopqrstuvwxyz0123456789"

func archivePost(t *testing.T, s *Server) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"model":"fake/m1","messages":[{"role":"user","content":"deploy with ` + archiveKey + `"}],"api_key":"named-secret"}`
	req := httptest.NewRequest("POST", "/v1/chat/completions?key=query-secret&beta=true", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer magpie-gateway-key")
	req.Header.Set("x-api-key", "another-secret")
	req.Header.Set("Cookie", "sid=cookie-secret")
	req.Header.Set("User-Agent", "claude-cli/2.1.0")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	archivePending.Wait()
	return rec
}

// Off, as it is unless turned on, nothing is archived: no upload, no id on
// the call or its response — even with a bucket there to take it.
func TestArchiveOff(t *testing.T) {
	fresh(t)
	serveOn(t, "fake", "k", []string{"m1"}, archiveVendor{})
	s := New()
	for _, legacy := range []bool{false, true} {
		if err := settings.Save(settings.Settings{RequestArchive: legacy}); err != nil {
			t.Fatal(err)
		}
		rec := archivePost(t, s)
		if len(archiveBytes(t)) != 0 || rec.Header().Get(ArchiveHeader) != "" || s.Recent()[0].Archive != "" {
			t.Fatalf("legacy remote switch recorded a call: %v", legacy)
		}
	}
}

// On, a call goes to archive/<date>/<id>.json, the date its own in UTC and
// the id on the response and the call; the headers and bodies both ways
// are there with every secret taken out.
func TestArchiveOn(t *testing.T) {
	fresh(t)
	serveOn(t, "fake", "k", []string{"m1"}, archiveVendor{})
	settings.Save(settings.Settings{RequestArchiveLocal: true})

	s := New()
	rec := archivePost(t, s)
	id := rec.Header().Get(ArchiveHeader)
	if !regexp.MustCompile(`^\d{6}-[0-9a-f]{16}$`).MatchString(id) {
		t.Fatalf("id %q", id)
	}
	// the date is the one the call carries, in UTC, not the clock read
	// again here, which a UTC midnight can fall between
	c := s.Recent()[0]
	date := c.Time.UTC().Format("2006-01-02")
	name := date + "/" + id
	if c.Archive != name || c.wire != nil {
		t.Fatalf("call archive %q, want %q", c.Archive, name)
	}
	if p, ok := ArchiveName(date, id); !ok || p != "archive/"+name+".json" {
		t.Fatalf("ArchiveName %q %v", p, ok)
	}
	data, ok := archiveBytes(t)["archive/"+name+".json"]
	if !ok || len(archiveBytes(t)) != 1 {
		t.Fatalf("uploaded %v", keys(archiveBytes(t)))
	}
	for _, secret := range []string{archiveKey, "named-secret", "magpie-gateway-key", "another-secret", "cookie-secret", "abc123", "query-secret"} {
		if strings.Contains(string(data), secret) {
			t.Errorf("%s in the archive:\n%s", secret, data)
		}
	}
	var a Archived
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	if a.ID != name || a.Call.Model != "fake/m1" || a.Call.Status != 200 || a.Call.RequestBody != "" || a.Call.Archive != name {
		t.Errorf("call %+v", a.Call)
	}
	if a.Request.Method != "POST" || a.Request.Path != "/v1/chat/completions?beta=true&key=%5BREDACTED%5D" ||
		a.Request.Headers["Authorization"][0] != "[REDACTED]" || a.Request.Headers["User-Agent"][0] != "claude-cli/2.1.0" ||
		!strings.Contains(a.Request.Body, "deploy with [REDACTED:API_KEY]") || !strings.Contains(a.Request.Body, `"api_key":"[REDACTED]"`) {
		t.Errorf("request %+v", a.Request)
	}
	if a.Response.Status != 200 || a.Response.Headers[ArchiveHeader][0] != id || !strings.Contains(a.Response.Body, `"content":"done"`) {
		t.Errorf("response %+v", a.Response)
	}

}

// The archive's names are only ever a date and an id of magpie's shape,
// never a path out of the archive folder.
func TestArchiveName(t *testing.T) {
	for _, c := range [][2]string{{"2026-10-01", "../backup"}, {"../x", "a"}, {"2026-13-01", "a"}, {"2026-10-01", ""}, {"2026-10-01", "A/b"}} {
		if n, ok := ArchiveName(c[0], c[1]); ok {
			t.Errorf("%v named %q", c, n)
		}
	}
}

// longVendor answers with a reply far longer than the 256 KB Recent calls
// keeps, ending in RES-TAIL: one JSON body, or, asked to stream, a stream
// of many small events.
type longVendor struct{}

func (longVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	// Words that don't repeat: the same few words over and over with no
	// break is a loop the loop guard ends (#1489).
	var sb strings.Builder
	for i := 0; sb.Len() < 450_000; i++ {
		fmt.Fprintf(&sb, "word%d ", i)
	}
	words := sb.String() // 450 KB
	if !strings.Contains(string(b), `"stream":true`) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"c1","object":"chat.completion","model":"m1","choices":[{"index":0,"message":{"role":"assistant","content":"`+words+`RES-TAIL"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	for i := range 1000 {
		io.WriteString(w, `data: {"id":"c1","object":"chat.completion.chunk","model":"m1","choices":[{"index":0,"delta":{"content":"`+words[i*450:(i+1)*450]+`"}}]}`+"\n\n")
	}
	io.WriteString(w, `data: {"id":"c1","object":"chat.completion.chunk","model":"m1","choices":[{"index":0,"delta":{"content":"RES-TAIL"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`+"\n\ndata: [DONE]\n\n")
}

// The archive keeps each body whole, not the first 256 KB Recent calls
// shows, a stream's too (#447): its files are gone once it is uploaded,
// and the call's row in the usage log names where it is kept.
func TestArchiveWholeBodies(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint("stream=", stream), func(t *testing.T) {
			fresh(t)
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			serveOn(t, "fake", "k", []string{"m1"}, longVendor{})
			settings.Save(settings.Settings{RequestArchiveLocal: true})

			s := New()
			body := `{"model":"fake/m1","stream":` + fmt.Sprint(stream) + `,"messages":[{"role":"user","content":"` + strings.Repeat("sit amet ", 40000) + `REQ-TAIL"}]}`
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(body)))
			archivePending.Wait()
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), "RES-TAIL") {
				t.Fatalf("%d %.300s", rec.Code, rec.Body)
			}
			c := s.Recent()[0]
			if !c.RequestTruncated || !c.ResponseTruncated || len(c.RequestBody) != callBodyLimit {
				t.Errorf("Recent calls keeps %d, cut %v %v", len(c.RequestBody), c.RequestTruncated, c.ResponseTruncated)
			}
			data := archiveBytes(t)["archive/"+c.Archive+".json"]
			var a Archived
			if err := json.Unmarshal(data, &a); err != nil {
				t.Fatalf("%v: %v", keys(archiveBytes(t)), err)
			}
			if a.Request.Body != body || a.Request.Size != int64(len(body)) || a.Request.Truncated {
				t.Errorf("request kept %d of %d, size %d, cut %v", len(a.Request.Body), len(body), a.Request.Size, a.Request.Truncated)
			}
			// the reply as the vendor sent it, under its own model name;
			// the agent got the name it asked for
			sent := namedAs(rec.Body.String(), "m1")
			if a.Response.Body != sent || a.Response.Size != int64(len(sent)) || a.Response.Truncated {
				t.Errorf("response kept %d of %d, size %d, cut %v", len(a.Response.Body), len(sent), a.Response.Size, a.Response.Truncated)
			}
			if u := lastUsage(t); u.Archive == "" || u.Archive != c.Archive {
				t.Errorf("usage row names archive %q, the call %q", u.Archive, c.Archive)
			}
			// the Routing page's request names it too, for its bodies to be
			// read back once the recent calls have let them go
			if rts := s.Trace(context.Background(), 0, 0).Routes; len(rts) != 1 || rts[0].Archive != c.Archive || c.Route != rts[0].ID {
				t.Errorf("route names archive %q (call %q, route %d of %d)", rts[0].Archive, c.Archive, c.Route, rts[0].ID)
			}
			if left, _ := os.ReadDir(tmp); len(left) != 0 {
				t.Errorf("files left behind: %v", left)
			}
		})
	}
}

// Past RequestArchiveMaxMB a body is cut, said so, and its whole size kept.
func TestArchiveLimit(t *testing.T) {
	fresh(t)
	t.Setenv("TMPDIR", t.TempDir())
	serveOn(t, "fake", "k", []string{"m1"}, archiveVendor{})
	settings.Save(settings.Settings{RequestArchiveLocal: true, RequestArchiveMaxMB: 1})

	s := New()
	body := `{"model":"fake/m1","messages":[{"role":"user","content":"` + strings.Repeat("sit amet ", 150000) + `"}]}`
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(body)))
	archivePending.Wait()
	var a Archived
	if err := json.Unmarshal(archiveBytes(t)["archive/"+s.Recent()[0].Archive+".json"], &a); err != nil {
		t.Fatal(err)
	}
	if !a.Request.Truncated || a.Request.Size != int64(len(body)) || a.Request.Body != body[:1<<20] {
		t.Errorf("kept %d of %d, size %d, cut %v", len(a.Request.Body), len(body), a.Request.Size, a.Request.Truncated)
	}
	if a.Response.Truncated || !strings.Contains(a.Response.Body, `"content":"done"`) {
		t.Errorf("response %+v", a.Response)
	}
}

// A call with the archive off names no archive in the usage log.
func TestArchiveOffUsage(t *testing.T) {
	fresh(t)
	serveOn(t, "fake", "k", []string{"m1"}, archiveVendor{})

	archivePost(t, New())
	if u := lastUsage(t); u.Archive != "" {
		t.Errorf("archive %q while off", u.Archive)
	}
}

func keys(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// memBucket is an in-memory archive bucket for tests.
type memBucket struct {
	mu   sync.Mutex
	objs map[string][]byte
	err  error
}

func (b *memBucket) Put(_ context.Context, name string, data []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.err != nil {
		return b.err
	}
	b.objs[name] = append([]byte(nil), data...)
	return nil
}

// archiveTo sets ArchiveBucket to return b for the duration of the test.
func archiveTo(t *testing.T, b *memBucket) {
	t.Helper()
	was := ArchiveBucket
	ArchiveBucket = func() (Putter, bool) { return b, true }
	t.Cleanup(func() { ArchiveBucket = was })
}
