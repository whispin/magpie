// Settings › Usage's Telegram, Discord, Pushover, DingTalk and ServerChan
// alert channel rows (gandli, VersunPan, yingxianyu on X), and Telegram's
// Bot API server under Advanced (Hexguu on X).
// Loaded lazily when Settings › Usage draws so it weighs nothing on the core.
// Credentials are write-only from this page; settings tell only whether set.

let chatDraft = { telegramToken: "", telegramChat: "", discordWebhook: "", pushoverUser: "", pushoverToken: "", dingtalkWebhook: "", dingtalkSecret: "", serverChanKey: "" };
let tgApiDraft = null;

const chatSaved = (ns) => { prefs = ns; if (state) state.settings = ns; renderSettings(); status(t("Saved"), "ok", 1500); };

function chatField(k, placeholder, type, label) {
  const i = input(chatDraft[k], placeholder, type);
  i.className = "words chat-" + k;
  i.setAttribute("aria-label", label);
  i.oninput = () => { chatDraft[k] = i.value; };
  return i;
}

function chatPaint(to, sent, set, shown, fields, keys, optional = []) {
  const box = $("#" + to + "Box");
  if (!box) return;
  box.replaceChildren();
  const save = (body, done) => writingPrefs(api("settings/alert-channels", body))
    .then((ns) => { if (done) for (const k of keys) chatDraft[k] = ""; chatSaved(ns); })
    .catch((e) => statusTErr(e));
  if (set) {
    const test = el("button", "text bark-test", t("Test"));
    test.onclick = () => {
      test.disabled = true;
      api("alert-channels/test", { to }).then(() => status(sent, "ok", 1500), statusTErr).finally(() => { test.disabled = false; });
    };
    const x = el("button", "text bark-remove", t("Remove"));
    x.onclick = () => save(Object.fromEntries(keys.map((k) => [k, ""])));
    if (shown) box.append(el("code", "bark-server", shown));
    box.append(el("code", "bark-key", "••••••••"), test, x);
    return;
  }
  const go = el("button", "text bark-save", t("Save"));
  go.onclick = () => {
    const empty = fields.find((i, n) => !i.value.trim() && !optional.includes(keys[n]));
    if (empty) return empty.focus();
    save(Object.fromEntries(keys.map((k, n) => [k, fields[n].value.trim()])), true);
  };
  for (const i of fields) i.addEventListener("keydown", (e) => { if (e.key === "Enter") go.onclick(); });
  box.append(...fields, go);
}

window.alertChannelsPaint = function (s) {
  chatPaint("telegram", t("Sent to Telegram"), !!s.telegramSet, s.telegramChat || "", [
    chatField("telegramToken", t("Bot token"), "password", t("Bot token")),
    chatField("telegramChat", t("Chat ID"), "text", t("Chat ID")),
  ], ["telegramToken", "telegramChat"]);
  chatPaint("discord", t("Sent to Discord"), !!s.discordSet, "", [
    chatField("discordWebhook", t("Webhook URL"), "password", t("Webhook URL")),
  ], ["discordWebhook"]);
  chatPaint("pushover", t("Sent to Pushover"), !!s.pushoverSet, "", [
    chatField("pushoverUser", t("User key"), "password", t("User key")),
    chatField("pushoverToken", t("API token"), "password", t("API token")),
  ], ["pushoverUser", "pushoverToken"]);
  chatPaint("dingtalk", t("Sent to DingTalk"), !!s.dingtalkSet, "", [
    chatField("dingtalkWebhook", t("Webhook URL"), "password", t("Webhook URL")),
    chatField("dingtalkSecret", t("Secret (optional)"), "password", t("Secret (optional)")),
  ], ["dingtalkWebhook", "dingtalkSecret"], ["dingtalkSecret"]);
  chatPaint("serverchan", t("Sent to ServerChan"), !!s.serverChanSet, "", [
    chatField("serverChanKey", "SendKey", "password", "SendKey"),
  ], ["serverChanKey"]);
  tgApiPaint(s);
};

// Advanced's Telegram Bot API server: "" is Telegram's own, and a saved one
// opens the fold, so it is seen
function tgApiPaint(s) {
  const box = $("#telegramApiBox");
  if (!box) return;
  const saved = s.telegramAPI || "";
  if (saved) $("#alertMore").open = true;
  const i = input(tgApiDraft ?? saved, "https://api.telegram.org", "url");
  i.className = "words tg-api-input";
  i.setAttribute("aria-label", t("Telegram API server"));
  i.oninput = () => { tgApiDraft = i.value; };
  const go = el("button", "text bark-save", t("Save"));
  go.onclick = () => writingPrefs(api("settings/alert-channels", { telegramAPI: i.value.trim() }))
    .then((ns) => { tgApiDraft = null; chatSaved(ns); })
    .catch((e) => statusTErr(e));
  i.addEventListener("keydown", (e) => { if (e.key === "Enter") go.onclick(); });
  box.replaceChildren(i, go);
}
