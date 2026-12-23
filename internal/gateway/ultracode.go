package gateway

// ultracodeSwitched is Claude Code's word that Ultracode was switched on or
// off in a session ("Ultracode is on: …", "Ultracode is off — …", as
// 2.1.357 says it), a line of a {role: "system"} message. taskOrAgentMsg
// takes it with the notifications, so a run waiting on a tool's result
// hears of the switch too.
const ultracodeSwitched = `(?m:^Ultracode is (?:on|off)\b[^\n]*)`
