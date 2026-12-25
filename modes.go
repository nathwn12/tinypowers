package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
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
	bareModeRe  = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(agent\s+mode|human\s+mode|auto\s+mode|ask\s+mode|ultra\s+mode|ultramode|yolo\s+mode)\s*(?:[:.\-]\s*([\s\S]*))?$`)
	verbModeRe  = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:use|switch\s+to|enable|activate|enter|go\s+to)\s+(agent|human|auto|ask|ultra|ultramode|yolo)(?:\s+mode)?\s*(?:[:.\-]\s*)?([\s\S]*)$`)
	valueModeRe = regexp.MustCompile(`(?i)^\s*mode\s+(agent|human|ultra|ultramode)\s*(?:[:.\-]\s*)?([\s\S]*)$`)
)

// detectModeSwitch reports a chat-activated autonomy switch. A bare mode
// phrase needs end-of-message or a separator after it, so ordinary text
// like "fix the agent mode bug" never switches modes.
func detectModeSwitch(task string) (autonomy, rest string, ok bool) {
	for _, re := range []*regexp.Regexp{bareModeRe, verbModeRe, valueModeRe} {
		m := re.FindStringSubmatch(task)
		if m == nil {
			continue
		}
		canon, valid := canonAutonomy(m[1])
		if !valid {
			continue
		}
		return canon, strings.TrimSpace(m[2]), true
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
	if json.Unmarshal(data, &s) != nil || !validAutonomy(s.Autonomy) {
		return defaultAutonomy
	}
	return s.Autonomy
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
	return os.WriteFile(p, append(data, '\n'), 0o644)
}
