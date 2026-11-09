package library

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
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

func TestPrivacyMarketIconsUseOnlyLocalBytes(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tr := &privacyIconTransport{}
	was := client
	client = &http.Client{Transport: tr}
	t.Cleanup(func() { client = was })
	const remote = "https://github.com/privacy-market-owner.png?size=96"
	if b, _, err := Icon(remote); err == nil || len(b) != 0 {
		t.Fatal("uncached remote icon returned bytes", err)
	}
	if tr.calls != 0 {
		t.Fatalf("displaying an uncached market icon made %d remote requests", tr.calls)
	}
	sum := sha256.Sum256([]byte(remote))
	file := marketCache(filepath.Join("icons", hex.EncodeToString(sum[:16])))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, magpieIcon, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file+".type", []byte("image/png"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, ct, err := Icon(remote)
	if err != nil || ct != "image/png" || string(b) != string(magpieIcon) {
		t.Fatalf("cached market icon: %s, %v", ct, err)
	}
	if tr.calls != 0 {
		t.Fatalf("cached icon made %d remote requests", tr.calls)
	}
}
