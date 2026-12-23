package gateway

import (
	"strconv"
	"strings"
	"testing"
)

// Ultracode switched on or off right after a tool was interrupted: Claude
// Code 2.1.357 says so in a {role: "system"} message after the call's
// result and the user's next words, as it sent it to a local stand-in for
// Anthropic. The run waiting on the call is told it with the result; left
// out as an agent's notice, its model went on as before the switch.
func TestClaudeUltracodeSwitchGoesOnWithTheResults(t *testing.T) {
	for _, notice := range []string{
		"Ultracode is on: optimize for the most exhaustive, correct answer — not the fastest or cheapest. Use the Workflow tool on every substantive task; token cost is not a constraint. See the **Ultracode** section and quality patterns in the workflow authoring reference. Solo only on conversational/trivial turns.",
		"Ultracode is off — the Workflow tool's standard opt-in rule applies again.",
	} {
		got, said, _ := continuing(t, notifyBody(`,{"type":"text","text":"do it again"}]},{"role":"system","content":[{"type":"text","text":`+strconv.Quote(notice)+`}]}`))
		if text := resultText(got); !strings.HasPrefix(text, "slept") || !strings.Contains(text, notice) {
			t.Errorf("call-1 was answered %q, want the tool's output and %q", text, notice)
		}
		if len(said) != 1 || said[0] != "do it again" {
			t.Errorf("Claude Code was written %q, want the user's words alone", said)
		}
	}
}
