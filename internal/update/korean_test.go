package update

import (
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

// This build reads updates from GitHub alone, whichever source Settings
// names: usemagpie.ai's feed is yetone/magpie's.
func TestSourceIsGitHubWhateverSettingsSay(t *testing.T) {
	fixedSource = kargnasSource
	t.Cleanup(func() { fixedSource = "" })
	for _, src := range []string{"", settings.UpdateSourceSite, settings.UpdateSourceGitHub} {
		sourceFor(t, src)
		if got := Source(); got != settings.UpdateSourceGitHub {
			t.Errorf("Settings %q: Source() = %q", src, got)
		}
	}
}

func TestUpstreamOfKoreanVersions(t *testing.T) {
	for v, want := range map[string]string{
		"0.1.6059-ko.1":  "0.1.6059",
		"v0.1.6059-ko.2": "0.1.6059",
		"0.1.6059":       "0.1.6059",
		"0.1.6059-rc.1":  "0.1.6059-rc.1",
		"0.1.6059-kor.1": "0.1.6059-kor.1",
		"dev":            "dev",
	} {
		if got := UpstreamVersion(v); got != want {
			t.Errorf("UpstreamVersion(%q) = %q, want %q", v, got, want)
		}
	}
}

// A Korean release is a release, ordered by yetone/magpie's version first
// and the Korean build after it, and a git describe past its tag is not.
func TestKoreanVersionOrder(t *testing.T) {
	for _, v := range []string{"0.1.6059-ko.1", "0.1.6125-ko.12"} {
		if !Released(v) {
			t.Errorf("%s is not a release", v)
		}
	}
	for _, c := range [][2]string{
		{"0.1.6059-ko.2", "0.1.6059-ko.1"},
		{"0.1.6059-ko.10", "0.1.6059-ko.9"},
		{"0.1.6125-ko.1", "0.1.6059-ko.9"},
	} {
		if !Newer(c[0], c[1]) || Newer(c[1], c[0]) {
			t.Errorf("want %s after %s", c[0], c[1])
		}
	}
}
