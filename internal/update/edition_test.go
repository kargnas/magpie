package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

const edition = "kargnas/magpie-releases"

// shipped is what a build updates from, taken before init below gives the
// other tests here yetone/magpie's.
var shipped = struct{ channels, attests, attestedBy, attestedRepo, pinned string }{
	channelsRepo, attestRepo, attestID.SAN, attestID.Repo, PinnedSource,
}

// yetone/magpie's tests read attestations its own releases have, and try
// every update source.
func init() {
	const theirs = "yetone/magpie-releases"
	attestID.SAN = strings.Replace(attestID.SAN, regexp.QuoteMeta(attestRepo), regexp.QuoteMeta(theirs), 1)
	attestID.Repo = "https://github.com/" + theirs
	attestRepo = theirs
	PinnedSource = ""
}

// A merge of yetone/magpie that brings back its update address, signing key
// or app identifier would cut every installed app off from its updates, or
// have it refuse them.
func TestEditionUpdateSource(t *testing.T) {
	for what, got := range map[string]string{
		"the releases":           releaseRepo,
		"the channels' picks":    shipped.channels,
		"the build attestations": shipped.attests,
	} {
		if got != edition {
			t.Errorf("%s are read from %s, want %s", what, got, edition)
		}
	}
	if got, want := shipped.attestedRepo, "https://github.com/"+edition; got != want {
		t.Errorf("a build must be attested for %s, want %s", got, want)
	}
	signer := regexp.MustCompile(shipped.attestedBy)
	if !signer.MatchString("https://github.com/"+edition+"/.github/workflows/release.yml@refs/heads/main") ||
		signer.MatchString("https://github.com/yetone/magpie-releases/.github/workflows/release.yml@refs/heads/main") {
		t.Errorf("a build attested by %s is taken", shipped.attestedBy)
	}
	if got, want := ReleasePage("0.1.6465-ko.1"), "https://github.com/"+edition+"/releases/tag/v0.1.6465-ko.1"; got != want {
		t.Errorf("a release's page is %s, want %s", got, want)
	}

	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	PinnedSource = shipped.pinned
	t.Cleanup(func() { PinnedSource = "" })
	s := settings.Load()
	s.UpdateSource = settings.UpdateSourceSite
	if err := settings.Save(s); err != nil {
		t.Fatal(err)
	}
	if got := Source(); got != settings.UpdateSourceGitHub {
		t.Errorf("with usemagpie.ai picked in Settings, updates come from %q, want GitHub", got)
	}
}

// The release workflow signs with the first key; the second, kept offline,
// signs the release that replaces it.
func TestEditionKeys(t *testing.T) {
	if signingKey != signingKeys[0] {
		t.Fatal("the signing key is not this edition's")
	}
	msg, err := os.ReadFile("testdata/signed-sample.msg")
	if err != nil {
		t.Fatal(err)
	}
	for i, file := range []string{"testdata/signed-sample.sig", "testdata/signed-sample-backup.sig"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		sig, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
		pub, _ := base64.StdEncoding.DecodeString(signingKeys[i])
		if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, msg, sig) {
			t.Errorf("signing key %d does not verify %s", i, file)
		}
		if signedBySpareKey(msg, sig) != (i > 0) {
			t.Errorf("%s: signedBySpareKey = %v", file, i == 0)
		}
	}

	rel := signedRelease(t, "0.1.7195-ko.1", map[string]string{"a": "1"})
	spare := signingKeys[1]
	t.Cleanup(func() { signingKeys[1] = spare })
	signingKeys[1], signingKey = signingKey, signingKeys[0]
	if err := rel.verify(); err != nil {
		t.Errorf("a release signed with the spare key: %v", err)
	}
	signingKeys[1] = spare
	if rel.verify() == nil {
		t.Error("a release signed with neither key is taken")
	}
}

