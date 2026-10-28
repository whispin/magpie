package source

import (
	"net/http"
	"testing"
)

func TestPrivacyAuthenticatedGitHubStaysOfficial(t *testing.T) {
	t.Setenv("MAGPIE_MIRRORS", "on")
	t.Setenv("MAGPIE_GITHUB_MIRROR", "https://gh.example")
	chinaOn(t)
	for name, send := range map[string]func(*http.Client, *http.Request) (*http.Response, error){
		"fallback": Do,
		"faithful": DoFaithful,
	} {
		for _, raw := range []string{
			"https://api.github.com/repos/private-owner/private-repo/commits?path=secret/SKILL.md&sha=private-ref",
			"https://github.com/private-owner/private-repo/archive/private-ref.tar.gz",
			"https://raw.githubusercontent.com/private-owner/private-repo/private-ref/SKILL.md",
			"https://codeload.github.com/private-owner/private-repo/tar.gz/private-ref",
			"https://raw.githubusercontent.com/magpie-community/plugins/main/plugins.json",
		} {
			t.Run(name+"/"+raw, func(t *testing.T) {
				rt := &recordedTransport{}
				req, err := http.NewRequest(http.MethodGet, raw, nil)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer private-token")
				resp, err := send(&http.Client{Transport: rt}, req)
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				if len(rt.requests) != 1 || rt.requests[0] != raw {
					t.Fatalf("private URL reached a mirror: %q", rt.requests)
				}
				if rt.auth[0] != "Bearer private-token" || req.Header.Get("Authorization") != "Bearer private-token" {
					t.Fatal("official request lost its credentials")
				}
			})
		}
	}
}
