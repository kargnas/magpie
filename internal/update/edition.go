package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"

	"github.com/yetone/magpie/internal/settings"
)

// kargnas/magpie's builds update from its own releases. The values that
// take the place of yetone/magpie's are here, and its files name them.

// editionReleases is the repository whose release.yml publishes, signs and
// attests these builds and keeps the Stable and Daily picks.
const editionReleases = "kargnas/magpie-releases"

// DownloadPage is where a user gets one of these builds by hand. Site, which
// yetone/magpie names there, has only yetone/magpie's.
const DownloadPage = "https://github.com/" + editionReleases + "/releases/latest"

// signingKeys are the public halves (base64, raw 32 bytes) of the keys a
// release may be signed with: release CI's, then one kept offline, which
// can sign the release that brings a new CI key.
var signingKeys = []string{
	"I0Vr4aLhjNjuG/m39JpTwuj5tGHFXQlG3PUaXPR8EsY=",
	"UlUADNZFWL0b+Ay4sH17fh82YImOhHftkW3Y9BLe99Y=",
}

// PinnedSource is where these builds' updates come from, whatever Settings'
// update source says: usemagpie.ai's feed lists yetone/magpie's builds,
// which signingKeys refuse. A var so that yetone/magpie's tests can still
// run every source.
var PinnedSource = settings.UpdateSourceGitHub

// signedBySpareKey reports whether sig is msg's signature by one of
// signingKeys after CI's.
func signedBySpareKey(msg, sig []byte) bool {
	return slices.ContainsFunc(signingKeys[1:], func(key string) bool {
		pub, err := base64.StdEncoding.DecodeString(key)
		return err == nil && len(pub) == ed25519.PublicKeySize && ed25519.Verify(pub, msg, sig)
	})
}

// UpstreamVersion is the yetone/magpie version the build v holds (0.1.6059
// for 0.1.6059-ko.1), and v itself for any other version. Newer puts
// 0.1.6059-ko.1 before 0.1.6059, so whatever asks what a yetone/magpie
// version has, as a plugin's least magpie does, compares this.
func UpstreamVersion(v string) string {
	s := parse(v)
	if s == nil || !strings.HasPrefix(s.pre, "ko.") {
		return v
	}
	return fmt.Sprintf("%d.%d.%d", s.n[0], s.n[1], s.n[2])
}
