package gui

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/yetone/magpie/internal/netproxy"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// Named proxies (the Network page's list): kept once, chosen by reference
// wherever a proxy can be chosen. The page is sent the address without its
// login, the username and whether a password is set; the password is
// written and never read back, as the GitHub token is.

// savedProxyJSON is a saved proxy as the page sees it.
type savedProxyJSON struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	User    string `json:"user,omitempty"`
	HasPass bool   `json:"hasPass,omitempty"`
	// an SSH server's: whether a private key is kept, and the SHA256
	// fingerprint of the host key trusted for it
	HasKey  bool   `json:"hasKey,omitempty"`
	HostKey string `json:"hostKey,omitempty"`
	// Uses is where it is chosen: Settings' own two, then providers,
	// accounts and keys
	Uses []proxyUseJSON `json:"uses,omitempty"`
}

type proxyUseJSON struct {
	Where    string `json:"where,omitempty"` // "global" or "plugins"; else a provider
	Provider string `json:"provider,omitempty"`
	Account  string `json:"account,omitempty"`
}

func savedProxies() []savedProxyJSON {
	cur := settings.Load()
	var out []savedProxyJSON
	for _, p := range cur.Proxies {
		ref := settings.ProxyRef(p.ID)
		row := savedProxyJSON{ID: p.ID, Name: p.Name, URL: p.URL, User: p.User, HasPass: p.Pass != "", HasKey: p.Key != ""}
		if p.HostKey != "" {
			row.HostKey = netproxy.HostKeyFingerprint(p.HostKey)
		}
		if strings.TrimSpace(cur.Proxy) == ref {
			row.Uses = append(row.Uses, proxyUseJSON{Where: "global"})
		}
		if strings.TrimSpace(cur.PluginProxy) == ref {
			row.Uses = append(row.Uses, proxyUseJSON{Where: "plugins"})
		}
		for _, u := range provider.ProxyUses(p.ID) {
			row.Uses = append(row.Uses, proxyUseJSON{Provider: u.Provider, Account: u.Account})
		}
		out = append(out, row)
	}
	return out
}

// proxyIn is what the page sends to save a proxy. A nil Pass or
// Key keeps the saved one (an edit that left it blank). Trust drops the
// SSH host key trusted for it, so the one the server presents now is
// trusted instead.
type proxyIn struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	URL   string  `json:"url"`
	User  string  `json:"user"`
	Pass  *string `json:"pass"`
	Key   *string `json:"key"`
	Trust bool    `json:"trustNewKey"`
}

func (in proxyIn) named(cur []settings.NamedProxy) settings.NamedProxy {
	p := settings.NamedProxy{ID: strings.TrimSpace(in.ID), Name: in.Name, URL: strings.TrimSpace(in.URL), User: strings.TrimSpace(in.User)}
	var old settings.NamedProxy
	for _, c := range cur {
		if c.ID == p.ID && p.ID != "" {
			old = c
		}
	}
	if in.Pass != nil {
		p.Pass = *in.Pass
	} else {
		p.Pass = old.Pass
	}
	if in.Key != nil {
		p.Key = strings.TrimSpace(*in.Key)
		if p.Key != "" {
			p.Key += "\n" // a PEM's last line ends in one
		}
	} else {
		p.Key = old.Key
	}
	// a host key is the server's: it goes with the address it was
	// trusted at
	if !in.Trust && old.URL == p.URL {
		p.HostKey = old.HostKey
	}
	return p
}

// sshLogin is whether saving p changes how its SSH server is logged in
// to, from old: then the login is tried before the save.
func sshLogin(p, old settings.NamedProxy) bool {
	return p.URL != old.URL || p.User != old.User || p.Pass != old.Pass || p.Key != old.Key || p.HostKey == ""
}

func handleProxySave(rw http.ResponseWriter, r *http.Request) {
	var in proxyIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(rw, err)
		return
	}
	s := settings.Load()
	p := in.named(s.Proxies)
	found := false
	var old settings.NamedProxy
	for _, c := range s.Proxies {
		if c.ID == p.ID && p.ID != "" {
			old = c
		}
	}
	if p.IsSSH() {
		if err := settings.CheckSSHProxy(p); err != nil {
			fail(rw, err)
			return
		}
		if sshLogin(p, old) {
			// logged in to once before it is kept: a refused login says
			// why here, and the server's key is trusted from now on
			key, err := netproxy.CheckSSH(r.Context(), p)
			if err != nil {
				fail(rw, err)
				return
			}
			p.HostKey = key
		}
	}
	if p.ID == "" {
		p.ID = settings.NewProxyID()
	}
	for i := range s.Proxies {
		if s.Proxies[i].ID == p.ID {
			s.Proxies[i], found = p, true
		}
	}
	if !found {
		s.Proxies = append(s.Proxies, p)
	}
	if err := settings.Save(s); err != nil {
		fail(rw, err)
		return
	}
	netproxy.CloseSSH(p.ID) // its tunnel logs in again, as saved
	provider.ProxyEdited()  // Claude Code's env holds an address, not the name
	writeJSON(rw, settingsState())
}

func handleProxyDelete(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(rw, err)
		return
	}
	s := settings.Load()
	var keep []settings.NamedProxy
	for _, p := range s.Proxies {
		if p.ID != in.ID {
			keep = append(keep, p)
		}
	}
	if len(keep) == len(s.Proxies) {
		writeJSON(rw, settingsState())
		return
	}
	for _, row := range savedProxies() {
		if row.ID == in.ID && len(row.Uses) > 0 {
			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(rw).Encode(map[string]any{"error": "the proxy is in use", "uses": row.Uses})
			return
		}
	}
	s.Proxies = keep
	if err := settings.Save(s); err != nil {
		fail(rw, err)
		return
	}
	netproxy.CloseSSH(in.ID)
	writeJSON(rw, settingsState())
}

func proxyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/proxies/save", handleProxySave)
	mux.HandleFunc("POST /api/proxies/delete", handleProxyDelete)
}
