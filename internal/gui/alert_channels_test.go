//go:build !nogui

package gui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/chatpush"
	"github.com/yetone/magpie/internal/settings"
)

func alertSandbox(t *testing.T) {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	if err := os.MkdirAll(settings.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
}

// fakeChat is a Telegram Bot API or a Discord webhook server that keeps
// what it was sent, and answers code.
type fakeChat struct {
	mu   sync.Mutex
	got  []map[string]any
	path []string
	code int
	*httptest.Server
}

func newFakeChat(t *testing.T, code int) *fakeChat {
	f := &fakeChat{code: code}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(b, &m)
		f.mu.Lock()
		f.got, f.path = append(f.got, m), append(f.path, r.URL.Path)
		code := f.code
		f.mu.Unlock()
		switch {
		case code == http.StatusNoContent:
			w.WriteHeader(code)
		case code/100 == 2:
			w.Write([]byte(`{"ok":true,"result":{"message_id":1}}`))
		default:
			w.WriteHeader(code)
			w.Write([]byte(`{"ok":false,"error_code":500,"description":"down","message":"down"}`))
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeChat) sent() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.got...)
}

// fakeTelegram points the Bot API at f for the test.
func fakeTelegram(t *testing.T, f *fakeChat) {
	old := chatpush.TelegramAPI
	chatpush.TelegramAPI = f.URL
	t.Cleanup(func() { chatpush.TelegramAPI = old })
}

const (
	tgToken = "7123456789:AAHguiTokenForTestsOnly_abcdefghij"
	dcHook  = "/api/webhooks/1311234567890123456/guiWebhookTokenForTestsOnly-abcdefghijk"
)

// Telegram and Discord are saved with their secrets kept away from the
// page, tested only when configured, and kept when the Settings form saves.
func TestAlertChannelsSettingAndTest(t *testing.T) {
	alertSandbox(t)
	tg, dc := newFakeChat(t, 200), newFakeChat(t, http.StatusNoContent)
	fakeTelegram(t, tg)
	hook := dc.URL + dcHook
	call := func(method, path, body string) (int, string) {
		t.Helper()
		rec := httptest.NewRecorder()
		Handler(nil, nil).ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec.Code, rec.Body.String()
	}
	for _, to := range []string{"telegram", "discord"} {
		if code, _ := call("POST", "/api/alert-channels/test", `{"to":"`+to+`"}`); code == http.StatusOK {
			t.Fatalf("a test to %s with nothing set sent", to)
		}
	}
	if code, _ := call("POST", "/api/alert-channels/test", `{"to":"unsupported"}`); code == http.StatusOK {
		t.Fatal("a test to no such channel passed")
	}
	// a token with no chat, a bad token, a bad chat and a webhook that isn't one are refused
	for _, bad := range []string{
		`{"telegramToken":"` + tgToken + `"}`,
		`{"telegramToken":"not a token","telegramChat":"1"}`,
		`{"telegramToken":"` + tgToken + `","telegramChat":"my chat"}`,
		`{"discordWebhook":"https://discord.com/channels/1/2"}`,
		`{"discordWebhook":"discord.com/api/webhooks/1/x"}`,
	} {
		code, body := call("POST", "/api/settings/alert-channels", bad)
		if code == http.StatusOK || strings.Contains(body, tgToken) {
			t.Errorf("%s: %d %s", bad, code, body)
		}
	}
	if s := settings.Load(); s.TelegramToken != "" || s.DiscordWebhook != "" {
		t.Fatalf("a refused one was saved: %+v", s)
	}
	code, body := call("POST", "/api/settings/alert-channels", `{"telegramToken":" `+tgToken+` ","telegramChat":" -1001234567890 ","discordWebhook":" `+hook+` "}`)
	s := settings.Load()
	if code != http.StatusOK || s.TelegramToken != tgToken || s.TelegramChat != "-1001234567890" || s.DiscordWebhook != hook {
		t.Fatalf("set: %d %s, saved %+v", code, body, s)
	}
	for _, b := range []string{body, func() string { _, b := call("GET", "/api/settings", ""); return b }()} {
		if strings.Contains(b, tgToken) || strings.Contains(b, "guiWebhookToken") || !strings.Contains(b, `"telegramSet":true`) || !strings.Contains(b, `"discordSet":true`) || !strings.Contains(b, `"telegramChat":"-1001234567890"`) {
			t.Errorf("the page was told %s", b)
		}
	}
	// a Settings save, with the fields blank as the page has them, keeps them
	if code, body = call("POST", "/api/settings", `{"theme":"dark","telegramToken":"","discordWebhook":""}`); code != http.StatusOK || settings.Load().TelegramToken != tgToken || settings.Load().DiscordWebhook != hook {
		t.Fatalf("save: %d %s", code, body)
	}
	for _, to := range []string{"telegram", "discord"} {
		if code, body = call("POST", "/api/alert-channels/test", `{"to":"`+to+`"}`); code != http.StatusOK {
			t.Fatalf("test %s: %d %s", to, code, body)
		}
	}
	if g := tg.sent(); len(g) != 1 || g[0]["chat_id"] != "-1001234567890" || !strings.Contains(g[0]["text"].(string), "Telegram") || tg.path[0] != "/bot"+tgToken+"/sendMessage" {
		t.Errorf("Telegram was sent %v at %v", g, tg.path)
	}
	if g := dc.sent(); len(g) != 1 || !strings.Contains(g[0]["content"].(string), "Discord") || dc.path[0] != dcHook {
		t.Errorf("Discord was sent %v at %v", g, dc.path)
	}
	// a failed test says why, never the token
	tg.mu.Lock()
	tg.code = 500
	tg.mu.Unlock()
	if code, body = call("POST", "/api/alert-channels/test", `{"to":"telegram"}`); code == http.StatusOK || !strings.Contains(body, "down") || strings.Contains(body, tgToken) {
		t.Errorf("failed test: %d %s", code, body)
	}
	if code, body = call("POST", "/api/settings/alert-channels", `{"telegramToken":"","telegramChat":""}`); code != http.StatusOK || settings.Load().TelegramToken != "" || strings.Contains(body, `"telegramSet"`) {
		t.Fatalf("remove Telegram: %d %s", code, body)
	}
	if code, _ = call("POST", "/api/settings/alert-channels", `{"discordWebhook":""}`); code != http.StatusOK || settings.Load().DiscordWebhook != "" {
		t.Fatalf("remove Discord: %d, %+v", code, settings.Load())
	}
}

