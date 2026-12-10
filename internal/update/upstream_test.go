package update

import (
	"regexp"
	"strings"
)

// yetone/magpie's tests in this package were written for its own release
// repository, whose real attestation bundles are their fixtures, and for
// Settings' update source; this build pins both (attestRepo, fixedSource).
// They run against yetone/magpie's values here, and korean_test.go checks
// this build's.
func init() {
	const upstreamRepo = "yetone/magpie-releases"
	attestID.SAN = strings.Replace(attestID.SAN, regexp.QuoteMeta(attestRepo), regexp.QuoteMeta(upstreamRepo), 1)
	attestID.Repo = "https://github.com/" + upstreamRepo
	attestRepo = upstreamRepo
	fixedSource = ""
}
