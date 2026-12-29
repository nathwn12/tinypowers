package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

const version = "1.0.0"

// protocolSchemaVersion is the shared routing protocol version (see
// protocol/PROTOCOL.md). Bump only with both implementing repos green.
const protocolSchemaVersion = 1

const usageText = `tinypowers - provider-agnostic task router

Usage:
  tinypowers <task>               print routed hint (task may also come on stdin)
  tinypowers --json <task>        print routing decision as JSON
  tinypowers --why <task>         print route evidence as JSON
  tinypowers --list               list the 17 skill names
  tinypowers --list --json        print the routing registry export as JSON
  tinypowers --checklist <skill>  print quick checklist for a skill
  tinypowers --skill <skill>      print full manual for a skill
  tinypowers --mode               show current autonomy mode
  tinypowers --mode <mode>        set autonomy mode: human, agent, ultra
  tinypowers --version
  tinypowers --help

Exit codes: 0 = routed or switched, 2 = usage or I/O error, 3 = no route.
Say "skip tinypowers" (or set TINYPOWERS_OFF=1) to stay silent.
Autonomy modes switch by chat phrase: "human mode", "agent mode", "ultra mode".
`

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		if stdinIsTerminal(stdin) {
			fmt.Fprint(stderr, usageText)
			return 2
		}
		task, err := readStdin(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "tinypowers: %v\n", err)
			return 2
		}
		if strings.TrimSpace(task) == "" {
			fmt.Fprint(stderr, usageText)
			return 2
		}
		return handleTask(task, false, stdout, stderr)
	}
	switch args[0] {
	case "--list":
		if len(args) == 2 && args[1] == "--json" {
			return handleListJSON(stdout, stderr)
		}
		if len(args) != 1 {
			return usageErr(stderr)
		}
		names := make([]string, 0, len(byName))
		for name := range byName {
			names = append(names, name)
		}
		sort.Strings(names)
		fmt.Fprintln(stdout, strings.Join(names, "\n"))
		return 0
	case "--version", "-version":
		if len(args) != 1 {
			return usageErr(stderr)
		}
		fmt.Fprintf(stdout, "tinypowers %s\n", version)
		return 0
	case "--help", "-h", "help":
		if len(args) != 1 {
			return usageErr(stderr)
		}
		fmt.Fprint(stdout, usageText)
		return 0
	case "--":
		if len(args) == 1 {
			return usageErr(stderr)
		}
		return handleTask(strings.Join(args[1:], " "), false, stdout, stderr)
	case "--why":
		task, err := taskFrom(args[1:], stdin)
		if err != nil {
			fmt.Fprintf(stderr, "tinypowers: %v\n", err)
			return 2
		}
		return handleWhy(task, stdout, stderr)
	case "--json":
		task, err := taskFrom(args[1:], stdin)
		if err != nil {
			fmt.Fprintf(stderr, "tinypowers: %v\n", err)
			return 2
		}
		return handleTask(task, true, stdout, stderr)
	case "--checklist":
		if len(args) != 2 {
			return usageErr(stderr)
		}
		return printProcedure(args[1], "checklist", stdout, stderr)
	case "--skill":
		if len(args) != 2 {
			return usageErr(stderr)
		}
		return printProcedure(args[1], "full", stdout, stderr)
	case "--mode":
		return handleMode(args[1:], stdout, stderr)
	default:
		if strings.HasPrefix(args[0], "--") || strings.HasPrefix(args[0], "-") {
			fmt.Fprintf(stderr, "tinypowers: unknown flag %s\n", args[0])
			return usageErr(stderr)
		}
		return handleTask(strings.Join(args, " "), false, stdout, stderr)
	}
}

func usageErr(stderr io.Writer) int {
	fmt.Fprint(stderr, usageText)
	return 2
}

func stdinIsTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

func readStdin(r io.Reader) (string, error) {
	b, err := io.ReadAll(io.LimitReader(r, 8<<20))
	return string(b), err
}

func taskFrom(parts []string, stdin io.Reader) (string, error) {
	if len(parts) > 0 && parts[0] == "--" {
		parts = parts[1:]
	}
	if len(parts) > 0 {
		return strings.Join(parts, " "), nil
	}
	if stdinIsTerminal(stdin) {
		return "", nil
	}
	return readStdin(stdin)
}

