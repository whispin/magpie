package update

import (
	"testing"
)

const (
	enNotes  = "### Features\n\n- One thing (#1)\n\n### Install\n\nDownload it."
	zhNotes  = "### 新功能\n\n- 一件事 (#1)"
	twoNotes = enNotes + "\n\n<!-- lang:zh -->\n\n" + zhNotes + "\n"
)

// A release's notes are English, then Chinese below the marker (freecss on
// Discord: What's new should follow Settings' language). Notes from before
// are English alone, in any language.
func TestInLang(t *testing.T) {
	for _, c := range []struct{ md, lang, want string }{
		{twoNotes, "zh", zhNotes},
		{twoNotes, "en", enNotes},
		{twoNotes, "", enNotes},
		{"- old\n", "zh", "- old\n"},
		{enNotes + "\n<!-- lang:zh -->\n  \n", "zh", enNotes}, // no Chinese after all
		{zhNotes, "zh", zhNotes},                              // the site cut them already
	} {
		if got := InLang(c.md, c.lang); got != c.want {
			t.Errorf("InLang(%q, %q) = %q, want %q", c.md, c.lang, got, c.want)
		}
	}
}
