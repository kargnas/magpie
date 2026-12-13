package update

import (
	"fmt"
	"strings"
)

// UpstreamVersion is the yetone/magpie version a Korean release v was built from
// (0.1.6059 for 0.1.6059-ko.1, the first Korean build of it), and v itself
// for any other version. Newer puts 0.1.6059-ko.1 before 0.1.6059, so a
// check of what yetone/magpie's version has, such as a plugin's least
// magpie, asks UpstreamVersion.
func UpstreamVersion(v string) string {
	s := parse(v)
	if s == nil || !strings.HasPrefix(s.pre, "ko.") {
		return v
	}
	return fmt.Sprintf("%d.%d.%d", s.n[0], s.n[1], s.n[2])
}