// macOS takes an update for the same app, its permissions kept, only under
// the same identifier; the second copy opened finds the first one by it.
func TestEditionAppIdentifier(t *testing.T) {
	for file, want := range map[string]string{
		"../../build/darwin/Info.plist": "<key>CFBundleIdentifier</key><string>as.kargn.magpie</string>",
		"../gui/instance_darwin.go":     `"open", "-b", "as.kargn.magpie"`,
	} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s has no %s", file, want)
		}
	}
}

// yetone/magpie may name its releases or its app in a file it adds or
// splits, where no line of this edition's is there to conflict.
func TestEditionIsNamedEverywhere(t *testing.T) {
	theirs := regexp.MustCompile(`yetone/magpie-releases|"yetone/magpie"|yetone/magpie/(channels|contents|raw)|com\.yetone\.magpie`)
	kept := map[string]bool{
		"internal/autostart/autostart_darwin.go": true, // the login item users have
		"internal/daemon/launchd.go":             true, // and the service
	}
	root := os.DirFS("../..")
	for _, dir := range []string{"build", "internal"} {
		err := fs.WalkDir(root, dir, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Name() == "tests" || d.Name() == "testdata" {
				return fs.SkipDir
			}
			if kept[file] || strings.HasSuffix(file, "_test.go") || !slices.Contains([]string{".go", ".js", ".html", ".plist"}, path.Ext(file)) {
				return nil
			}
			b, err := fs.ReadFile(root, file)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(b), "\n") {
				if theirs.MatchString(line) && !strings.HasPrefix(strings.TrimSpace(line), "//") {
					t.Errorf("%s:%d names yetone/magpie's: %s", file, i+1, strings.TrimSpace(line))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// A user sent to yetone/magpie's download would leave these builds' updates.
func TestEditionDownloadPage(t *testing.T) {
	for _, err := range []error{errIntegrityPolicy, errors.New("it quit")} {
		if said := (&BlockedError{Err: err}).Error(); !strings.Contains(said, DownloadPage) || strings.Contains(said, Site) {
			t.Errorf("a build that can't start says %q", said)
		}
	}
	const cli = "../cli/update_cli.go"
	b, err := os.ReadFile(cli)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "update.Site") {
		t.Errorf("%s names update.Site, want update.DownloadPage", cli)
	}
}

func TestEditionVersions(t *testing.T) {
	for v, want := range map[string]string{
		"0.1.6465-ko.1":  "0.1.6465",
		"v0.1.6465-ko.2": "0.1.6465",
		"0.1.6465":       "0.1.6465",
		"0.1.6465-rc.1":  "0.1.6465-rc.1",
		"dev":            "dev",
	} {
		if got := UpstreamVersion(v); got != want {
			t.Errorf("UpstreamVersion(%q) = %q, want %q", v, got, want)
		}
	}
	inOrder := []string{"0.1.6366-ko.1", "0.1.6465-ko.1", "0.1.6465-ko.2", "0.1.6465-ko.10", "0.1.7195-ko.1"}
	for i := 1; i < len(inOrder); i++ {
		if a, b := inOrder[i-1], inOrder[i]; !Newer(b, a) || Newer(a, b) {
			t.Errorf("%s is not an update of %s", b, a)
		}
	}
	app, err := os.ReadFile("../gui/assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`if \(/(\S+)/\.test\(s\.version`).FindSubmatch(app)
	if m == nil {
		t.Fatal("app.js doesn't look at the version before Settings' What's new")
	}
	hasNotes := regexp.MustCompile(string(m[1]))
	for v, want := range map[string]bool{
		"0.1.6465":                       true,
		"0.1.6465-ko.1":                  true,
		"v0.1.6465-ko.12":                true,
		"0.1.6465-ko.1-3-g0bcb2cc":       false,
		"0.1.6465-ko.1-3-g0bcb2cc-dirty": false,
		"0.1.6465-ko.1-dirty":            false,
	} {
		if Released(v) != want {
			t.Errorf("Released(%q) = %v", v, !want)
		}
		if hasNotes.MatchString(v) != want {
			t.Errorf("Settings has What's new for %q: %v", v, !want)
		}
	}
}
