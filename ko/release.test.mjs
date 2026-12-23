import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const tool = path.join(path.dirname(fileURLToPath(import.meta.url)), "release.mjs");

test("a release names main's tip after the yetone/magpie version it holds", (t) => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "magpie-release-"));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const at = (...p) => path.join(dir, ...p);
  fs.mkdirSync(at("bin"));
  fs.writeFileSync(at("bin/go"), '#!/bin/sh\ntest ! -e "$GUARD_IS_RED"\n', { mode: 0o755 });
  const env = {
    ...process.env, PATH: `${at("bin")}${path.delimiter}${process.env.PATH}`, GUARD_IS_RED: at("red"),
    GIT_CONFIG_GLOBAL: at("gitconfig"), GIT_CONFIG_SYSTEM: os.devNull,
  };
  fs.writeFileSync(at("gitconfig"), `[user]\nname = t\nemail = t@example.com\n[init]\ndefaultBranch = main\n[url "${at("yetone")}"]\ninsteadOf = https://github.com/yetone/magpie\n`);
  const git = (cwd, ...argv) => execFileSync("git", argv, { cwd: at(cwd), env, encoding: "utf8" }).trim();
  const commit = (cwd, msg) => git(cwd, "commit", "-q", "--allow-empty", "-m", msg);

  fs.mkdirSync(at("yetone"));
  git("yetone", "init", "-q");
  commit("yetone", "9");
  git("yetone", "tag", "v0.1.9");
  commit("yetone", "10");
  git("yetone", "tag", "-a", "-m", "annotated", "v0.1.10");
  git(".", "clone", "-q", "--bare", "yetone", "origin");
  git(".", "clone", "-q", "origin", "work");
  commit("yetone", "11");
  git("yetone", "tag", "v0.1.11");
  fs.mkdirSync(at("work/ko"));
  fs.copyFileSync(tool, at("work/ko/release.mjs"));
  git("work", "add", "ko");
  commit("work", "ours");

  const run = (...argv) => {
    const r = spawnSync(process.execPath, [at("work/ko/release.mjs"), ...argv], { env, encoding: "utf8" });
    return { code: r.status, out: r.stdout + r.stderr };
  };
  const released = () => git("origin", "for-each-ref", "--format=%(refname:short) %(objectname)", "refs/tags/*-ko.*");

  assert.equal(run("--push").code, 1, "HEAD is not on origin's main yet");
  git("work", "push", "-q", "origin", "main");
  assert.equal(run("--help").code, 2);
  const dry = run();
  assert.equal(dry.code, 0, dry.out);
  assert.match(dry.out, /^v0\.1\.10-ko\.1 is ready/m);
  assert.equal(released(), "", "nothing is pushed without --push");

  fs.writeFileSync(at("red"), "");
  assert.equal(run("--push").code, 1);
  assert.equal(released(), "", "nothing is pushed past a red guard");
  fs.rmSync(at("red"));

  const first = git("work", "rev-parse", "HEAD");
  assert.equal(run("--push").code, 0);
  assert.equal(released(), `v0.1.10-ko.1 ${first}`);
  assert.match(run("--push").out, /nothing to release/);

  commit("work", "a fix of ours");
  git("work", "push", "-q", "origin", "main");
  assert.equal(run("--push").code, 0);
  const both = `v0.1.10-ko.1 ${first}\nv0.1.10-ko.2 ${git("work", "rev-parse", "HEAD")}`;
  assert.equal(released(), both);

  git("yetone", "tag", "v0.1.12", "v0.1.10^{commit}");
  assert.match(run("--push").out, /^v0\.1\.10-ko\.2 is HEAD already/, "a later name for a commit HEAD holds is no new release");
  git("yetone", "tag", "-d", "v0.1.12");
  assert.equal(released(), both);

  git("origin", "tag", "v0.1.11-ko.1", first);
  commit("work", "another fix of ours");
  git("work", "push", "-q", "origin", "main");
  const passed = run("--push");
  assert.equal(passed.code, 1);
  assert.match(passed.out, /^v0\.1\.11-ko\.1 is newer than v0\.1\.10-ko\.3/);
  assert.equal(released(), `${both}\nv0.1.11-ko.1 ${first}`, "a tag below the newest release is never published");
});
