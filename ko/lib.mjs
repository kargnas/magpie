import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const assets = path.join(root, "internal/gui/assets");
const dictDir = path.join(root, "ko/dict");

// The page's dictionaries: i18n.js's I18N object ends at the first "\n};",
// a plugin's magpie.strings({...}) call at "\n});". internal/gui/traywords.go
// and the tests in internal/gui/tests read them the same way.
function dictionaries() {
  const list = [{ id: "core", file: path.join(assets, "i18n.js"), end: "\n};", dictFile: path.join(dictDir, "i18n.json") }];
  for (const id of fs.readdirSync(path.join(assets, "plugins")).sort()) {
    const file = path.join(assets, "plugins", id, "i18n.js");
    if (fs.existsSync(file)) list.push({ id, file, end: "\n});", dictFile: path.join(dictDir, "plugins", `${id}.json`) });
  }
  return list.map((d) => ({ ...d, rel: path.relative(root, d.file), src: fs.readFileSync(d.file, "utf8") }));
}

function languages(d) {
  if (d.id === "core") return new Function(d.src.slice(0, d.src.indexOf(d.end) + 3) + "; return I18N;")();
  let words;
  new Function("magpie", d.src)({ strings: (w) => { words = w; } });
  return words;
}

export const writeData = (d, words) => {
  fs.mkdirSync(path.dirname(d.dictFile), { recursive: true });
  const sorted = Object.fromEntries(Object.keys(words).sort().map((k) => [k, words[k]]));
  fs.writeFileSync(d.dictFile, JSON.stringify(sorted, null, 2) + "\n");
};

// The {placeholders} and tags a translation must keep, as gui-de.test.cjs
// checks for German.
export const marks = (s) => [...s.matchAll(/\{\w+\}|<\/?\w+[^>]*>/g)].map((m) => m[0]).sort().join("|");

// survey reads every dictionary against its Korean data: the keys are zh's,
// the language every test holds the others to.
export function survey() {
  return dictionaries().map((d) => {
    const langs = languages(d);
    if (langs.ko) throw new Error(`${d.rel} already has a ko block: run this on a tree without one`);
    const keys = Object.keys(langs.zh);
    const data = fs.existsSync(d.dictFile) ? JSON.parse(fs.readFileSync(d.dictFile, "utf8")) : {};
    return {
      ...d, langs, keys, data,
      missing: keys.filter((k) => typeof data[k] !== "string"),
      unused: Object.keys(data).filter((k) => !(k in langs.zh)),
      bad: keys.filter((k) => typeof data[k] === "string" && marks(data[k]) !== marks(k)),
    };
  });
}

// injected is every dictionary with its ko block, in zh's order and laid
// out as the other languages' blocks are: "  ko: {", one
// "    "key": "value"," line each, "  },". It throws unless every key is
// translated with its marks kept: the tests ask every plugin word in every
// language.
export function injected() {
  const all = survey();
  const short = all.filter((d) => d.missing.length || d.bad.length);
  if (short.length) {
    throw new Error(short.map((d) => `${d.id}: ${d.missing.length} missing, ${d.bad.length} with different {placeholders}/tags`).join("\n") +
      "\nrun: node ko/i18n.mjs missing <file>, translate it (ko/TRANSLATE.md), then node ko/i18n.mjs merge <file>");
  }
  return all.map((d) => {
    const block = ["  ko: {", ...d.keys.map((k) => `    ${JSON.stringify(k)}: ${JSON.stringify(d.data[k])},`), "  },"].join("\n");
    const at = d.src.indexOf(d.end);
    return { rel: d.rel, keys: d.keys.length, content: d.src.slice(0, at) + "\n" + block + d.src.slice(at) };
  });
}