// A configured channel refusing an alert doesn't stop the other channel.
func TestAlertsGoToEveryChannel(t *testing.T) {
	alertSandbox(t)
	tg, dc := newFakeChat(t, 200), newFakeChat(t, http.StatusNoContent)
	fakeTelegram(t, tg)
	s := settings.Load()
	s.TelegramToken, s.TelegramChat, s.DiscordWebhook = tgToken, "123", dc.URL+dcHook
	if err := settings.Save(s); err != nil {
		t.Fatal(err)
	}
	cs := channels(settings.Load())
	if err := pushAll(context.Background(), cs, "Allowance", "Claude 5h is at 90%"); err != nil {
		t.Fatal(err)
	}
	if g := tg.sent(); len(g) != 1 || g[0]["text"] != "Allowance\nClaude 5h is at 90%" {
		t.Errorf("Telegram was sent %v", g)
	}
	if g := dc.sent(); len(g) != 1 || g[0]["content"] != "Allowance\nClaude 5h is at 90%" {
		t.Errorf("Discord was sent %v", g)
	}

	tg.mu.Lock()
	tg.code = 500
	tg.mu.Unlock()
	if err := pushAll(context.Background(), cs, "Balance", "OpenRouter is down to $4.80"); err != nil {
		t.Errorf("Discord success should satisfy the alert send: %v", err)
	}
	if g := dc.sent(); len(g) != 2 || g[1]["content"] != "Balance\nOpenRouter is down to $4.80" {
		t.Errorf("Discord was stopped by Telegram: %v", g)
	}
	if g := tg.sent(); len(g) != 2 {
		t.Errorf("Telegram was not tried after its first send: %v", g)
	}
}
