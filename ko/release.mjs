#!/usr/bin/env node
import { execFileSync, spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { injected, root } from "./lib.mjs";

// release tags HEAD's Korean build of yetone/magpie <version>: a commit on
// top of HEAD whose dictionaries carry their ko blocks, tagged
// v<version>-ko.<k> and pushed to origin, where kargnas/magpie-releases'
// release workflow finds and builds it. main never holds the ko blocks, so
// upstream's daily edits of i18n.js merge without conflict.
const usage = "usage: node ko/release.mjs <yetone/magpie version, e.g. 0.1.6059> [--no-push]";
const args = process.argv.slice(2);
const version = args.find((a) => !a.startsWith("--"));
const push = !args.includes("--no-push");
if (!version || !/^\d+\.\d+\.\d+$/.test(version)) {
  console.error(usage);
  process.exit(2);
}

const git = (argv, opts = {}) => execFileSync("git", argv, { cwd: root, encoding: "utf8", ...opts }).trim();
const fail = (msg) => {
  console.error(msg);
  process.exit(1);
};

if (git(["status", "--porcelain", "--untracked-files=no"])) fail("the working tree has changes: commit them first, the release is built from HEAD");
const upstream = `v${version}`;
if (spawnSync("git", ["merge-base", "--is-ancestor", `refs/tags/${upstream}^{commit}`, "HEAD"], { cwd: root, stdio: "ignore" }).status !== 0) {
  fail(`HEAD doesn't hold yetone/magpie ${upstream}: fetch its tags (git fetch upstream --tags) and merge it first`);
}

const taken = git(["ls-remote", "--tags", "origin", `refs/tags/${upstream}-ko.*`])
  .split("\n").map((l) => l.match(/-ko\.(\d+)$/)?.[1]).filter(Boolean).map(Number);
const tag = `${upstream}-ko.${Math.max(0, ...taken) + 1}`;

let files;
try {
  files = injected();
} catch (e) {
  fail(e.message);
}
const index = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "magpie-ko-")), "index");
const env = { ...process.env, GIT_INDEX_FILE: index };
git(["read-tree", "HEAD"], { env });
const entries = files.map((f) => {
  const [mode] = git(["ls-tree", "HEAD", "--", f.rel]).split(/\s/);
  const blob = git(["hash-object", "-w", "--stdin"], { input: f.content });
  return `${mode} ${blob}\t${f.rel}\n`;
}).join("");
git(["update-index", "--index-info"], { env, input: entries });
const tree = git(["write-tree"], { env });
fs.rmSync(path.dirname(index), { recursive: true, force: true });
const commit = git(["commit-tree", tree, "-p", "HEAD", "-m", `chore: ${tag} 릴리스 사전 주입`,
  "-m", `yetone/magpie ${upstream}에 ko/dict의 한국어 사전을 넣었다. 이 커밋은 태그에만 두었고 main에는 넣지 않았다.`]);
git(["tag", tag, commit]);
console.log(`${tag} -> ${commit.slice(0, 12)} (${files.map((f) => `${f.rel} ${f.keys}`).join(", ")})`);
if (push) {
  if (spawnSync("git", ["push", "origin", `refs/tags/${tag}`], { cwd: root, stdio: "inherit" }).status !== 0) fail(`pushing ${tag} failed: it is tagged here only`);
  console.log(`pushed ${tag}: kargnas/magpie-releases builds it on its next check`);
}
