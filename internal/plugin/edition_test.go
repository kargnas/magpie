package plugin

import "testing"

// 0.1.6465-ko.1 is yetone/magpie 0.1.6465, so it runs a plugin that needs
// that version.
func TestEditionRunsPluginsForItsUpstreamVersion(t *testing.T) {
	old := MagpieVersion
	t.Cleanup(func() { MagpieVersion = old })
	MagpieVersion = "0.1.6465-ko.1"
	if got := newerThanThis("0.1.6465"); got != "" {
		t.Errorf("a plugin for 0.1.6465 is said to need magpie %s", got)
	}
	if got := newerThanThis("0.1.6466"); got != "0.1.6466" {
		t.Errorf("a plugin for 0.1.6466: needs %q", got)
	}
}
