package gui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/chatpush"
	"github.com/yetone/magpie/internal/settings"
)

type channel struct {
	name string
	send func(ctx context.Context, title, body string) error
}

// channels returns the user-configured chat alert channels (Telegram,
// Discord, Pushover, DingTalk and ServerChan).
func channels(s settings.Settings) []channel {
	var out []channel
	if t := (chatpush.Telegram{Token: s.TelegramToken, Chat: s.TelegramChat, API: s.TelegramAPI}); t.On() {
		out = append(out, channel{"telegram", func(ctx context.Context, title, body string) error { return chatpush.PushTelegram(ctx, t, title, body) }})
	}
	if d := (chatpush.Discord{Webhook: s.DiscordWebhook}); d.On() {
		out = append(out, channel{"discord", func(ctx context.Context, title, body string) error { return chatpush.PushDiscord(ctx, d, title, body) }})
	}
	if p := (chatpush.Pushover{Token: s.PushoverToken, User: s.PushoverUser}); p.On() {
		out = append(out, channel{"pushover", func(ctx context.Context, title, body string) error { return chatpush.PushPushover(ctx, p, title, body) }})
	}
	if d := (chatpush.DingTalk{Webhook: s.DingTalkWebhook, Secret: s.DingTalkSecret}); d.On() {
		out = append(out, channel{"dingtalk", func(ctx context.Context, title, body string) error { return chatpush.PushDingTalk(ctx, d, title, body) }})
	}
	if c := (chatpush.ServerChan{Key: s.ServerChanKey}); c.On() {
		out = append(out, channel{"serverchan", func(ctx context.Context, title, body string) error {
			return chatpush.PushServerChan(ctx, c, title, body)
		}})
	}
	return out
}

// pushAll sends title and body to every configured chat channel concurrently.
func pushAll(ctx context.Context, cs []channel, title, body string) error {
	errs := make([]error, len(cs))
	var wg sync.WaitGroup
	for i, c := range cs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			if errs[i] = c.send(cx, title, body); errs[i] != nil {
				log.Println(c.name+":", errs[i])
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err == nil {
			return nil
		}
	}
	return errors.Join(errs...)
}

// alertPush forwards a local alert notification to configured chat channels.
func alertPush(title, body string) {
	cs := channels(settings.Load())
	if len(cs) == 0 {
		return
	}
	go pushAll(context.Background(), cs, title, body)
}

var alertTestWords = map[string]map[string]string{
	"en":    {"title": "magpie", "test": "%s is set up: alerts come here."},
	"zh":    {"title": "magpie", "test": "%s 已接通：提醒会发到这里。"},
	"zh-TW": {"title": "magpie", "test": "%s 已接通：提醒會發到這裡。"},
	"ja":    {"title": "magpie", "test": "%s につながりました。通知がここに届きます。"},
	"de":    {"title": "magpie", "test": "%s ist verbunden: Benachrichtigungen kommen hier an."},
}

func alertTestText(lang, target string) (string, string) {
	w, ok := alertTestWords[lang]
	if !ok {
		w = alertTestWords["en"]
	}
	return w["title"], fmt.Sprintf(w["test"], target)
}

// channelName is the name an alert channel's Test message calls it by in
// lang, as Settings shows it; "" for none Test sends to.
func channelName(to, lang string) string {
	names := map[string][4]string{ // English, Chinese, Traditional Chinese, Japanese
		"telegram":   {"Telegram", "Telegram", "Telegram", "Telegram"},
		"discord":    {"Discord", "Discord", "Discord", "Discord"},
		"pushover":   {"Pushover", "Pushover", "Pushover", "Pushover"},
		"dingtalk":   {"DingTalk", "钉钉", "釘釘", "DingTalk"},
		"serverchan": {"ServerChan", "Server酱", "Server醬", "ServerChan"},
	}
	n := names[to]
	switch lang {
	case "zh":
		return n[1]
	case "zh-TW":
		return n[2]
	case "ja":
		return n[3]
	}
	return n[0]
}
