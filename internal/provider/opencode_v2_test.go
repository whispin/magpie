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

// opencodeChat is OpenCode 2.4.4's own chat request to Zen's free tier, as a
// recording proxy saw it on 2026-12-02 (CorrectRoad on X; 2.2.5's on
// 2026-11-01 for #3491): its headers in order, its tools and its
// environment block.
//
// magpie sends the same protocol headers without the capture's tracking:
// no b3 or traceparent trace, no x-opencode-project, and an environment
// block that names no host path, Git repository or platform.
type opencodeChat struct {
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

func loadOpenCodeChat(t *testing.T) opencodeChat {
	t.Helper()
	b, err := os.ReadFile("testdata/opencode-2.4.4-chat.json")
	if err != nil {
		t.Fatal(err)
	}
	var c opencodeChat
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c opencodeChat) header(name string) string {
	for _, h := range c.Headers {
		if strings.EqualFold(h[0], name) {
			return h[1]
		}
	}
	return ""
}

// #3491: Zen's free tier answers 429 "Free models work in OpenCode" to
// OpenCode 1.x's request shape. A request to OpenCode's gateway carries
// the headers OpenCode 2.4.4 sent, by name, with values of the same
// shape: its User-Agent, Content-Encoding gzip (CorrectRoad on X), one
// session id in all four session headers, and no 1.x x-opencode-request.
// It carries no tracing or project id: b3, traceparent and
// x-opencode-project are not magpie's to make up, and an upstream
// capture's values are host-specific.
func TestOpenCodeClientIs244(t *testing.T) {
	c := loadOpenCodeChat(t)
	h := http.Header{"X-Opencode-Request": {"msg_old"}}
	// what the gateway and Sign put on beside OpenCodeClient
	h.Set("Authorization", "Bearer public")
	h.Set("Content-Type", "application/json")
	OpenCodeClient(h, "conversation-244", "", t.TempDir())
	// and the body, gzipped as the gateway sends it
	defer OpenCodeGzipForTests(true)()
	req, _ := http.NewRequest("POST", "https://opencode.ai/inference/openai/v1/chat/completions", nil)
	req.Header = h
	OpenCodeCompressed(req, []byte(`{"model":"deepseek-v4.1-flash-free"}`))
	if h.Get("Content-Encoding") != c.header("Content-Encoding") {
		t.Errorf("Content-Encoding %q, OpenCode sent %q", h.Get("Content-Encoding"), c.header("Content-Encoding"))
	}

	transport := map[string]bool{"host": true, "content-length": true, "accept-encoding": true, "connection": true}
	tracking := map[string]bool{"b3": true, "traceparent": true, "x-opencode-project": true}
	var want, got []string
	for _, kv := range c.Headers {
		if name := strings.ToLower(kv[0]); !transport[name] && !tracking[name] {
			want = append(want, name)
		}
	}
	for k := range h {
		got = append(got, strings.ToLower(k))
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("headers\n got %v\nwant %v", got, want)
	}
	for name := range tracking {
		if v := h.Get(name); v != "" {
			t.Errorf("generated %s: %q", name, v)
		}
	}
	if ua := h.Get("User-Agent"); ua != c.header("User-Agent") || ua != OpenCodeUserAgent() {
		t.Errorf("User-Agent %q, OpenCode 2.4.4 sent %q", ua, c.header("User-Agent"))
	}
	for _, k := range []string{"Accept", "x-opencode-client"} {
		if h.Get(k) != c.header(k) {
			t.Errorf("%s %q, OpenCode sent %q", k, h.Get(k), c.header(k))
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
	// a conversation's next request keeps its session; another one gets its own
	h2 := http.Header{}
	OpenCodeClient(h2, "conversation-244", "", "")
	h3 := http.Header{}
	OpenCodeClient(h3, "conversation-other", "", "")
	if h2.Get("x-opencode-session") != id || h3.Get("x-opencode-session") == id {
		t.Errorf("conversation routing sessions were lost: %q %q", h2.Get("x-opencode-session"), h3.Get("x-opencode-session"))
	}
	// a project header a caller sent is its own; none is made up here
	h4 := http.Header{"X-Opencode-Project": {"caller-chosen"}}
	OpenCodeClient(h4, "conversation-244", "", t.TempDir())
	if h4.Get("x-opencode-project") != "caller-chosen" {
		t.Errorf("a caller's project header was changed: %q", h4.Get("x-opencode-project"))
	}
}

// The environment block keeps OpenCode's <env> shape, which Zen's free
// tier looks for, without the host's directory, Git metadata or platform.
func TestOpenCodeEnvironmentIsShapeOnly(t *testing.T) {
	c := loadOpenCodeChat(t)
	dir := t.TempDir()
	block := OpenCodeEnvironment(dir)
	if !OpenCodeHasEnvironment(block) || !OpenCodeHasEnvironment(c.Environment) || OpenCodeHasEnvironment("<ENV>working directory: /x</ENV>") {
		t.Fatal("environment shape detection changed")
	}
	for _, v := range []string{dir, c.Environment, "Platform:", "git repo", "Workspace root", "/Users/", "Prefer "} {
		if v != "" && strings.Contains(block, v) {
			t.Errorf("environment block carries %q:\n%s", v, block)
		}
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" && strings.Contains(block, home) {
		t.Errorf("environment block carries the home folder:\n%s", block)
	}
}

// The tools a free request offers are OpenCode 2.4.4's, by name and
// parameters, strict false on Chat as its are.
func TestOpenCodeToolsAre244s(t *testing.T) {
	c := loadOpenCodeChat(t)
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
		t.Fatalf("tools %v, OpenCode 2.4.4 sent %v", OpenCodeTools, names)
	}
	// the Test button's probe offers them so, with the block
	probe := zenFreeProbe(Chat, `{"model":"m","messages":[{"role":"user","content":"hi"}],"max_tokens":16}`, OpenCodeEnvironment(""))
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
	if len(m.Tools) != len(OpenCodeTools) || m.Tools[0].Function.Strict == nil || *m.Tools[0].Function.Strict || !m.Stream || !m.StreamOptions["include_usage"] {
		t.Fatalf("probe %s", probe)
	}
	if len(m.Messages) != 2 || m.Messages[0].Role != "system" || !OpenCodeHasEnvironment(m.Messages[0].Content) {
		t.Fatalf("probe's prompt %s", probe)
	}
	for proto, key := range map[Protocol]string{Responses: "instructions", Anthropic: "system"} {
		var o map[string]any
		_ = json.Unmarshal([]byte(zenFreeProbe(proto, `{"model":"m"}`, OpenCodeEnvironment(""))), &o)
		if s, _ := o[key].(string); !OpenCodeHasEnvironment(s) {
			t.Errorf("%s probe: %s %v", proto, key, o[key])
		}
	}
}

// The version OpenCode's updater says is latest is sent, read at most
// every six hours, never one older than OpenCodeVersion (2.4.4, the first
// release of 2.4.x that gzips its bodies as magpie does) or not a
// release's.
func TestOpenCodeVersionFromUpdater(t *testing.T) {
	var asked atomic.Int32
	answer := atomic.Value{}
	answer.Store(`{"version":"2.4.6"}`)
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
		`{"version":"2.4.6"}`:      "2.4.6",
		`{"version":"2.4.4"}`:      "2.4.4",
		`{"version":"2.4.3"}`:      "",
		`{"version":"2.3.1"}`:      "",
		`{"version":"2.10.0"}`:     "2.10.0",
		`{"version":"2.2.5"}`:      "",
		`{"version":"1.19.0"}`:     "",
		`{"version":"2.5.0-beta"}`: "",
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

	answer.Store(`{"version":"2.4.6"}`)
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
	if ua := OpenCodeUserAgent(); ua != "opencode/latest/2.4.4/cli" {
		t.Fatalf("before the updater answers: %q", ua)
	}
	deadline := time.Now().Add(10 * time.Second)
	for OpenCodeUserAgent() != "opencode/latest/2.4.6/cli" {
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
	if ua := OpenCodeUserAgent(); ua != "opencode/latest/2.4.6/cli" {
		t.Fatalf("after a failed read: %q", ua)
	}
}
