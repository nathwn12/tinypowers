package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

const version = "1.0.0"

const usageText = `universal-router - provider-agnostic task router

Usage:
  universal-router <task>            print routed hint (task may also come on stdin)
  universal-router --json <task>     print routing decision as JSON
  universal-router --why <task>      print route evidence as JSON
  universal-router --list            list the 17 skill names
  universal-router --checklist <skill>  print quick checklist for a skill
  universal-router --skill <skill>      print full manual for a skill
  universal-router --mode               show current autonomy mode
  universal-router --mode <mode>        set autonomy mode: human, agent, ultra
  universal-router --version
  universal-router --help

Exit codes: 0 = routed or switched, 2 = usage or I/O error, 3 = no route.
Say "skip universal-router" (or set UNIVERSAL_ROUTER_OFF=1) to stay silent.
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
			fmt.Fprintf(stderr, "universal-router: %v\n", err)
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
		fmt.Fprintf(stdout, "universal-router %s\n", version)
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
			fmt.Fprintf(stderr, "universal-router: %v\n", err)
			return 2
		}
		return handleWhy(task, stdout, stderr)
	case "--json":
		task, err := taskFrom(args[1:], stdin)
		if err != nil {
			fmt.Fprintf(stderr, "universal-router: %v\n", err)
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
			fmt.Fprintf(stderr, "universal-router: unknown flag %s\n", args[0])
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
		fmt.Fprintf(stderr, "universal-router: %v\n", err)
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
	RouteMode *string `json:"route_mode"`
	Rule      string  `json:"rule"`
	Matched   string  `json:"matched"`
	Autonomy  string  `json:"autonomy"`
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
	p := whyPayload{Rule: ev.Rule, Matched: ev.Matched, Autonomy: loadAutonomy()}
	if m != "" {
		p.RouteMode = &m
	}
	return writeJSON(stdout, p)
}

type switchPayload struct {
	Switched  string `json:"switched"`
	Autonomy  string `json:"autonomy"`
	Directive string `json:"directive"`
}

type routePayload struct {
	RouteMode string   `json:"route_mode"`
	Skill     string   `json:"skill"`
	Level     string   `json:"level"`
	Procedure string   `json:"procedure"`
	Base      string   `json:"base"`
	Autonomy  string   `json:"autonomy"`
	Directive string   `json:"directive"`
	Switched  string   `json:"switched,omitempty"`
	Evidence  evidence `json:"evidence"`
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
		fmt.Fprintf(stderr, "universal-router: unknown autonomy mode %q (want human, agent, or ultra)\n", args[0])
		return 2
	}
	if err := saveAutonomy(canon); err != nil {
		fmt.Fprintf(stderr, "universal-router: cannot persist mode: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "Autonomy: %s mode. %s\n", canon, directiveFor(canon))
	return 0
}

func printSwitch(asJSON bool, canon string, stdout io.Writer) int {
	if asJSON {
		return writeJSON(stdout, switchPayload{Switched: canon, Autonomy: canon, Directive: directiveFor(canon)})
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
				fmt.Fprintf(stderr, "universal-router: cannot persist mode: %v\n", err)
				return 2
			}
			fmt.Fprintf(stderr, "universal-router: cannot persist mode: %v\n", err)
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
		fmt.Fprintf(stderr, "universal-router: %v\n", err)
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
			fmt.Fprintf(stderr, "universal-router: %v\n", perr)
			return 2
		}
		return writeJSON(stdout, routePayload{
			RouteMode: mode, Skill: r.skill, Level: level, Procedure: proc,
			Base: baseDirective, Autonomy: autonomy, Directive: directiveFor(autonomy),
			Switched: switched, Evidence: ev,
		})
	}
	fmt.Fprintf(stdout, "%s\nAutonomy: %s mode. %s\n", hint, autonomy, directiveFor(autonomy))
	return 0
}
