package provider

import (
	"sync"
	"time"
)

// Remote update replies remain a local compatibility data shape. This
// privacy build has no remote update sender, scheduler or installer.
const RemoteUpdatePath = "/v1/magpie/update"

// RemoteUpdate is RemoteUpdatePath's answer, and what is kept here of a
// remote's last ask.
type RemoteUpdate struct {
	// updating: it is being put in, and magpie restarts into it once
	// idle; current: nothing newer to put in; off: automatic updates are
	// turned off there; unsupported: it can't update itself (Why);
	// old: a magpie from before RemoteUpdatePath; refused: the key isn't
	// one of full access there
	State string `json:"state"`
	// Version is what the remote runs (as answered), or is updating to,
	// or can't update itself to (kept here)
	Version string `json:"version,omitempty"`
	// Why it can't: container, package, not-writable, source
	Why string `json:"why,omitempty"`
	// Manager and Command, a package manager's copy: its name and what
	// updates it
	Manager string `json:"manager,omitempty"`
	Command string `json:"command,omitempty"`
}

// remoteUpdates is the last ask of each remote, by provider id.
var remoteUpdates struct {
	sync.Mutex
	m map[string]remoteUpdateAsked
}

type remoteUpdateAsked struct {
	at  time.Time
	out RemoteUpdate
}

// remoteUpdateShown bounds display of legacy local status.
const remoteUpdateShown = 30 * time.Minute

// RemoteUpdateOf is what the Remote magpie id last answered an ask to
// update, when the row should say something of it: updating (for a
// while), or why it didn't.
func RemoteUpdateOf(id string, now time.Time) (RemoteUpdate, bool) {
	remoteUpdates.Lock()
	a, ok := remoteUpdates.m[id]
	remoteUpdates.Unlock()
	switch {
	case !ok, a.out.State == "current", a.out.State == "unknown":
		return RemoteUpdate{}, false
	case a.out.State == "updating" && now.Sub(a.at) > remoteUpdateShown:
		return RemoteUpdate{}, false
	}
	return a.out, true
}

// ForgetRemoteUpdatesForTest drops what remotes answered.
func ForgetRemoteUpdatesForTest() {
	remoteUpdates.Lock()
	remoteUpdates.m = nil
	remoteUpdates.Unlock()
}

// SetRemoteUpdateForTest keeps a local status fixture for the page tests.
func SetRemoteUpdateForTest(id string, out RemoteUpdate) {
	remoteUpdates.Lock()
	defer remoteUpdates.Unlock()
	if remoteUpdates.m == nil {
		remoteUpdates.m = map[string]remoteUpdateAsked{}
	}
	remoteUpdates.m[id] = remoteUpdateAsked{at: time.Now(), out: out}
}
