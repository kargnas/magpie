// Settings' Download source: app.js imports this when the page is drawn, so
// it weighs nothing on the core. Updates come from GitHub only (Source in
// internal/update), and the row says so
window.setUpdateMirror = function (mirror) {
  return writingPrefs(api("settings/update-mirror", { mirror }))
    .then((ns) => { prefs = ns; mirrorEditing = false; mirrorDraft = mirrorErr = ""; renderSettings(); status(t("Saved"), "ok", 1500); return ns; });
};
// Use a mirror… and Change open the field from mirroredit.js
const editMirror = (r, s, v) => import("./mirroredit.js").then(() => { mirrorEditing = true; mirrorDraft = v; renderUpdateMirror(r, s); }, statusErr);
window.renderUpdateMirror = function (r, s) {
  r.classList.add("update-mirror-row");
  const who = r.querySelector(".who"), val = r.querySelector(".val");
  // the value is centred and moves as the field opens: the click hold
  // keeps the row in place instead (#6739)
  val.dataset.unrolls = "";
  who.querySelector(".sub")?.remove();
  val.replaceChildren();
  const sub = el("div", "sub");
  who.append(sub);
  const m = s.updateMirror || "";
  sub.textContent = mirrorErr || (m ? t("Update source is GitHub only: updates come through this mirror, each checked against the release's signed checksums")
    : t("Update source is GitHub only: updates come from GitHub; a mirror can stand in for it where it is slow"));
  // the docs' Mirrors page says which mirror and how (WeltAn_X on X)
  const more = el("button", "sub-more", t("How mirrors work"));
  more.onclick = () => api("open", { url: "https://usemagpie.ai/docs/" + ({ zh: "zh/", "zh-TW": "zh/", ja: "ja/" }[locale] || "") + "mirrors#settings" }).catch(() => {});
  sub.append(" ", more);
  sub.classList.toggle("err", !!mirrorErr);
  sub.title = t("The checksums come signed with the release; a file from the mirror that doesn't match them is not installed.");
  if (mirrorEditing) return mirrorEdit(r, s, sub, val);
  if (m) {
    const official = el("button", "text", t("Remove mirror"));
    official.onclick = () => setUpdateMirror("").catch(statusTErr);
    const change = el("button", "text", t("Change"));
    change.onclick = () => editMirror(r, s, m);
    val.append(el("code", "", m), change, official);
  } else {
    const add = el("button", "text", t("Use a mirror…"));
    add.onclick = () => editMirror(r, s, "");
    val.append(el("code", "", "github.com"), add);
  }
};

// the header's Update pill hidden by its × for 3 days, across the releases
// out meanwhile (u.quiet): the row says so and offers it back
window.pillQuiet = function (pill, s) {
  if (s.noUpdatePill) return;
  api(updatePath("update")).then((u) => {
    if (!pill.isConnected || !u?.quiet) return;
    pill.querySelector(".sub").textContent = t("Hidden for 3 days");
    const back = el("button", "text", t("Show again"));
    back.onclick = () => skipUpdate("");
    pill.querySelector(".val").prepend(back);
  }, () => {});
};
// in a container, the update webhook under Advanced after the page's list,
// drawn by updatehook.js; out of one, none (and an old one goes)
window.hookFold = function (about, s) {
  if (!s.updateHookShow) return about.parentNode.querySelector(":scope > .update-hook-fold")?.remove();
  import("./updatehook.js").then(() => about.isConnected && drawHookFold(about, s), statusErr);
};
