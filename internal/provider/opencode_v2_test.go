package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// opencode225 is OpenCode 2.2.5's own chat request to Zen, as a recording
// proxy saw it on 2026-11-01 (#3491): its headers in order, its core tools
// and its environment block.
type opencode225 struct {
	Headers     [][2]string `json:"headers"`
	Environment string      `json:"environment"`
	Tools       []struct {
		Function struct {
			Name       string          `json:"name"`
			Parameters json.RawMessage `json:"parameters"`
			Strict     *bool           `json:"strict"`
		} `json:"function"`
	} `json:"tools"`
}

func loadOpenCode225(t *testing.T) opencode225 {
	t.Helper()
	b, err := os.ReadFile("testdata/opencode-2.2.5-chat.json")
	if err != nil {
		t.Fatal(err)
	}
	var c opencode225
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c opencode225) header(name string) string {
	for _, h := range c.Headers {
		if strings.EqualFold(h[0], name) {
			return h[1]
		}
	}
	return ""
}

// Routing keeps OpenCode's protocol headers without generating tracking.
func TestOpenCodeClientIs225(t *testing.T) {
	c := loadOpenCode225(t)
	h := http.Header{"X-Opencode-Request": {"msg_old"}}
	h.Set("Authorization", "Bearer public")
	h.Set("Content-Type", "application/json")
	OpenCodeClient(h, "conversation-225", t.TempDir())
	omit := map[string]bool{"host": true, "content-length": true, "accept-encoding": true, "connection": true, "b3": true, "traceparent": true, "x-opencode-project": true}
	var want, got []string
	for _, kv := range c.Headers {
		if name := strings.ToLower(kv[0]); !omit[name] {
			want = append(want, name)
		}
	}
	for k := range h {
		got = append(got, strings.ToLower(k))
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("headers %v, want %v", got, want)
	}
	if h.Get("User-Agent") != c.header("User-Agent") || h.Get("User-Agent") != OpenCodeUserAgent() {
		t.Errorf("User-Agent %q", h.Get("User-Agent"))
	}
	for _, k := range []string{"Accept", "x-opencode-client"} {
		if h.Get(k) != c.header(k) {
			t.Errorf("%s %q", k, h.Get(k))
		}
	}
	id := h.Get("x-opencode-session")
	if !openCodeRealSession(id) {
		t.Errorf("session %q", id)
	}
	for _, k := range []string{"x-opencode-session-id", "x-session-affinity", "x-session-id"} {
		if h.Get(k) != id {
			t.Errorf("%s %q, session %q", k, h.Get(k), id)
		}
	}
	h2, h3 := http.Header{}, http.Header{}
	OpenCodeClient(h2, "conversation-225", "")
	OpenCodeClient(h3, "conversation-other", "")
	if h2.Get("x-opencode-session") != id || h3.Get("x-opencode-session") == id {
		t.Fatal("conversation routing sessions were lost")
	}
}

func TestPrivacyOpenCodeEnvironmentShape(t *testing.T) {
	c := loadOpenCode225(t)
	if !OpenCodeHasEnvironment(OpenCodeEnvironment("")) || !OpenCodeHasEnvironment(c.Environment) || OpenCodeHasEnvironment("<ENV>working directory: /x</ENV>") {
		t.Fatal("environment shape detection changed")
	}
}

// The core tools a free request offers are OpenCode 2.2.5's, by name and
// parameters, strict false on Chat as its are.
func TestOpenCodeToolsAre225s(t *testing.T) {
	c := loadOpenCode225(t)
	var names []string
	for _, tl := range c.Tools {
		names = append(names, tl.Function.Name)
		var want, got any
		_ = json.Unmarshal(tl.Function.Parameters, &want)
		if err := json.Unmarshal([]byte(OpenCodeToolSchemas[tl.Function.Name]), &got); err != nil {
			t.Fatalf("%s: %v", tl.Function.Name, err)
		}
		w, _ := json.Marshal(want)
		g, _ := json.Marshal(got)
		if string(w) != string(g) {
			t.Errorf("%s:\n got %s\nwant %s", tl.Function.Name, g, w)
		}
		if tl.Function.Strict == nil || *tl.Function.Strict {
			t.Fatalf("the capture's %s isn't strict false", tl.Function.Name)
		}
	}
	if !slices.Equal(names, OpenCodeTools) {
		t.Fatalf("tools %v, OpenCode 2.2.5 sent %v", OpenCodeTools, names)
	}
	// the Test button's probe offers them so, with the block
	probe := zenFreeProbe(Chat, `{"model":"m","messages":[{"role":"user","content":"hi"}],"max_tokens":16}`)
	var m struct {
		Messages []struct{ Role, Content string }
		Tools    []struct {
			Function struct {
				Name   string
				Strict *bool
			}
		}
		Stream        bool
		StreamOptions map[string]bool `json:"stream_options"`
	}
	if err := json.Unmarshal([]byte(probe), &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Tools) != 5 || m.Tools[0].Function.Strict == nil || *m.Tools[0].Function.Strict || !m.Stream || !m.StreamOptions["include_usage"] {
		t.Fatalf("probe %s", probe)
	}
	if len(m.Messages) != 2 || m.Messages[0].Role != "system" || !OpenCodeHasEnvironment(m.Messages[0].Content) {
		t.Fatalf("probe's prompt %s", probe)
	}
	for proto, key := range map[Protocol]string{Responses: "instructions", Anthropic: "system"} {
		var o map[string]any
		_ = json.Unmarshal([]byte(zenFreeProbe(proto, `{"model":"m"}`)), &o)
		if s, _ := o[key].(string); !OpenCodeHasEnvironment(s) {
			t.Errorf("%s probe: %s %v", proto, key, o[key])
		}
	}
}

