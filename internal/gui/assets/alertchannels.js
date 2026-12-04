// Settings › Usage's Telegram, Discord, Pushover, DingTalk and ServerChan
// alert channel rows (gandli, VersunPan, yingxianyu on X), and Telegram's
// Bot API server under Advanced (Hexguu on X).
// Loaded lazily when Settings › Usage draws so it weighs nothing on the core.
// Credentials are write-only from this page; settings tell only whether set.

let chatDraft = { telegramToken: "", telegramChat: "", discordWebhook: "", pushoverUser: "", pushoverToken: "", dingtalkWebhook: "", dingtalkSecret: "", serverChanKey: "" };
let tgApiDraft = null;

const chatSaved = (ns) => { prefs = ns; if (state) state.settings = ns; renderSettings(); status(t("Saved"), "ok", 1500); };

// a field of a chat channel's draft, kept across a repaint
function chatField(k, label, type) {
  const i = input(chatDraft[k], label, type);
  i.className = "words chat-" + k;
  i.setAttribute("aria-label", label);
  i.oninput = () => { chatDraft[k] = i.value; };
  return i;
}

// one chat channel's row: its fields and Save while it isn't set; once it
// is, what can be shown of it, Test and Remove. Save asks for each field
// but those keys in optional names.
function chatPaint(to, sent, set, shown, specs, optional = []) {
  const box = $("#" + to + "Box");
  const keys = specs.map(([key]) => key);
  if (!box) return;
  const save = (body, done) => writingPrefs(api("settings/alert-channels", body))
    .then((ns) => { if (done) for (const k of keys) chatDraft[k] = ""; chatSaved(ns); })
    .catch((e) => statusTErr(e));
  if (set) {
    box.replaceChildren();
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
  // A settings refresh can land while the user is typing or pressing Enter.
  const previous = box.querySelector(".bark-save");
  if (previous) {
    for (const [key, label] of specs) {
      const field = box.querySelector(".chat-" + key);
      field.placeholder = label;
      field.setAttribute("aria-label", label);
    }
    previous.textContent = t("Save");
    return;
  }
  const fields = specs.map(([key, label, type]) => chatField(key, label, type));
  const go = el("button", "text bark-save", t("Save"));
  go.onclick = () => {
    const empty = fields.find((i, n) => !i.value.trim() && !optional.includes(keys[n]));
    if (empty) return empty.focus();
    save(Object.fromEntries(keys.map((k, n) => [k, fields[n].value.trim()])), true);
  };
  for (const i of fields) i.addEventListener("keydown", (e) => { if (e.key === "Enter") go.onclick(); });
  box.replaceChildren(...fields, go);
}

window.alertChannelsPaint = function (s) {
  chatPaint("telegram", t("Sent to Telegram"), !!s.telegramSet, s.telegramChat || "", [
    ["telegramToken", t("Bot token"), "password"],
    ["telegramChat", t("Chat ID"), "text"],
  ]);
  chatPaint("discord", t("Sent to Discord"), !!s.discordSet, "", [
    ["discordWebhook", t("Webhook URL"), "password"],
  ]);
  chatPaint("pushover", t("Sent to Pushover"), !!s.pushoverSet, "", [
    ["pushoverUser", t("User key"), "password"],
    ["pushoverToken", t("API token"), "password"],
  ]);
  chatPaint("dingtalk", t("Sent to DingTalk"), !!s.dingtalkSet, "", [
    ["dingtalkWebhook", t("Webhook URL"), "password"],
    ["dingtalkSecret", t("Secret (optional)"), "password"],
  ], ["dingtalkSecret"]);
  chatPaint("serverchan", t("Sent to ServerChan"), !!s.serverChanSet, "", [
    ["serverChanKey", "SendKey", "password"],
  ]);
  tgApiPaint(s);
};

// Advanced's Telegram Bot API server: "" is Telegram's own, and a saved one
// opens the fold, so it is seen
function tgApiPaint(s) {
  const box = $("#telegramApiBox");
  if (!box) return;
  const saved = s.telegramAPI || "";
  if (saved) $("#alertMore").open = true;
  // Keep the active input and the button receiving a mouse press through
  // a repaint caused by another alert setting being saved.
  const field = box.querySelector(".tg-api-input");
  if (field) {
    const value = tgApiDraft ?? saved;
    if (field.value !== value) field.value = value;
    field.setAttribute("aria-label", t("Telegram API server"));
    const go = box.querySelector(".bark-save"), label = t("Save");
    if (go.textContent !== label) go.textContent = label;
    return;
  }
  const i = input(tgApiDraft ?? saved, "https://api.telegram.org", "url");
  i.className = "words tg-api-input";
  i.setAttribute("aria-label", t("Telegram API server"));
  i.oninput = () => { tgApiDraft = i.value; };
  const go = el("button", "text bark-save", t("Save"));
  // A settings repaint may scroll the button away from a stationary pointer.
  // Keep the press on it unless the user moves out of the button.
  let pressed;
  go.onpointerdown = (e) => {
    if (e.button !== 0) return;
    pressed = go.getBoundingClientRect();
    go.setPointerCapture(e.pointerId);
  };
  go.onpointercancel = () => { pressed = null; };
  const save = () => writingPrefs(api("settings/alert-channels", { telegramAPI: i.value.trim() }))
    .then((ns) => { tgApiDraft = null; chatSaved(ns); })
    .catch((e) => statusTErr(e));
  go.onclick = (e) => {
    const start = pressed;
    pressed = null;
    if (start && e.detail && !go.contains(document.elementFromPoint(e.clientX, e.clientY)) &&
        (e.clientX < start.left || e.clientX >= start.right || e.clientY < start.top || e.clientY >= start.bottom)) return;
    save();
  };
  i.addEventListener("keydown", (e) => { if (e.key === "Enter") save(); });
  box.replaceChildren(i, go);
}
