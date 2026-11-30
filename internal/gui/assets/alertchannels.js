// Settings › Usage's Telegram and Discord alert channel rows (gandli on X).
// Loaded lazily when Settings › Usage draws so it weighs nothing on the core.
// Credentials are write-only from this page; settings tell only whether set.

let chatDraft = { telegramToken: "", telegramChat: "", discordWebhook: "" };

const chatSaved = (ns) => { prefs = ns; if (state) state.settings = ns; renderSettings(); status(t("Saved"), "ok", 1500); };

function chatField(k, placeholder, type, label) {
  const i = input(chatDraft[k], placeholder, type);
  i.className = "words chat-" + k;
  i.setAttribute("aria-label", label);
  i.oninput = () => { chatDraft[k] = i.value; };
  return i;
}

function chatPaint(to, sent, set, shown, fields, keys) {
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
    const empty = fields.find((i) => !i.value.trim());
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
};
