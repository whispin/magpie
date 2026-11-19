package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

// The row of a Remote magpie says what its last ask came to, in words
// the page translates: updating for a while, or why it didn't, with the
// command a container or a package manager is updated by.
func TestRemoteUpdateNote(t *testing.T) {
	provider.ForgetRemoteUpdatesForTest()
	t.Cleanup(provider.ForgetRemoteUpdatesForTest)
	now := time.Now()
	if j := remoteUpdateNote("office", now); j != nil {
		t.Fatalf("never asked: %+v", j)
	}
	cases := []struct {
		out      provider.RemoteUpdate
		say, tip string
	}{
		{provider.RemoteUpdate{State: "updating", Version: "v0.1.200"}, "updating to {v}", "{v}"},
		{provider.RemoteUpdate{State: "unsupported", Why: "container", Version: "0.1.4479"}, "can't update itself", "docker pull {image}"},
		{provider.RemoteUpdate{State: "unsupported", Why: "package", Manager: "Homebrew", Command: "brew upgrade magpie"}, "can't update itself", "{cmd}"},
		{provider.RemoteUpdate{State: "unsupported", Why: "not-writable"}, "can't update itself", "update it there"},
		{provider.RemoteUpdate{State: "off"}, "automatic updates off", "turned off"},
		{provider.RemoteUpdate{State: "old"}, "update it there", "too old"},
		{provider.RemoteUpdate{State: "refused"}, "update it there", "full access"},
	}
	for _, c := range cases {
		provider.SetRemoteUpdateForTest("office", c.out)
		j := remoteUpdateNote("office", now)
		if j == nil || j.Say != c.say || !strings.Contains(j.Tip, c.tip) {
			t.Errorf("%+v: %+v", c.out, j)
		}
	}
	// a container is pointed at the image of the version it was asked to
	// update to, by its own tag: :latest may hold another release
	// (fishmagic80 on X)
	provider.SetRemoteUpdateForTest("office", provider.RemoteUpdate{State: "unsupported", Why: "container", Version: "0.1.4479"})
	if j := remoteUpdateNote("office", now); j == nil || j.V != "0.1.4479" || j.Image != "ghcr.io/yetone/magpie:0.1.4479" || strings.Contains(j.Tip, "latest") {
		t.Errorf("container: %+v", j)
	}
	provider.SetRemoteUpdateForTest("office", provider.RemoteUpdate{State: "current"})
	if j := remoteUpdateNote("office", now); j != nil {
		t.Fatalf("current: %+v", j)
	}
	provider.SetRemoteUpdateForTest("office", provider.RemoteUpdate{State: "updating", Version: "v0.1.200"})
	if j := remoteUpdateNote("office", now.Add(time.Hour)); j != nil {
		t.Fatalf("updating, an hour on: %+v", j)
	}
}
