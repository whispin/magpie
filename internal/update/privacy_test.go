package update

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type privacyTransport struct{ requests int }

func (p *privacyTransport) RoundTrip(*http.Request) (*http.Response, error) {
	p.requests++
	return nil, errors.New("unexpected update request")
}

func TestPrivacyUpdateFeedsNeverContactNetwork(t *testing.T) {
	transport := &privacyTransport{}
	before := client
	client = &http.Client{Transport: transport}
	t.Cleanup(func() { client = before })
	ctx := context.Background()
	for _, lang := range []string{"", "en", "zh"} {
		if release, err := LatestIn(ctx, lang); release != nil || !errors.Is(err, ErrDisabled) {
			t.Errorf("LatestIn(%q) = %v, %v", lang, release, err)
		}
		if release, err := LatestEvery(ctx, lang); release != nil || !errors.Is(err, ErrDisabled) {
			t.Errorf("LatestEvery(%q) = %v, %v", lang, release, err)
		}
		if notes, err := NotesBetween(ctx, "0.1.1", "0.1.2", lang); len(notes) != 0 || err != nil {
			t.Errorf("NotesBetween(%q) = %v, %v", lang, notes, err)
		}
		if notes, err := NotesBack(ctx, "0.1.2", 10, lang); len(notes) != 0 || err != nil {
			t.Errorf("NotesBack(%q) = %v, %v", lang, notes, err)
		}
	}
	if transport.requests != 0 {
		t.Errorf("update feeds made %d requests", transport.requests)
	}
}
