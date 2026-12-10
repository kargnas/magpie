#!/usr/bin/env node
import fs from "node:fs";
import path from "node:path";
import { injected, marks, root, survey, writeData } from "./lib.mjs";

function status() {
  const all = survey();
  for (const d of all) console.log(`${d.id.padEnd(10)} keys ${String(d.keys.length).padStart(5)}  missing ${String(d.missing.length).padStart(4)}  unused ${String(d.unused.length).padStart(4)}  bad marks ${d.bad.length}`);
  return all.some((d) => d.missing.length || d.bad.length) ? 1 : 0;
}

function missing(out) {
  const list = survey().flatMap((d) => [...d.missing, ...d.bad].map((en) => ({ file: d.id, en, zh: d.langs.zh[en], ja: d.langs.ja?.[en] })));
  fs.writeFileSync(out, JSON.stringify(list, null, 2) + "\n");
  console.log(`${list.length} strings to translate written to ${out}`);
  return 0;
}

function merge(files) {
  const all = survey();
  const owner = new Map(all.flatMap((d) => d.keys.map((k) => [k, d])));
  let added = 0;
  const refused = [];
  for (const f of files) {
    for (const [en, ko] of Object.entries(JSON.parse(fs.readFileSync(f, "utf8")))) {
      const d = owner.get(en);
      if (!d || typeof ko !== "string" || marks(ko) !== marks(en)) {
        refused.push(en);
        continue;
      }
      d.data[en] = ko;
      added++;
    }
  }
  for (const d of all) writeData(d, d.data);
  console.log(`merged ${added}`);
  if (refused.length) console.error(`refused ${refused.length} (unknown key or {placeholders}/tags differ):\n` + refused.map((k) => "  " + JSON.stringify(k)).join("\n"));
  return refused.length ? 1 : 0;
}

function prune() {
  for (const d of survey()) {
    for (const k of d.unused) delete d.data[k];
    writeData(d, d.data);
    if (d.unused.length) console.log(`${d.id}: removed ${d.unused.length}`);
  }
  return 0;
}

// inject writes the ko blocks into the working tree, for a local build or
// the tests; ko/release.mjs puts them in the release's commit instead.
function inject() {
  for (const f of injected()) {
    fs.writeFileSync(path.join(root, f.rel), f.content);
    console.log(`${f.rel}: ${f.keys}`);
  }
  return 0;
}

const [cmd, ...args] = process.argv.slice(2);
const commands = {
  status: () => status(),
  missing: () => missing(args[0] ?? "ko-missing.json"),
  merge: () => merge(args),
  prune: () => prune(),
  inject: () => inject(),
};
if (!commands[cmd] || (cmd === "merge" && !args.length)) {
  console.error("usage: node ko/i18n.mjs status | missing [out.json] | merge <file.json>... | prune | inject");
  process.exit(2);
}
try {
  process.exit(commands[cmd]());
} catch (e) {
  console.error(e.message);
  process.exit(1);
}
