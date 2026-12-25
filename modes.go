package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Autonomy modes, switched only by user chat phrases and persisted across
// sessions. Canonical stored values: human, agent, ultra.
const (
	directiveHuman = "Gated: ask the user before ambiguous or consequential choices; checkpoint before acting; do not proceed on assumptions."
	directiveAgent = "Autonomous within scope: decide reversible details yourself and proceed without asking; stop only for destructive, irreversible, or out-of-scope actions."
	directiveUltra = "Full autonomy (YOLO): never ask clarifying questions; take the best reversible option and proceed; escalate only on irreversible harm or exhausted retries."
)

const defaultAutonomy = "agent"

func validAutonomy(a string) bool {
	return a == "human" || a == "agent" || a == "ultra"
}

func directiveFor(a string) string {
	switch a {
	case "human":
		return directiveHuman
	case "ultra":
		return directiveUltra
	default:
		return directiveAgent
	}
}

// canonAutonomy maps chat tokens and aliases to canonical mode values.
func canonAutonomy(token string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(token))
	s = strings.TrimPrefix(s, "mode ")
	s = strings.TrimSpace(strings.TrimSuffix(s, "mode"))
	switch s {
	case "human", "ask":
		return "human", true
	case "agent", "auto":
		return "agent", true
	case "ultra", "yolo":
		return "ultra", true
	}
	return "", false
}

var (
	bareModeRe = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(agent\s+mode|human\s+mode|auto\s+mode|ask\s+mode|ultra\s+mode|ultramode|yolo\s+mode)\s*(?:[:.\-]\s*([\s\S]*))?$`)
	// Bare ultra/yolo with a space separator ("ultra mode fix the
	// crash") also switches. Start-anchored and ultra-only, so
	// "agent mode is broken" and "fix the agent mode bug" never do.
	bareUltraSpaceRe = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(ultra\s+mode|ultramode|yolo\s+mode)\s+([\s\S]+)$`)
	// Verb forms, tried in order: end-of-message, mode word plus a
	// separator or whitespace, then a bare colon/dot separator. A bare
	// hyphen (ultra-wide) matches none of them.
	verbModeEndRe  = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:use|switch\s+to|enable|activate|enter|go\s+to)\s+(agent|human|auto|ask|ultra|ultramode|yolo)(?:\s+mode)?\s*$`)
	verbModeWordRe = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:use|switch\s+to|enable|activate|enter|go\s+to)\s+(agent|human|auto|ask|ultra|ultramode|yolo)\s+mode(?:\s*[:.\-]\s*|\s+)([\s\S]+)$`)
	verbModeSepRe  = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:use|switch\s+to|enable|activate|enter|go\s+to)\s+(agent|human|auto|ask|ultra|ultramode|yolo)\s*[:.]\s*([\s\S]+)$`)
	valueModeRe    = regexp.MustCompile(`(?i)^\s*mode\s+(agent|human|ultra|ultramode)\s*(?:[:.\-]\s*([\s\S]*))?$`)
)

// modeSwitchHeadRunes bounds the input fed to the switch regexes. A switch
// phrase is short and starts at the first non-space, so a few thousand runes
// of head always decides it; feeding an 8MiB task to the regexes made a
// spaces-plus-tail stdin take seconds. Rest extraction still uses the full
// original tail, and end-of-message matches on a truncated head are verified
// against the original tail below.
const modeSwitchHeadRunes = 4096

// Go regexp \s is ASCII-only, so these helpers use the same byte class.
func isRegexSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func stripLeadingRegexSpace(s string) string {
	i := 0
	for i < len(s) && isRegexSpace(s[i]) {
		i++
	}
	return s[i:]
}

func allRegexSpace(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isRegexSpace(s[i]) {
			return false
		}
	}
	return true
}

func prefixRunes(s string, n int) string {
	i := 0
	for c := 0; c < n && i < len(s); c++ {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
	}
	return s[:i]
}

// detectModeSwitch reports a chat-activated autonomy switch. A bare mode
// phrase needs end-of-message or a separator after it, so ordinary text
// like "fix the agent mode bug" never switches modes.
func detectModeSwitch(task string) (autonomy, rest string, ok bool) {
	trimmed := stripLeadingRegexSpace(task)
	head := prefixRunes(trimmed, modeSwitchHeadRunes)
	truncated := len(head) < len(trimmed)
	for _, re := range []*regexp.Regexp{bareModeRe, bareUltraSpaceRe, verbModeEndRe, verbModeWordRe, verbModeSepRe, valueModeRe} {
		m := re.FindStringSubmatchIndex(head)
		if m == nil {
			continue
		}
		canon, valid := canonAutonomy(head[m[2]:m[3]])
		if !valid {
			continue
		}
		rest = ""
		if len(m) > 4 && m[4] >= 0 {
			// Rest group present: the phrase and its separator are
			// inside the head, so the original rest is the full tail
			// from the same offset.
			rest = strings.TrimSpace(trimmed[m[4]:])
			return canon, rest, true
		}
		if !truncated {
			return canon, rest, true
		}
		// The match relied on end-of-text at the head boundary. Verify
		// against the original tail after the mode token (group 1).
		tail := stripLeadingRegexSpace(trimmed[m[3]:])
		switch re {
		case verbModeEndRe:
			if allRegexSpace(tail) || (len(tail) >= 4 && strings.EqualFold(tail[:4], "mode") && allRegexSpace(tail[4:])) {
				return canon, rest, true
			}
		default: // bareModeRe, valueModeRe: optional separator then rest
			if allRegexSpace(tail) {
				return canon, rest, true
			}
			if len(tail) > 0 && (tail[0] == ':' || tail[0] == '.' || tail[0] == '-') {
				return canon, strings.TrimSpace(tail[1:]), true
			}
		}
	}
	return "", "", false
}

type autonomyState struct {
	Autonomy  string `json:"autonomy"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

func statePath() string {
	if v := os.Getenv("UNIVERSAL_ROUTER_STATE"); v != "" {
		return v
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "universal-router", "state.json")
}

func loadAutonomy() string {
	data, err := os.ReadFile(statePath())
	if err != nil {
		return defaultAutonomy
	}
	var s autonomyState
	if json.Unmarshal(data, &s) != nil {
		return defaultAutonomy
	}
	canon, valid := canonAutonomy(s.Autonomy)
	if !valid {
		return defaultAutonomy
	}
	return canon
}

func saveAutonomy(a string) error {
	p := statePath()
	if p == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	s := autonomyState{Autonomy: a, UpdatedAt: time.Now().UTC().Format(time.RFC3339)}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp-" + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	// Windows rename-over-existing can lose a parallel race; retry
	// briefly before giving up (a directory destination always fails).
	var rerr error
	for attempt := 0; attempt < 20; attempt++ {
		if rerr = os.Rename(tmp, p); rerr == nil {
			return nil
		}
		time.Sleep(time.Duration(attempt+1) * time.Millisecond)
	}
	_ = os.Remove(tmp)
	return rerr
}
