package agent

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/provider"
)

// A magpie model in T3 Code has T3's Ultracode switch, off at first, when
// Claude Code is told it takes xhigh (claudeCapabilities): a routing group
// or a relay's Claude that reaches xhigh, and a model that reaches max
// without it. T3 sends Claude Code the switch only for a model that shows
// it, so without one Ultracode couldn't be turned on for group/…, auto/…
// or zgap/… there. A Claude model Claude Code has no xhigh for (Opus 4.6)
// has none, nor a model that stops at high.
func TestT3CodeUltracodeSwitch(t *testing.T) {
	all := []string{"low", "medium", "high", "xhigh", "max"}
	for _, c := range []struct {
		id      string
		efforts []string
		want    bool
	}{
		{"group/smart", all, true},
		{"auto/glm-5.4", []string{"low", "high", "max"}, true},
		{"zgap/claude-opus-5-6", all, true},
		{"zgap/claude-opus-4-6", all, false},
		{"group/small", []string{"low", "medium", "high"}, false},
		{"glm/glm-4.6", nil, false},
	} {
		var got []string
		if caps := t3Capabilities(c.id, c.efforts); caps != nil {
			for _, d := range caps["optionDescriptors"].([]map[string]any) {
				if d["id"] == "ultracode" {
					b, _ := json.Marshal(d)
					got = append(got, string(b))
				}
			}
		}
		var want []string
		if c.want {
			want = []string{`{"id":"ultracode","label":"Ultracode","type":"boolean"}`}
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s %v: Ultracode switch %v, want %v", c.id, c.efforts, got, want)
		}
	}
}

// Moved with a model added that no Sync has told Claude Code of yet, the
// list of what each model can do (CLAUDE_CODE_MODEL_CAPABILITIES) is still
// magpie's: with the record of the list from before the move, it read as
// the user's, and a model added later was never told, so Claude Code on a
// gateway turned Ultracode down for it.
func TestPortMoveKeepsClaudeCapabilities(t *testing.T) {
	t.Setenv("MAGPIE_ADDR", "")
	home := syncHome(t)
	managed := claudeManaged
	claudeManaged = func() string { return filepath.Join(home, "managed-settings.json") }
	t.Cleanup(func() { claudeManaged = managed })
	add := func(id string) {
		t.Helper()
		if err := provider.Save(provider.Provider{ID: id, Name: id, Chat: "http://127.0.0.1:1/v1", Key: "k", Models: []string{"a"}}); err != nil {
			t.Fatal(err)
		}
		if err := provider.SetModelEfforts(id+"/a", []string{"high", "xhigh"}); err != nil {
			t.Fatal(err)
		}
	}
	add("v")
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{}`)
	setPort(t, 3591)
	if err := claude(home).Apply("model", "v/a"); err != nil {
		t.Fatal(err)
	}
	on := OnGateway()
	add("w")
	setPort(t, 3592)
	if _, err := Rewire(on); err != nil {
		t.Fatal(err)
	}
	add("x")
	if err := claude(home).Sync(); err != nil {
		t.Fatal(err)
	}
	if caps, _ := edit.GetJSON(path, "env."+claudeCapsEnv); !strings.Contains(caps, "x/a=effort,xhigh_effort") {
		t.Fatalf("a model added after the move isn't told: %q", caps)
	}
}
