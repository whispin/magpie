package gui

import (
	"net/http/httptest"
	"testing"
)

// The language a page names: zh for any Chinese, en for anything else.
func TestAskedLang(t *testing.T) {
	for q, want := range map[string]string{"": "", "?lang=zh": "zh", "?lang=zh-CN": "zh", "?lang=en": "en", "?lang=fr": "en", "?all=1&lang=zh": "zh"} {
		r := httptest.NewRequest("GET", "/api/whatsnew"+q, nil)
		if got := askedLang(r); got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
}
