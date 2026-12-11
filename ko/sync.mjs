#!/usr/bin/env node
import { execFileSync, spawnSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { root, survey } from "./lib.mjs";

// sync brings main to yetone/magpie's pick for a channel (its channels
// branch, daily.json or stable.json), the version its own testers let
// through, and says what the release needs next:
//   0   main holds the pick and every string is translated: run
//       node ko/release.mjs <version> unless that version has a release
//   10  main holds the pick; strings are missing, written to --missing
//       (ko-missing.json): translate them (ko/TRANSLATE.md), merge, commit to main
//   20  the merge conflicts or main doesn't build with it: nothing pushed,
//       main is as it was; the conflicting files are printed
// It needs a clean main checked out, origin (kargnas/magpie) and upstream
// (yetone/magpie) remotes, and Go for the build check.
const args = process.argv.slice(2);
const opt = (name, def) => {
  const i = args.indexOf(`--${name}`);
  return i >= 0 ? args[i + 1] : def;
};
const channel = opt("channel", "daily");
const missingOut = path.resolve(opt("missing", "ko-missing.json"));
if (!["daily", "stable"].includes(channel)) {
  console.error("usage: node ko/sync.mjs [--channel daily|stable] [--missing ko-missing.json]");
  process.exit(2);
}

const git = (argv, opts = {}) => execFileSync("git", argv, { cwd: root, encoding: "utf8", ...opts }).trim();
const ok = (argv) => spawnSync("git", argv, { cwd: root, stdio: "ignore" }).status === 0;
const stop = (code, msg) => {
  console.log(msg);
  process.exit(code);
};

if (git(["branch", "--show-current"]) !== "main") stop(2, "check out main first");
if (git(["status", "--porcelain", "--untracked-files=no"])) stop(2, "main has uncommitted changes");

git(["fetch", "--quiet", "origin", "main"]);
git(["merge", "--ff-only", "--quiet", "origin/main"]);
git(["fetch", "--quiet", "--tags", "upstream", "channels"]);
const pick = JSON.parse(git(["show", `upstream/channels:${channel}.json`])).version;
if (!/^\d+\.\d+\.\d+$/.test(pick ?? "")) stop(20, `yetone/magpie's ${channel} pick isn't a version: ${pick}`);
const tag = `v${pick}`;

if (!ok(["merge-base", "--is-ancestor", tag, "HEAD"])) {
  if (ok(["merge", "--no-ff", "--no-commit", tag])) {
    const build = spawnSync("go", ["build", "./..."], { cwd: root, stdio: ["ignore", "ignore", "inherit"] });
    if (build.status !== 0) {
      git(["merge", "--abort"]);
      stop(20, `main doesn't build with yetone/magpie ${tag}: fix it by hand (git merge ${tag})`);
    }
    git(["commit", "--quiet", "-m", `chore: yetone/magpie ${tag} 병합`, "-m", `yetone/magpie의 ${channel} 채널이 고른 ${tag}를 main에 합쳤다.`]);
  } else {
    const conflicts = git(["diff", "--name-only", "--diff-filter=U"]);
    git(["merge", "--abort"]);
    stop(20, `merging yetone/magpie ${tag} conflicts in:\n${conflicts}\nresolve by hand: git merge ${tag}`);
  }
  git(["push", "--quiet", "origin", "main", `${tag}^{commit}:refs/heads/upstream`]);
  console.log(`main holds yetone/magpie ${tag}`);
}

const missing = survey().flatMap((d) => [...d.missing, ...d.bad].map((en) => ({ file: d.id, en, zh: d.langs.zh[en], ja: d.langs.ja?.[en] })));
if (missing.length) {
  fs.writeFileSync(missingOut, JSON.stringify(missing, null, 2) + "\n");
  stop(10, `${missing.length} strings to translate, written to ${missingOut}`);
}
const released = git(["ls-remote", "--tags", "origin", `refs/tags/${tag}-ko.*`]);
stop(0, released ? `${tag} has a release already` : `ready: node ko/release.mjs ${pick}`);
