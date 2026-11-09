package gateway

import (
	"net/http"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/provider"
)

// remoteUpdate retains the authenticated route for older peers, but this
// privacy build never downloads, installs or restarts from a remote ask.
func (s *Server) remoteUpdate(w http.ResponseWriter, r *http.Request) {
	if !local(r) && !sharedWith(r) {
		writeError(w, provider.Chat, http.StatusForbidden, "magpie is updated from another machine only when it is shared on the local network (Settings → Network and sharing → Share on local network) and the request carries its API key")
		return
	}
	if fromBrowser(r) {
		writeError(w, provider.Chat, http.StatusForbidden, "magpie doesn't update itself when a web page asks")
		return
	}
	who := access.Caller(r.Context())
	if who.KeyID == "" || who.ReadOnly {
		writeError(w, provider.Chat, http.StatusUnauthorized, "updating magpie takes an enabled magpie gateway key with full access (Gateway → Gateway keys), sent as Authorization: Bearer <key> or x-api-key, from this computer too")
		return
	}
	if refuseHeld(w, r, "this gateway key is held to a budget, models or accounts, so it doesn't update magpie: use a key with full access") {
		return
	}
	out := provider.RemoteUpdate{State: "unsupported", Why: "source", Version: Version}
	writeJSON(w, http.StatusOK, out)
}