func printProcedure(name, level string, stdout, stderr io.Writer) int {
	proc, err := procedure(name, level)
	if err != nil {
		fmt.Fprintf(stderr, "tinypowers: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, proc)
	return 0
}

func writeJSON(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return 2
	}
	return 0
}

type whyPayload struct {
	SchemaVersion int      `json:"schema_version"`
	Skill         string   `json:"skill,omitempty"`
	RouteMode     *string  `json:"route_mode"`
	Rule          string   `json:"rule"`
	Matched       string   `json:"matched"`
	Negated       []string `json:"negated"`
	Suppressed    []string `json:"suppressed"`
	Autonomy      string   `json:"autonomy"`
}

func handleWhy(task string, stdout, stderr io.Writer) int {
	if strings.TrimSpace(task) == "" {
		if offEnv() {
			return 3
		}
		return usageErr(stderr)
	}
	var ev evidence
	m := selectMode(task, false, &ev)
	if ev.Negated == nil {
		ev.Negated = []string{}
	}
	if ev.Suppressed == nil {
		ev.Suppressed = []string{}
	}
	p := whyPayload{SchemaVersion: protocolSchemaVersion, Rule: ev.Rule, Matched: ev.Matched, Negated: ev.Negated, Suppressed: ev.Suppressed, Autonomy: loadAutonomy()}
	if m != "" {
		p.RouteMode = &m
		p.Skill = ruleByMode[m].skill
	}
	return writeJSON(stdout, p)
}

type switchPayload struct {
	SchemaVersion int    `json:"schema_version"`
	Switched      string `json:"switched"`
	Autonomy      string `json:"autonomy"`
	Directive     string `json:"directive"`
}

type routePayload struct {
	SchemaVersion int      `json:"schema_version"`
	RouteMode     string   `json:"route_mode"`
	Skill         string   `json:"skill"`
	Level         string   `json:"level"`
	ProcedureTier string   `json:"procedure_tier"`
	Procedure     string   `json:"procedure"`
	Hint          string   `json:"hint"`
	Base          string   `json:"base"`
	Autonomy      string   `json:"autonomy"`
	Directive     string   `json:"directive"`
	Switched      string   `json:"switched,omitempty"`
	Evidence      evidence `json:"evidence"`
}

func handleMode(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		a := loadAutonomy()
		fmt.Fprintf(stdout, "%s\n%s\n(state: %s)\n", a, directiveFor(a), statePath())
		return 0
	}
	if len(args) > 1 {
		return usageErr(stderr)
	}
	canon, valid := canonAutonomy(args[0])
	if !valid {
		fmt.Fprintf(stderr, "tinypowers: unknown autonomy mode %q (want human, agent, or ultra)\n", args[0])
		return 2
	}
	if err := saveAutonomy(canon); err != nil {
		fmt.Fprintf(stderr, "tinypowers: cannot persist mode: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "Autonomy: %s mode. %s\n", canon, directiveFor(canon))
	return 0
}

func printSwitch(asJSON bool, canon string, stdout io.Writer) int {
	if asJSON {
		return writeJSON(stdout, switchPayload{SchemaVersion: protocolSchemaVersion, Switched: canon, Autonomy: canon, Directive: directiveFor(canon)})
	}
	fmt.Fprintf(stdout, "Autonomy: %s mode. %s\n", canon, directiveFor(canon))
	return 0
}

func handleTask(task string, asJSON bool, stdout, stderr io.Writer) int {
	if offEnv() {
		return 3
	}
	if strings.TrimSpace(task) == "" {
		return usageErr(stderr)
	}
	switched := ""
	requested := ""
	if canon, rest, ok := detectModeSwitch(task); ok {
		if err := saveAutonomy(canon); err != nil {
			if strings.TrimSpace(rest) == "" {
				fmt.Fprintf(stderr, "tinypowers: cannot persist mode: %v\n", err)
				return 2
			}
			fmt.Fprintf(stderr, "tinypowers: cannot persist mode: %v\n", err)
			requested = canon
			switched = canon
		} else {
			switched = canon
		}
		if strings.TrimSpace(rest) == "" {
			return printSwitch(asJSON, canon, stdout)
		}
		task = rest
	}
	autonomy := loadAutonomy()
	if requested != "" {
		autonomy = requested
	}
	var ev evidence
	hint, mode, err := routeText(task, false, &ev)
	if err != nil {
		fmt.Fprintf(stderr, "tinypowers: %v\n", err)
		return 2
	}
	if mode == "" {
		if switched != "" {
			return printSwitch(asJSON, switched, stdout)
		}
		return 3
	}
	if asJSON {
		r := ruleByMode[mode]
		level := levelFor(task)
		proc, perr := procedure(r.skill, level)
		if perr != nil {
			fmt.Fprintf(stderr, "tinypowers: %v\n", perr)
			return 2
		}
		if ev.Negated == nil {
			ev.Negated = []string{}
		}
		if ev.Suppressed == nil {
			ev.Suppressed = []string{}
		}
		return writeJSON(stdout, routePayload{
			SchemaVersion: protocolSchemaVersion,
			RouteMode:     mode, Skill: r.skill, Level: level, ProcedureTier: level, Procedure: proc,
			Hint: hint,
			Base: baseDirective, Autonomy: autonomy, Directive: directiveFor(autonomy),
			Switched: switched, Evidence: ev,
		})
	}
	fmt.Fprintf(stdout, "%s\nAutonomy: %s mode. %s\n", hint, autonomy, directiveFor(autonomy))
	return 0
}

// Registry export (--list --json): the single source tools/generate-rules.mjs
// turns into registry.json and muse-plugin/hooks/rules.json. Pattern sources
// are the compiled Go regexps without the leading (?i) flag (JS adds flags).
type exportRule struct {
	Mode    string `json:"mode"`
	Pattern string `json:"pattern"`
	Skill   string `json:"skill"`
}

type exportIntent struct {
	Key     string `json:"key"`
	Pattern string `json:"pattern"`
}

type exportProcedures struct {
	Short     string `json:"short"`
	Checklist string `json:"checklist"`
}

type registryExport struct {
	SchemaVersion   int                         `json:"schema_version"`
	BaseDirective   string                      `json:"baseDirective"`
	Directives      map[string]string           `json:"directives"`
	DefaultAutonomy string                      `json:"defaultAutonomy"`
	OffPattern      string                      `json:"offPattern"`
	NegatedPattern  string                      `json:"negatedPattern"`
	ActionPattern   string                      `json:"actionPattern"`
	Rules           []exportRule                `json:"rules"`
	Intents         []exportIntent              `json:"intents"`
	Procedures      map[string]exportProcedures `json:"procedures"`
}

func stripREFlag(re *regexp.Regexp) string {
	return strings.TrimPrefix(re.String(), "(?i)")
}

func handleListJSON(stdout, stderr io.Writer) int {
	exp := registryExport{
		SchemaVersion:   protocolSchemaVersion,
		BaseDirective:   baseDirective,
		DefaultAutonomy: defaultAutonomy,
		OffPattern:      offPatternSrc,
		NegatedPattern:  negatedPattern,
		ActionPattern:   actionPatternSrc,
		Directives: map[string]string{
			"human": directiveHuman,
			"agent": directiveAgent,
			"ultra": directiveUltra,
		},
		Procedures: map[string]exportProcedures{},
	}
	for _, r := range rules {
		exp.Rules = append(exp.Rules, exportRule{Mode: r.mode, Pattern: r.pattern, Skill: r.skill})
	}
	for _, it := range intents {
		exp.Intents = append(exp.Intents, exportIntent{Key: it.key, Pattern: stripREFlag(it.re)})
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		short, err := procedure(name, "short")
		if err != nil {
			fmt.Fprintf(stderr, "tinypowers: %v\n", err)
			return 2
		}
		card, err := procedure(name, "checklist")
		if err != nil {
			fmt.Fprintf(stderr, "tinypowers: %v\n", err)
			return 2
		}
		exp.Procedures[name] = exportProcedures{Short: short, Checklist: card}
	}
	return writeJSON(stdout, exp)
}
