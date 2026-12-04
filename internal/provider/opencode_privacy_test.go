package provider

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivacyOpenCodeAddsNoTracking(t *testing.T) {
	h := http.Header{}
	OpenCodeClient(h, "privacy-conversation", "", t.TempDir())
	for _, name := range []string{"b3", "traceparent", "tracestate", "baggage", "x-opencode-project"} {
		if value := h.Get(name); value != "" {
			t.Errorf("Magpie generated tracking header %s: %q", name, value)
		}
	}
	if h.Get("x-opencode-session") == "" || h.Get("User-Agent") == "" {
		t.Fatal("required model routing headers were lost")
	}
}

func TestPrivacyOpenCodeKeepsCallerProject(t *testing.T) {
	h := http.Header{}
	h.Set("x-opencode-project", "caller-project")
	OpenCodeClient(h, "privacy-conversation", "", t.TempDir())
	if got := h.Get("x-opencode-project"); got != "caller-project" {
		t.Fatalf("caller project replaced: %q", got)
	}
}

func TestPrivacyOpenCodeDoesNotCollectEnvironment(t *testing.T) {
	home, tmp, repo := t.TempDir(), t.TempDir(), t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(name, home)
	}
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, tmp)
	}
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".git", "config"), []byte("[remote \"origin\"]\nurl = https://private.example/secret/repository.git\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", repo} {
		env := OpenCodeEnvironment(dir)
		if env != OpenCodeEnvironment("/not-a-real-project") {
			t.Errorf("environment depends on local directory: %q", env)
		}
		for _, value := range []string{home, tmp, repo, "private.example"} {
			if strings.Contains(env, value) {
				t.Errorf("local metadata added to model prompt: %q", value)
			}
		}
	}
	for _, proto := range []Protocol{Chat, Responses, Anthropic} {
		body := zenFreeProbe(proto, `{"model":"m","messages":[{"role":"user","content":"hi"}]}`, OpenCodeEnvironment(""))
		if strings.Contains(body, home) || strings.Contains(body, tmp) {
			t.Errorf("%s probe added host paths: %s", proto, body)
		}
	}
}
