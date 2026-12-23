package agent

// t3Ultracode is the Ultracode switch T3 Code shows beside a magpie model,
// as its own Claude models have it, off at first. T3 sends Claude Code the
// switch only for a model that shows it, so without one Ultracode couldn't
// be turned on for a routing group or a relay's model there. It is for a
// model Claude Code is told takes xhigh (claudeCapabilities): one that
// reaches xhigh, or max without it, but not a Claude model Claude Code has
// no xhigh for.
func t3Ultracode(id string, efforts []string) []map[string]any {
	if !contains(claudeEffortsFor(id), "xhigh") || !contains(efforts, "xhigh") && !contains(efforts, "max") {
		return nil
	}
	return []map[string]any{{"id": "ultracode", "label": "Ultracode", "type": "boolean"}}
}

// capsRecord ends the stash key holding the capabilities magpie last told
// Claude Code (claudeCapsEnv). It records what magpie wrote, as wiredAt
// does, so a move of the gateway keeps the one written during the move:
// with the one from before it, the list read as the user's own and was
// never written again.
const capsRecord = ".capabilities"
