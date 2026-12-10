package update

import "github.com/yetone/magpie/internal/settings"

// kargnasSource is where this build's updates come from, whatever Settings'
// update source says: GitHub only. usemagpie.ai's feed describes
// yetone/magpie-releases' builds, signed with a key this build doesn't
// trust, so this build never goes to it: not for the release, on any
// channel, its files or the notes.
const kargnasSource = settings.UpdateSourceGitHub

// fixedSource is Source's answer when it isn't ""; a var so this package's
// tests can still run the sources yetone/magpie's tests were written for.
var fixedSource = kargnasSource

// Source is Settings' update source, "" when it is automatic: the
// usemagpie.ai feed, then GitHub when the feed can't be reached
// (fallback.go). settings.UpdateSourceSite never goes to GitHub, and
// settings.UpdateSourceGitHub never to usemagpie.ai (RootSir and Sakugar_
// on X: the site's download is slow): not for the release, on any channel
// (coldin04 on X), its files or the notes. Whichever it is, the release goes
// through Release.verify: the same ed25519 signature over SHA256SUMS, the
// version inside it and every file's hash from it. MAGPIE_UPDATE_FEED, a
// test's feed, is never overridden by it.
func Source() string {
	if fixedSource != "" {
		return fixedSource
	}
	switch s := settings.Shared().UpdateSource; s {
	case settings.UpdateSourceSite, settings.UpdateSourceGitHub:
		return s
	}
	return ""
}
