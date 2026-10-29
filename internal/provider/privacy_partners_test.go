package provider

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestPrivacyPartnersAreOffByDefault(t *testing.T) {
	t.Setenv("MAGPIE_PARTNERS", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	resetPartners()
	t.Cleanup(resetPartners)
	if partnersSource() != "off" {
		t.Fatal("the default partner feed would contact the publisher")
	}
	transport := &privacyIconTransport{}
	was := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: transport}
	t.Cleanup(func() { http.DefaultClient = was })
	if got := Partners(); len(got) != 0 {
		t.Fatalf("default partners = %v", got)
	}
	if got := PartnersNow(time.Second); len(got) != 0 {
		t.Fatalf("default synchronous partners = %v", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	KeepPartnersFresh(ctx)
	if ctx.Err() != nil || transport.calls.Load() != 0 {
		t.Fatalf("default partner maintenance contacted a feed: context=%v, requests=%d", ctx.Err(), transport.calls.Load())
	}
}
