package library

import (
	"errors"
	"net/http"
	"testing"
)

type privacyIconTransport struct{ calls int }

func (tr *privacyIconTransport) RoundTrip(*http.Request) (*http.Response, error) {
	tr.calls++
	return nil, errors.New("unexpected icon request")
}

func TestPrivacyBuiltinIconsNeverContactMagpie(t *testing.T) {
	tr := &privacyIconTransport{}
	was := client
	client = &http.Client{Transport: tr}
	t.Cleanup(func() { client = was })
	for _, server := range []MarketServer{selfServer(), browserServer(), searchServer(), visionServer()} {
		b, ct, err := Icon(server.Icon)
		if err != nil || ct != "image/png" || len(b) < 8 || string(b[:8]) != "\x89PNG\r\n\x1a\n" {
			t.Errorf("%s icon: %s, %d bytes, %v", server.ID, ct, len(b), err)
		}
	}
	if tr.calls != 0 {
		t.Fatalf("built-in icons made %d remote requests", tr.calls)
	}
}