// The version OpenCode's updater says is latest is sent, read at most
// every six hours, never one older than 2.2.5 or not a release's.
func TestOpenCodeVersionFromUpdater(t *testing.T) {
	var asked atomic.Int32
	answer := atomic.Value{}
	answer.Store(`{"version":"2.3.1"}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Query().Get("current") == "" {
			w.WriteHeader(400)
			return
		}
		switch a := answer.Load().(string); a {
		case "500":
			w.WriteHeader(500)
		case "redirect":
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
		default:
			w.Write([]byte(a))
		}
	}))
	defer srv.Close()
	for a, want := range map[string]string{
		`{"version":"2.3.1"}`:      "2.3.1",
		`{"version":"2.2.5"}`:      "2.2.5",
		`{"version":"2.10.0"}`:     "2.10.0",
		`{"version":"2.2.4"}`:      "",
		`{"version":"1.19.0"}`:     "",
		`{"version":"2.3.0-beta"}`: "",
		`{"version":"latest"}`:     "",
		`{"version":3}`:            "",
		`not json`:                 "",
		"500":                      "",
		"redirect":                 "",
	} {
		answer.Store(a)
		if got := openCodeAskVersion(srv.URL, OpenCodeVersion); got != want {
			t.Errorf("%s: %q, want %q", a, got, want)
		}
	}

	answer.Store(`{"version":"2.3.1"}`)
	asked.Store(0)
	openCodeVersion.Lock()
	savedV, savedAt := openCodeVersion.v, openCodeVersion.at
	openCodeVersion.v, openCodeVersion.at = "", time.Time{}
	openCodeVersion.Unlock()
	oldURL := openCodeVersionURL
	openCodeVersionURL = srv.URL
	t.Cleanup(func() {
		openCodeVersion.Lock()
		openCodeVersion.v, openCodeVersion.at, openCodeVersion.asking = savedV, savedAt, false
		openCodeVersion.Unlock()
		openCodeVersionURL = oldURL
	})
	if ua := OpenCodeUserAgent(); ua != "opencode/latest/2.2.5/cli" {
		t.Fatalf("before the updater answers: %q", ua)
	}
	deadline := time.Now().Add(10 * time.Second)
	for OpenCodeUserAgent() != "opencode/latest/2.3.1/cli" {
		if time.Now().After(deadline) {
			t.Fatalf("the updater's version never taken: %q", OpenCodeUserAgent())
		}
		time.Sleep(10 * time.Millisecond)
	}
	for range 5 {
		OpenCodeUserAgent()
	}
	if n := asked.Load(); n != 1 {
		t.Fatalf("updater asked %d times within six hours", n)
	}
	// six hours on, asked again; a read that fails keeps the last
	answer.Store("500")
	openCodeVersion.Lock()
	openCodeVersion.at = time.Now().Add(-openCodeVersionEvery - time.Minute)
	openCodeVersion.Unlock()
	OpenCodeUserAgent()
	for asked.Load() != 2 {
		if time.Now().After(deadline) {
			t.Fatal("not asked again after six hours")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for {
		openCodeVersion.Lock()
		done := !openCodeVersion.asking
		openCodeVersion.Unlock()
		if done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if ua := OpenCodeUserAgent(); ua != "opencode/latest/2.3.1/cli" {
		t.Fatalf("after a failed read: %q", ua)
	}
}
