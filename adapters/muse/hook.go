// Tinypowers UserPromptSubmit hook. No daemon, network or third-party packages.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed routes.json
var source []byte

type rules struct {
	Base, Negated, Followup string
	Names                   map[string]string
	Intents                 [][2]string
}

func (r *rules) selectMode(query string) string {
	if os.Getenv("TINYPOWERS_OFF") == "1" || strings.Contains(query, "[tinypowers/") || strings.Contains(query, "superpowers:using-superpowers") {
		return ""
	}
	runes := []rune(query)
	if len(runes) > 8192 {
		runes = runes[:8192]
	}
	q := regexp.MustCompile(r.Negated).ReplaceAllString(strings.ToLower(string(runes)), " ")
	for _, pair := range r.Intents {
		key := pair[0]
		hit := regexp.MustCompile(pair[1]).FindString(q)
		if hit == "" {
			continue
		}
		switch key {
		case "off", "none":
			return ""
		case "question":
			if regexp.MustCompile(r.Followup).MatchString(q) {
				continue
			}
			return ""
		case "named":
			for mode, name := range r.Names {
				if name == hit {
					return mode
				}
			}
			return ""
		case "explicit":
			fields := strings.Fields(hit)
			return fields[len(fields)-1]
		default:
			return key
		}
	}
	return ""
}

func respond(hint string) {
	json.NewEncoder(os.Stdout).Encode(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "UserPromptSubmit", "additionalContext": hint}})
}

func main() {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	dir := filepath.Dir(exe)
	// An opt-in preview uses the existing file access policy, only in the
	// configured workspace. Never resolve the interpreter from the workspace.
	if _, err = os.Stat(filepath.Join(dir, "preview-roots.txt")); err == nil && len(os.Args) == 2 && filepath.IsAbs(os.Args[1]) {
		cmd := exec.Command(os.Args[1], "-I", filepath.Join(dir, "hook.py"))
		cmd.Stdin = bytes.NewReader(raw)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err = cmd.Run(); err != nil {
			panic(err)
		}
		return
	}
	var r rules
	if err = json.Unmarshal(source, &r); err != nil {
		panic(err)
	}
	var input struct{ Prompt string }
	_ = json.Unmarshal(raw, &input)
	hint := ""
	// Launcher constraints remain visible to the model, outside the assignment.
	header, body, multiline := strings.Cut(input.Prompt, "\n")
	worker := multiline && strings.HasPrefix(header, "You are a single Muse worker managed by ") &&
		strings.HasSuffix(strings.TrimSpace(header), "Report evidence and limitations.")
	if worker {
		input.Prompt = body
	}
	mode := r.selectMode(input.Prompt)
	if worker && (mode == "orchestrate" || mode == "workers") {
		mode = ""
	}
	if mode != "" {
		name := r.Names[mode]
		f, err := os.Open(filepath.Join(dir, "skills", name, "SKILL.md"))
		if err != nil {
			respond("")
			return
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, 2048))
		if err != nil {
			panic(err)
		}
		_, body, ok := strings.Cut(strings.ReplaceAll(string(data), "\r\n", "\n"), "## Tinypowers\n\n")
		if !ok {
			respond("")
			return
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(input.Prompt)), "tinypowers checklist ") {
			_, body, _ = strings.Cut(body, "## Quick checklist\n\n")
		}
		card, _, _ := strings.Cut(body, "\n\n")
		hint = fmt.Sprintf("[tinypowers/%s] %s | %s %s", mode, name, card, r.Base)
	}
	respond(hint)
}
