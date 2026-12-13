# kargnas/magpie: Korean build of yetone/magpie

These rules are for this repository's Korean layer. The rest of the tree is yetone/magpie's, and its own AGENTS.md still applies there.

## What is ours

- `ko/`: the Korean dictionaries (`ko/dict`), their tools (`i18n.mjs`, `lib.mjs`), the sync (`sync.mjs`) and release (`release.mjs`) scripts, and these documents.
- `.github/README.md`: the repository's page, in Korean.
- A small diff in yetone/magpie's files: the Korean language (uilang, Settings, the Go and JS strings that list languages), the update identity (`internal/update`: release and channels repository, signing keys, GitHub-only source, attestation repository), and the macOS bundle id `as.kargn.magpie`.

## Rules

- Never commit a `ko:` block into `internal/gui/assets/i18n.js` or a plugin's `i18n.js` on main. Korean lives in `ko/dict`; `node ko/release.mjs` adds the blocks only to the release tag's commit, so yetone/magpie's daily edits of those files merge without conflict.
- Keep the diff in yetone/magpie's files as small as the change allows: put new Korean code in new files, keep yetone/magpie's comments and code shape, and change their tests only where this build behaves differently on purpose.
- Every Go string table or `switch` that lists languages must have its `ko` entry. After a sync, compare the `"de"` sites with the `"ko"` ones: `rg -n 'case "de"|"de":|== "de"' internal --glob '!*_test.go'`.
- Translations follow `ko/TRANSLATE.md`. Add them through `node ko/i18n.mjs merge`, which checks placeholders and tags.
- Versions are `<yetone/magpie version>-ko.<k>` (`0.1.6059-ko.1`). `update.UpstreamVersion` gives the yetone/magpie version for checks against it, such as a plugin's least magpie.
- The update signing keys (`signingKeys` in `internal/update/signed.go`) are CI's and an offline one. Changing either needs a release signed by a key the installed builds already trust; never replace both at once.
- GitHub Actions are off in this repository, so nothing yetone/magpie adds to `.github/workflows` runs here. Builds run in kargnas/magpie-releases.

## Checks

- `node ko/i18n.mjs status`: every string translated, no placeholder or tag mismatch.
- `go test` for the packages a change touches. `internal/update` runs yetone/magpie's tests against its own values (`yetone_test.go`) and this build's in `korean_test.go`.
- Before a release, on a tree with `node ko/i18n.mjs inject` applied: `node --test internal/gui/tests/i18n-keys.test.cjs internal/gui/tests/i18n-en-no-cjk.test.cjs`.
