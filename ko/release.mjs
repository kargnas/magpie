#!/usr/bin/env node
import { execFileSync, spawnSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";

// Names main's tip v<yetone/magpie version>-ko.<k>. kargnas/magpie-releases
// builds and publishes a tag by itself soon after it is pushed, and every
// installed app then updates to it, so only --push pushes it.
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const args = process.argv.slice(2);
const stop = (code, msg) => {
  (code ? console.error : console.log)(msg);
  process.exit(code);
};
if (args.some((a) => a !== "--push")) stop(2, "usage: node ko/release.mjs [--push]");

const git = (...argv) => execFileSync("git", argv, { cwd: root, encoding: "utf8", maxBuffer: 1 << 28 }).trim();
const tags = (remote, pattern) => {
  const commits = new Map();
  for (const line of git("ls-remote", "--tags", remote, pattern).split("\n")) {
    const [commit, ref] = line.split("\t");
    if (ref) commits.set(ref.replace(/^refs\/tags\/|\^\{\}$/g, ""), commit);
  }
  return commits;
};

if (git("status", "--porcelain", "--untracked-files=no")) stop(1, "the working tree has changes: commit them first");
const head = git("rev-parse", "HEAD");
if (git("ls-remote", "origin", "refs/heads/main").split("\t")[0] !== head) stop(1, "HEAD is not the tip of origin's main: merge and pull first");

const history = new Set(git("rev-list", "HEAD").split("\n"));
const [base] = [...tags("https://github.com/yetone/magpie", "v*")]
  .filter(([name, commit]) => /^v\d+\.\d+\.\d+$/.test(name) && history.has(commit))
  .map(([name]) => name)
  .sort((a, b) => b.localeCompare(a, "en", { numeric: true }));
if (!base) stop(1, "HEAD holds no yetone/magpie version");

const released = tags("origin", `${base}-ko.*`);
for (const [name, commit] of released) if (commit === head) stop(0, `${name} is HEAD already: nothing to release`);
const tag = `${base}-ko.${Math.max(0, ...[...released.keys()].map((name) => Number(name.split("-ko.")[1]))) + 1}`;

const guard = spawnSync("go", ["test", "-count=1", "-tags", "nogui", "-run", "Edition", "./internal/update", "./internal/plugin"], { cwd: root, stdio: "inherit" });
if (guard.status !== 0) stop(1, "installed apps would lose their updates: fix the tests above first");

if (!args.length) stop(0, `${tag} is ready for ${head.slice(0, 12)}. This publishes it: node ko/release.mjs --push`);
git("push", "origin", `${head}:refs/tags/${tag}`);
console.log(`pushed ${tag}: kargnas/magpie-releases publishes it on its next run`);
