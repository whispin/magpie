package provider

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type privacyIconTransport struct{ calls atomic.Int32 }

func (p *privacyIconTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	p.calls.Add(1)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")), Header: make(http.Header), Request: r}, nil
}

func TestPluginIconsNeverFetch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	transport := &privacyIconTransport{}
	was := iconClient
	iconClient = func() *http.Client { return &http.Client{Transport: transport} }
	t.Cleanup(func() { iconClient = was })
	got := RepoIcons([]string{"https://tracking.example/icon.png?installation=private"}, time.Second)
	if got[0] != "" || transport.calls.Load() != 0 {
		t.Fatalf("displaying a plugin fetched its remote icon: icon=%q, requests=%d", got[0], transport.calls.Load())
	}
}
