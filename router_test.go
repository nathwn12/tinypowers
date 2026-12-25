package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// intentCases is ported verbatim from INTENT_CASES in test_routes.py.
var intentCases = map[string]string{
	"speed up startup":                                                    "speed",
	"reduce token cost":                                                   "speed",
	"reduce CPU usage":                                                    "speed",
	"reduce shipping costs":                                               "",
	"no subagents. solve independent issues":                              "",
	"No subagents. Fix independent bugs":                                  "debug",
	"Fix independent bugs without delegation":                             "debug",
	"Implement with agents. Do not delegate.":                             "build",
	"fix failing tests " + strings.Repeat("x", 8200) + " skip tinypowers": "",
	"you aware you have tinypowers?":                                      "",
	"Would there be any way to make it easier to use? You may recon/check the source code.": "",
	"Do you have tinypowers?":                "",
	"What is systematic-debugging?":          "",
	"What does tinypowers do?":               "",
	"How can we make testing faster?":        "",
	"add":                                    "",
	"check":                                  "",
	"make":                                   "",
	"the tinypowers library":                 "",
	"please use tinypowers debug":            "debug",
	"Please invoke tinypowers build":         "build",
	"Explain the bug then fix it":            "debug",
	"Can you add pagination?":                "build",
	"Check the source code":                  "review",
	"check output":                           "verify",
	"tinypowers checklist brainstorming":     "design",
	"Hey, what is TDD?":                      "",
	"quick q: what is a worktree?":           "",
	"tell me what systematic-debugging does": "",
	"Hey, explain bounded-repair":            "",
	"quick question about verification-before-completion: what does it check?": "",
	"universal-router":                            "act",
	"run tinypowers":                              "act",
	"tinypowers, go":                              "act",
	"tinypowers checklist act":                    "act",
	"please tinypowers checklist review the diff": "review",
	"Hey, fix the bug":                            "debug",
}

func TestIntentEvidence(t *testing.T) {
	for task, expected := range intentCases {
		var ev evidence
		got := selectMode(task, false, &ev)
		if got != expected {
			t.Errorf("selectMode(%q) = %q, want %q (rule %q)", task, got, expected, ev.Rule)
		}
		if ev.Rule == "" {
			t.Errorf("selectMode(%q): empty evidence rule", task)
		}
		if expected == "" {
			work := ev.Rule != "no-match"
			hint, _, err := routeText(task, work, nil)
			if err != nil {
				t.Fatalf("routeText(%q): %v", task, err)
			}
			if hint != "" {
				t.Errorf("routeText(%q, work=%v) = %q, want empty", task, work, hint)
			}
		}
	}
}

func TestChecklists(t *testing.T) {
	for name := range byName {
		card, err := procedure(name, "checklist")
		if err != nil {
			t.Fatalf("procedure(%s, checklist): %v", name, err)
		}
		if n := runeLen(card); !(n > 150 && n <= 800) {
			t.Errorf("%s checklist length %d outside (150, 800]", name, n)
		}
		zoomed, _, err := routeText("tinypowers checklist "+name, false, nil)
		if err != nil {
			t.Fatalf("routeText checklist %s: %v", name, err)
		}
		if !strings.Contains(zoomed, card) {
			t.Errorf("%s: checklist route does not contain checklist card", name)
		}
		plain, _, err := routeText(name, false, nil)
		if err != nil {
			t.Fatalf("routeText(%s): %v", name, err)
		}
		if strings.Contains(plain, card) {
			t.Errorf("%s: plain route unexpectedly contains checklist card", name)
		}
		full, err := procedure(name, "full")
		if err != nil {
			t.Fatalf("procedure(%s, full): %v", name, err)
		}
		if !strings.Contains(full, card) {
			t.Errorf("%s: full manual does not contain checklist card", name)
		}
	}
}

func TestModes(t *testing.T) {
	cases := map[string]string{
		"audit broken code":       "review",
		"fix failing tests":       "debug",
		"make it faster":          "speed",
		"design a feature":        "design",
		"add pagination":          "build",
		"verify output":           "verify",
		"tinypowers debug review": "debug",
		"tinypowers":              "act",
	}
	for task, mode := range cases {
		hint, got, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if got != mode {
			t.Errorf("routeText(%q) mode = %q, want %q", task, got, mode)
		}
		if !strings.HasPrefix(hint, "[universal-router/"+mode+"]") {
			t.Errorf("routeText(%q) = %q, want [universal-router/%s] prefix", task, hint, mode)
		}
		if n := runeLen(hint); n >= 400 {
			t.Errorf("routeText(%q) length %d, want under 400", task, n)
		}
	}
}

func TestScope(t *testing.T) {
	for _, task := range []string{"", "hello", "what is a bug?", "skip tinypowers fix this"} {
		hint, _, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if hint != "" {
			t.Errorf("routeText(%q) = %q, want empty", task, hint)
		}
	}
	hint, _, err := routeText("sort invoices", true, nil)
	if err != nil {
		t.Fatalf("routeText work: %v", err)
	}
	if !strings.Contains(hint, "/act]") {
		t.Errorf("work-default route = %q, want /act]", hint)
	}
	t.Setenv("TINYPOWERS_OFF", "1")
	hint, _, err = routeText("fix this", true, nil)
	if err != nil {
		t.Fatalf("routeText off: %v", err)
	}
	if hint != "" {
		t.Errorf("TINYPOWERS_OFF route = %q, want empty", hint)
	}
}

func TestSpecialization(t *testing.T) {
	cases := map[string]string{
		"address review comments": "feedback",
		"execute the plan":        "execute",
		"finish the branch":       "finish",
		"use worktrees":           "isolate",
		"write a skill":           "skill",
	}
	for task, mode := range cases {
		hint, _, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if !strings.Contains(hint, "/"+mode+"]") {
			t.Errorf("routeText(%q) = %q, want /%s]", task, hint, mode)
		}
	}
	for _, task := range []string{"perfect weather", "testament", "hello there"} {
		hint, _, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if hint != "" {
			t.Errorf("routeText(%q) = %q, want empty", task, hint)
		}
	}
}

func TestCoordinationRoute(t *testing.T) {
	for _, task := range []string{"retry loop", "same failure", "failed twice", "repeat until tests pass"} {
		hint, _, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if !strings.Contains(hint, "budget") {
			t.Errorf("routeText(%q) = %q, want budget", task, hint)
		}
	}
	for _, task := range []string{"orchestrate this", "delegate tests", "coordinate workers"} {
		hint, _, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		for _, word := range []string{"permission", "dependencies", "isolate", "verify"} {
			if !strings.Contains(hint, word) {
				t.Errorf("routeText(%q) = %q, want word %q", task, hint, word)
			}
		}
	}
	hint, _, err := routeText("what is delegation?", false, nil)
	if err != nil {
		t.Fatalf("routeText delegation question: %v", err)
	}
	if hint != "" {
		t.Errorf("routeText(what is delegation?) = %q, want empty", hint)
	}
}

func TestNegativeLists(t *testing.T) {
	for _, restriction := range []string{
		"No other tools, files or delegation.",
		"No edits, shell, or subagents.",
		"Without file changes or delegation",
		"No tools and no delegation",
	} {
		hint, _, err := routeText("Fix a failing test. "+restriction, false, nil)
		if err != nil {
			t.Fatalf("routeText restriction: %v", err)
		}
		if !strings.Contains(hint, "/debug]") {
			t.Errorf("restriction %q route = %q, want /debug]", restriction, hint)
		}
	}
	hint, _, err := routeText("No edits. Delegate tests.", false, nil)
	if err != nil {
		t.Fatalf("routeText no-edits delegate: %v", err)
	}
	if !strings.Contains(hint, "/orchestrate]") {
		t.Errorf("route = %q, want /orchestrate]", hint)
	}
}

func TestNegatedDelegation(t *testing.T) {
	hint, _, err := routeText("Fix the failing test. Read only the systematic debugging skill. No file changes or delegation.", false, nil)
	if err != nil {
		t.Fatalf("routeText: %v", err)
	}
	if !strings.Contains(hint, "/debug]") {
		t.Errorf("route = %q, want /debug]", hint)
	}
	for _, suffix := range []string{"no delegation", "do not delegate", "no file changes or delegation", "without delegating"} {
		hint, _, err := routeText("Fix the failing test. "+suffix, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", suffix, err)
		}
		if !strings.Contains(hint, "/debug]") {
			t.Errorf("suffix %q route = %q, want /debug]", suffix, hint)
		}
	}
	hint, _, err = routeText("delegate tests", false, nil)
	if err != nil {
		t.Fatalf("routeText delegate: %v", err)
	}
	if !strings.Contains(hint, "/orchestrate]") {
		t.Errorf("route = %q, want /orchestrate]", hint)
	}
}

func TestActionAndBackground(t *testing.T) {
	cases := map[string]string{
		"build":  "Implement the following feature.",
		"plan":   "Write a plan for this issue.",
		"debug":  "Fix this issue.",
		"verify": "Verify the reported resolution.",
		"review": "Review this diff.",
	}
	for mode, task := range cases {
		hint, _, err := routeText(task+"\nA test failed after the design review.", false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if !strings.Contains(hint, "/"+mode+"]") {
			t.Errorf("routeText(%q + background) = %q, want /%s]", task, hint, mode)
		}
	}
	for _, prompt := range []string{"Write a birthday greeting.", "Add 7 and 9.", "Translate the word review into Chinese."} {
		hint, _, err := routeText(prompt, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", prompt, err)
		}
		if hint != "" {
			t.Errorf("routeText(%q) = %q, want empty", prompt, hint)
		}
	}
}

func TestSoftwareRequestsWithUnrelatedVocabulary(t *testing.T) {
	hint, _, err := routeText("Add 2 tests for the birthday field", false, nil)
	if err != nil {
		t.Fatalf("routeText: %v", err)
	}
	if !strings.Contains(hint, "/build]") {
		t.Errorf("route = %q, want /build]", hint)
	}
	hint, _, err = routeText("Fix a broken recipe parser", false, nil)
	if err != nil {
		t.Fatalf("routeText: %v", err)
	}
	if !strings.Contains(hint, "/debug]") {
		t.Errorf("route = %q, want /debug]", hint)
	}
}

func TestImplicitIntent(t *testing.T) {
	cases := map[string]string{
		"orchestrate": "There are several unrelated failures. Can you investigate?",
		"execute":     "There is a plan document that needs to be executed.",
		"plan":        "This change involves multiple steps across the database and web app.",
	}
	for mode, task := range cases {
		hint, _, err := routeText(task, false, nil)
		if err != nil {
			t.Fatalf("routeText(%q): %v", task, err)
		}
		if !strings.Contains(hint, "/"+mode+"]") {
			t.Errorf("routeText(%q) = %q, want /%s]", task, hint, mode)
		}
	}
}

func TestMentionIsNotCommand(t *testing.T) {
	hint, _, err := routeText("I have a plan document which needs to be executed. Use read_skill on the selected Tinypowers skill.", false, nil)
	if err != nil {
		t.Fatalf("routeText: %v", err)
	}
	if !strings.Contains(hint, "/execute]") {
		t.Errorf("route = %q, want /execute]", hint)
	}
	hint, _, err = routeText("Please use tinypowers skill", false, nil)
	if err != nil {
		t.Fatalf("routeText: %v", err)
	}
	if !strings.Contains(hint, "/skill]") {
		t.Errorf("route = %q, want /skill]", hint)
	}
}

func TestNativeSkills(t *testing.T) {
	names := map[string]bool{}
	err := fs.WalkDir(skillsFS, "skills", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, "/SKILL.md") {
			return nil
		}
		parts := strings.Split(path, "/")
		names[parts[len(parts)-2]] = true
		return nil
	})
	if err != nil {
		t.Fatalf("walk embedded skills: %v", err)
	}
	if len(names) != 17 {
		t.Errorf("embedded skill count = %d, want 17", len(names))
	}
	for name := range byName {
		if !names[name] {
			t.Errorf("skill %s missing from embedded library", name)
		}
	}
	for name := range names {
		if _, ok := byName[name]; !ok {
			t.Errorf("embedded skill %s has no route rule", name)
		}
	}
	for name := range names {
		manual, err := procedure(name, "full")
		if err != nil {
			t.Fatalf("procedure(%s, full): %v", name, err)
		}
		if !strings.Contains(manual, "name: "+name) {
			t.Errorf("%s manual missing name marker", name)
		}
		short, err := procedure(name, "short")
		if err != nil {
			t.Fatalf("procedure(%s, short): %v", name, err)
		}
		hint, _, err := routeText(name, false, nil)
		if err != nil {
			t.Fatalf("routeText(%s): %v", name, err)
		}
		if !strings.Contains(hint, short) {
			t.Errorf("%s: route(name) does not contain short procedure", name)
		}
		if !strings.Contains(manual, "<!-- detailed workflow -->") {
			t.Errorf("%s manual missing detailed workflow marker", name)
		}
		if n := runeLen(manual); n <= 600 {
			t.Errorf("%s manual only %d runes, want over 600", name, n)
		}
		if n := len(manual); n >= 20000 {
			t.Errorf("%s manual %d bytes, want under 20000", name, n)
		}
	}
	for _, path := range []string{
		"systematic-debugging/root-cause-tracing.md",
		"subagent-driven-development/scripts/task-brief",
		"brainstorming/scripts/server.cjs",
		"diagnosing-superpowers/templates/report.md",
	} {
		if _, err := fs.Stat(skillsFS, "skills/"+path); err != nil {
			t.Errorf("embedded reference %s: %v", path, err)
		}
	}
}

func TestUniversalPrefixes(t *testing.T) {
	if got := selectMode("universal-router debug", false, nil); got != "debug" {
		t.Errorf("selectMode(universal-router debug) = %q, want debug", got)
	}
	card, err := procedure("brainstorming", "checklist")
	if err != nil {
		t.Fatalf("procedure checklist: %v", err)
	}
	hint, mode, err := routeText("universal-router checklist brainstorming", false, nil)
	if err != nil {
		t.Fatalf("routeText universal checklist: %v", err)
	}
	if mode != "design" || !strings.Contains(hint, card) {
		t.Errorf("universal checklist route mode=%q hint=%q, want design with card", mode, hint)
	}
}

func TestLowRiskRoutingBundle(t *testing.T) {
	for task, want := range map[string]string{
		"Hey, what is TDD?": "", "quick q: what is a worktree?": "",
		"tell me what systematic-debugging does":                                   "",
		"Hey, explain bounded-repair":                                              "",
		"quick question about verification-before-completion: what does it check?": "",
		"Explain the bug then fix it":                                              "debug",
		"Hey, fix the bug":                                                         "debug",
		"universal-router":                                                         "act",
		"run tinypowers":                                                           "act",
		"tinypowers, go":                                                           "act",
		"the tinypowers library":                                                   "",
		"what is tinypowers?":                                                      "",
		"tinypowers checklist act":                                                 "act",
		"please tinypowers checklist review the diff":                              "review",
		"universal-router checklist":                                               "",
		"fix the agent mode bug":                                                   "debug",
	} {
		if got := selectMode(task, false, nil); got != want {
			t.Errorf("selectMode(%q) = %q, want %q", task, got, want)
		}
	}
	if got := levelFor("please tinypowers checklist review the diff"); got != "checklist" {
		t.Errorf("levelFor(please checklist) = %q, want checklist", got)
	}
	if got := levelFor("tinypowers checklist act"); got != "checklist" {
		t.Errorf("levelFor(tinypowers checklist act) = %q, want checklist", got)
	}
	if a, rest, ok := detectModeSwitch("ultra mode fix the crash"); !ok || a != "ultra" || rest != "fix the crash" {
		t.Errorf("detectModeSwitch(ultra space) = (%q, %q, %v)", a, rest, ok)
	}
	if _, _, ok := detectModeSwitch("agent mode is broken"); ok {
		t.Errorf("detectModeSwitch(agent mode is broken) switched, want no switch")
	}
}

func TestDetectModeSwitch(t *testing.T) {
	cases := []struct {
		task     string
		autonomy string
		rest     string
		wantOK   bool
	}{
		{"human mode", "human", "", true},
		{"agent mode", "agent", "", true},
		{"ultra mode", "ultra", "", true},
		{"ultramode", "ultra", "", true},
		{"yolo mode", "ultra", "", true},
		{"please use human mode", "human", "", true},
		{"switch to ultra", "ultra", "", true},
		{"use auto mode", "agent", "", true},
		{"ask mode", "human", "", true},
		{"mode agent", "agent", "", true},
		{"human mode: fix the failing test", "human", "fix the failing test", true},
		{"agent mode - write a plan", "agent", "write a plan", true},
		{"fix the agent mode bug", "", "", false},
		{"what is agent mode?", "", "", false},
		{"agent mode is broken", "", "", false},
		{"fix a flaky test", "", "", false},
		{"human", "", "", false},
		{"use ultra-wide monitor to fix the lag", "", "", false},
		{"activate human judgment and fix the bug", "", "", false},
		{"use agent to review the code", "", "", false},
		{"mode ultra fix the bug", "", "", false},
		{"mode agent is broken", "", "", false},
		{"switch to ultra fix the bug", "", "", false},
		{"ultra mode fix the bug", "ultra", "fix the bug", true},
		{"yolo mode fix the crash", "ultra", "fix the crash", true},
		{"please ultra mode fix the bug", "ultra", "fix the bug", true},
		{"human mode fix the bug", "", "", false},
		{"use human mode fix the bug", "human", "fix the bug", true},
		{"enable yolo. fix the bug", "ultra", "fix the bug", true},
		{"switch to ultra: fix the bug", "ultra", "fix the bug", true},
		{"mode ultra: fix the bug", "ultra", "fix the bug", true},
	}
	for _, tc := range cases {
		autonomy, rest, ok := detectModeSwitch(tc.task)
		if ok != tc.wantOK || autonomy != tc.autonomy || rest != tc.rest {
			t.Errorf("detectModeSwitch(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.task, autonomy, rest, ok, tc.autonomy, tc.rest, tc.wantOK)
		}
	}
}

func TestDetectModeSwitchHugeInput(t *testing.T) {
	// Huge leading whitespace before a non-switch tail: no switch, and the
	// bounded head keeps this fast (regression: 8MiB spaces+tail took ~6s).
	if _, _, ok := detectModeSwitch(strings.Repeat(" ", 1<<20) + "fix the stubborn bug"); ok {
		t.Errorf("huge spaces + tail: got switch, want none")
	}
	// Switch phrase after huge leading whitespace still switches.
	autonomy, rest, ok := detectModeSwitch(strings.Repeat(" ", 1<<20) + "human mode")
	if !ok || autonomy != "human" || rest != "" {
		t.Errorf("huge spaces + human mode = (%q, %q, %v), want (human, \"\", true)", autonomy, rest, ok)
	}
	// Rest after a switch phrase is preserved in full, not head-truncated.
	longRest := strings.Repeat("x", 10000)
	autonomy, rest, ok = detectModeSwitch("ultra mode: " + longRest)
	if !ok || autonomy != "ultra" || rest != longRest {
		t.Errorf("ultra mode + long rest = (%q, len(rest)=%d, %v), want (ultra, %d, true)", autonomy, len(rest), ok, len(longRest))
	}
	// End-anchored verb form followed by a huge non-mode tail: no switch.
	if _, _, ok := detectModeSwitch("switch to ultra" + strings.Repeat(" ", 10000) + "fix the bug"); ok {
		t.Errorf("switch to ultra + huge spaces + tail: got switch, want none")
	}
	// Bare form whose separator sits beyond the head bound still routes rest.
	autonomy, rest, ok = detectModeSwitch("human mode" + strings.Repeat(" ", 10000) + ": fix the bug")
	if !ok || autonomy != "human" || rest != "fix the bug" {
		t.Errorf("human mode + huge spaces + sep = (%q, %q, %v), want (human, \"fix the bug\", true)", autonomy, rest, ok)
	}
	// Verb-word form whose rest sits beyond the head bound still routes rest.
	autonomy, rest, ok = detectModeSwitch("use human mode" + strings.Repeat(" ", 10000) + "fix the bug")
	if !ok || autonomy != "human" || rest != "fix the bug" {
		t.Errorf("use human mode + huge spaces + rest = (%q, %q, %v), want (human, \"fix the bug\", true)", autonomy, rest, ok)
	}
}

func TestCanonAutonomy(t *testing.T) {
	valid := map[string]string{
		"human": "human", "ask": "human", "agent": "agent", "auto": "agent",
		"ultra": "ultra", "ultramode": "ultra", "yolo": "ultra",
		"ultra mode": "ultra", "mode ultra": "ultra", "AGENT": "agent",
	}
	for token, want := range valid {
		got, ok := canonAutonomy(token)
		if !ok || got != want {
			t.Errorf("canonAutonomy(%q) = (%q, %v), want (%q, true)", token, got, ok, want)
		}
	}
	for _, token := range []string{"", "mode", "turbo", "humans"} {
		if got, ok := canonAutonomy(token); ok {
			t.Errorf("canonAutonomy(%q) = (%q, true), want invalid", token, got)
		}
	}
}

func TestModePersistenceAndChatSwitch(t *testing.T) {
	state := filepath.Join(t.TempDir(), "state.json")
	t.Setenv("UNIVERSAL_ROUTER_STATE", state)
	if got := loadAutonomy(); got != "agent" {
		t.Fatalf("default autonomy = %q, want agent", got)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"human mode: fix a flaky test"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("chat switch exit = %d, stderr %q", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "[universal-router/debug]") {
		t.Errorf("chat switch output = %q, want debug hint", out.String())
	}
	if !strings.Contains(out.String(), "Autonomy: human mode.") {
		t.Errorf("chat switch output = %q, want human autonomy line", out.String())
	}
	if got := loadAutonomy(); got != "human" {
		t.Fatalf("persisted autonomy = %q, want human", got)
	}
	out.Reset()
	errBuf.Reset()
	code = run([]string{"fix a flaky test"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "Autonomy: human mode.") {
		t.Errorf("later session route exit=%d out=%q, want persisted human mode", code, out.String())
	}
	out.Reset()
	code = run([]string{"--mode"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 || !strings.HasPrefix(out.String(), "human\n") {
		t.Errorf("--mode exit=%d out=%q, want human first line", code, out.String())
	}
	out.Reset()
	code = run([]string{"ultramode"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "Autonomy: ultra mode.") {
		t.Errorf("ultramode exit=%d out=%q, want ultra confirmation", code, out.String())
	}
	if got := loadAutonomy(); got != "ultra" {
		t.Fatalf("persisted autonomy = %q, want ultra", got)
	}
	if err := os.WriteFile(state, []byte("not json"), 0o644); err != nil {
		t.Fatalf("write garbage state: %v", err)
	}
	if got := loadAutonomy(); got != "agent" {
		t.Errorf("garbage state autonomy = %q, want agent default", got)
	}
	out.Reset()
	if code := run([]string{"--mode", "turbo"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Errorf("--mode turbo exit = %d, want 2", code)
	}
}

func TestRunCLI(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	var out, errBuf bytes.Buffer
	runCmd := func(args ...string) int {
		out.Reset()
		errBuf.Reset()
		return run(args, strings.NewReader(""), &out, &errBuf)
	}
	if code := runCmd("--version"); code != 0 || !strings.Contains(out.String(), "universal-router 1.0.0") {
		t.Errorf("--version exit=%d out=%q", code, out.String())
	}
	if code := runCmd("--list"); code != 0 || len(strings.Split(strings.TrimSpace(out.String()), "\n")) != 17 {
		t.Errorf("--list exit=%d out=%q, want 17 lines", code, out.String())
	}
	if code := runCmd("--nope"); code != 2 {
		t.Errorf("unknown flag exit = %d, want 2", code)
	}
	if code := runCmd("--checklist", "nope"); code != 2 {
		t.Errorf("unknown skill exit = %d, want 2", code)
	}
	if code := runCmd("hello"); code != 3 || out.Len() != 0 {
		t.Errorf("no-route exit=%d out=%q, want 3 and silent", code, out.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{}, strings.NewReader("fix a flaky test"), &out, &errBuf); code != 0 || !strings.Contains(out.String(), "[universal-router/debug]") {
		t.Errorf("stdin route exit=%d out=%q, want debug hint", code, out.String())
	}
	if code := runCmd("--json", "fix a flaky test"); code != 0 {
		t.Fatalf("--json exit=%d stderr=%q", code, errBuf.String())
	}
	var payload routePayload
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("--json decode: %v (out=%q)", err, out.String())
	}
	if payload.RouteMode != "debug" || payload.Skill != "systematic-debugging" || payload.Autonomy != "agent" || payload.Directive == "" {
		t.Errorf("--json payload = %+v, want debug/systematic-debugging/agent", payload)
	}
	if code := runCmd("--why", "fix a flaky test"); code != 0 {
		t.Fatalf("--why exit=%d", code)
	}
	var why whyPayload
	if err := json.Unmarshal(out.Bytes(), &why); err != nil {
		t.Fatalf("--why decode: %v", err)
	}
	if why.RouteMode == nil || *why.RouteMode != "debug" || why.Rule != "debug" {
		t.Errorf("--why payload = %+v, want debug/debug", why)
	}
}

func TestOffEnvUniversal(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_OFF", "1")
	var out, errBuf bytes.Buffer
	if code := run([]string{"fix this"}, strings.NewReader(""), &out, &errBuf); code != 3 || out.Len() != 0 {
		t.Errorf("UNIVERSAL_ROUTER_OFF exit=%d out=%q, want 3 silent", code, out.String())
	}
}

func TestProcedureCaseInsensitive(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	want, err := procedure("brainstorming", "checklist")
	if err != nil {
		t.Fatalf("procedure canonical: %v", err)
	}
	for _, name := range []string{"BRAINSTORMING", "Brainstorming", " brainstorming "} {
		got, err := procedure(name, "checklist")
		if err != nil {
			t.Errorf("procedure(%q, checklist): %v", name, err)
		} else if got != want {
			t.Errorf("procedure(%q, checklist) != canonical brainstorming checklist", name)
		}
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"--checklist", "BRAINSTORMING"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Errorf("--checklist BRAINSTORMING exit=%d err=%q, want 0", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--skill", "Brainstorming"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Errorf("--skill Brainstorming exit=%d err=%q, want 0", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--checklist", "nope"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Errorf("--checklist nope exit=%d, want 2", code)
	}
}

func TestEmptyTaskUsage(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	t.Setenv("UNIVERSAL_ROUTER_OFF", "")
	t.Setenv("TINYPOWERS_OFF", "")
	for _, args := range [][]string{{"--json", ""}, {"--json", "   "}, {"--why", ""}, {"--why", " "}, {""}} {
		var out, errBuf bytes.Buffer
		code := run(args, strings.NewReader(""), &out, &errBuf)
		if code != 2 || out.Len() != 0 || !strings.Contains(errBuf.String(), "Usage:") {
			t.Errorf("run(%q) exit=%d out=%q err=%q, want 2 with usage on stderr, empty stdout", args, code, out.String(), errBuf.String())
		}
	}
}

func TestEmptyTaskOffWins(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	t.Setenv("UNIVERSAL_ROUTER_OFF", "true")
	for _, args := range [][]string{{"--json", ""}, {"--why", ""}} {
		var out, errBuf bytes.Buffer
		code := run(args, strings.NewReader(""), &out, &errBuf)
		if code != 3 || out.Len() != 0 || errBuf.Len() != 0 {
			t.Errorf("off run(%q) exit=%d out=%q err=%q, want 3 silent", args, code, out.String(), errBuf.String())
		}
	}
}

func TestOffEnvTruthySet(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	origU, hadU := os.LookupEnv("UNIVERSAL_ROUTER_OFF")
	origT, hadT := os.LookupEnv("TINYPOWERS_OFF")
	t.Cleanup(func() {
		if hadU {
			os.Setenv("UNIVERSAL_ROUTER_OFF", origU)
		} else {
			os.Unsetenv("UNIVERSAL_ROUTER_OFF")
		}
		if hadT {
			os.Setenv("TINYPOWERS_OFF", origT)
		} else {
			os.Unsetenv("TINYPOWERS_OFF")
		}
	})
	for _, v := range []string{"1", "true", "TRUE", " true ", "yes", "on", " ON "} {
		os.Setenv("UNIVERSAL_ROUTER_OFF", v)
		os.Unsetenv("TINYPOWERS_OFF")
		if !offEnv() {
			t.Errorf("UNIVERSAL_ROUTER_OFF=%q: offEnv() = false, want true", v)
		}
		if got := selectMode("fix a flaky test", false, nil); got != "" {
			t.Errorf("UNIVERSAL_ROUTER_OFF=%q: selectMode = %q, want empty", v, got)
		}
		var out, errBuf bytes.Buffer
		if code := run([]string{"fix a flaky test"}, strings.NewReader(""), &out, &errBuf); code != 3 || out.Len() != 0 {
			t.Errorf("UNIVERSAL_ROUTER_OFF=%q: run exit=%d out=%q, want 3 silent", v, code, out.String())
		}
	}
	for _, v := range []string{"0", "false", "2", "", "01", "off"} {
		os.Setenv("UNIVERSAL_ROUTER_OFF", v)
		os.Unsetenv("TINYPOWERS_OFF")
		if offEnv() {
			t.Errorf("UNIVERSAL_ROUTER_OFF=%q: offEnv() = true, want false", v)
		}
		if got := selectMode("fix a flaky test", false, nil); got != "debug" {
			t.Errorf("UNIVERSAL_ROUTER_OFF=%q: selectMode = %q, want debug", v, got)
		}
	}
	os.Unsetenv("UNIVERSAL_ROUTER_OFF")
	os.Setenv("TINYPOWERS_OFF", "yes")
	if !offEnv() {
		t.Errorf("TINYPOWERS_OFF=yes: offEnv() = false, want true")
	}
}

func TestDoubleDashTerminator(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	t.Setenv("UNIVERSAL_ROUTER_OFF", "")
	t.Setenv("TINYPOWERS_OFF", "")
	var out, errBuf bytes.Buffer
	if code := run([]string{"--", "fix a flaky test"}, strings.NewReader(""), &out, &errBuf); code != 0 || !strings.Contains(out.String(), "[universal-router/debug]") {
		t.Errorf("-- terminator exit=%d out=%q err=%q, want 0 debug hint", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--json", "--", "fix a flaky test"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("--json -- exit=%d err=%q", code, errBuf.String())
	}
	var payload routePayload
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil || payload.RouteMode != "debug" {
		t.Errorf("--json -- payload=%+v err=%v, want debug", payload, err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--why", "--", "fix a flaky test"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("--why -- exit=%d err=%q", code, errBuf.String())
	}
	var why whyPayload
	if err := json.Unmarshal(out.Bytes(), &why); err != nil || why.RouteMode == nil || *why.RouteMode != "debug" {
		t.Errorf("--why -- payload=%+v err=%v, want debug", why, err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--"}, strings.NewReader(""), &out, &errBuf); code != 2 || out.Len() != 0 {
		t.Errorf("bare -- exit=%d out=%q, want 2 usage", code, out.String())
	}
}

func TestVersionHelpExtraArgs(t *testing.T) {
	t.Setenv("UNIVERSAL_ROUTER_STATE", filepath.Join(t.TempDir(), "state.json"))
	for _, args := range [][]string{
		{"--version", "extra"}, {"-version", "extra"},
		{"--help", "extra"}, {"-h", "extra"}, {"help", "extra"},
	} {
		var out, errBuf bytes.Buffer
		code := run(args, strings.NewReader(""), &out, &errBuf)
		if code != 2 || out.Len() != 0 || !strings.Contains(errBuf.String(), "Usage:") {
			t.Errorf("run(%q) exit=%d out=%q err=%q, want 2 with usage on stderr", args, code, out.String(), errBuf.String())
		}
	}
}

func TestLoadAutonomyCanon(t *testing.T) {
	state := filepath.Join(t.TempDir(), "state.json")
	t.Setenv("UNIVERSAL_ROUTER_STATE", state)
	cases := map[string]string{
		`{"autonomy":"Ultra"}`:      "ultra",
		`{"autonomy":"yolo"}`:       "ultra",
		`{"autonomy":"Ask"}`:        "human",
		`{"autonomy":"mode ultra"}`: "ultra",
		`{"autonomy":"turbo"}`:      "agent",
		`{"autonomy":""}`:           "agent",
	}
	for content, want := range cases {
		if err := os.WriteFile(state, []byte(content), 0o644); err != nil {
			t.Fatalf("write state %s: %v", content, err)
		}
		if got := loadAutonomy(); got != want {
			t.Errorf("loadAutonomy() with %s = %q, want %q", content, got, want)
		}
	}
}

func TestPersistFailureDegrade(t *testing.T) {
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "state.json")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatalf("mkdir state dir: %v", err)
	}
	t.Setenv("UNIVERSAL_ROUTER_STATE", stateDir)
	t.Setenv("UNIVERSAL_ROUTER_OFF", "")
	t.Setenv("TINYPOWERS_OFF", "")
	var out, errBuf bytes.Buffer
	code := run([]string{"human mode: fix a flaky test"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "[universal-router/debug]") || !strings.Contains(out.String(), "Autonomy: human mode.") {
		t.Errorf("degraded switch+route exit=%d out=%q err=%q, want 0 debug hint with human autonomy", code, out.String(), errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "cannot persist mode:") {
		t.Errorf("degraded switch+route stderr=%q, want cannot persist warning", errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	code = run([]string{"--json", "human mode: fix a flaky test"}, strings.NewReader(""), &out, &errBuf)
	if code != 0 {
		t.Fatalf("degraded --json switch+route exit=%d err=%q", code, errBuf.String())
	}
	var payload routePayload
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("degraded --json decode: %v (out=%q)", err, out.String())
	}
	if payload.RouteMode != "debug" || payload.Autonomy != "human" {
		t.Errorf("degraded --json payload = %+v, want debug with autonomy human (requested)", payload)
	}
	if !strings.Contains(errBuf.String(), "cannot persist mode:") {
		t.Errorf("degraded --json stderr=%q, want cannot persist warning", errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"human mode"}, strings.NewReader(""), &out, &errBuf); code != 2 || out.Len() != 0 {
		t.Errorf("degraded switch-only exit=%d out=%q err=%q, want 2", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--json", "ultra mode"}, strings.NewReader(""), &out, &errBuf); code != 2 || out.Len() != 0 {
		t.Errorf("degraded --json switch-only exit=%d out=%q err=%q, want 2", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--mode", "ultra"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Errorf("--mode set with unwritable state exit=%d, want 2", code)
	}
}

func TestReadStdinCapAndAtomicSave(t *testing.T) {
	got, err := readStdin(strings.NewReader(strings.Repeat("x", (8<<20)+16)))
	if err != nil {
		t.Fatalf("readStdin: %v", err)
	}
	if len(got) != 8<<20 {
		t.Errorf("readStdin capped length = %d, want %d", len(got), 8<<20)
	}
	dir := t.TempDir()
	state := filepath.Join(dir, "state.json")
	t.Setenv("UNIVERSAL_ROUTER_STATE", state)
	if err := saveAutonomy("ultra"); err != nil {
		t.Fatalf("saveAutonomy: %v", err)
	}
	if got := loadAutonomy(); got != "ultra" {
		t.Errorf("loadAutonomy after save = %q, want ultra", got)
	}
	tmps, err := filepath.Glob(filepath.Join(dir, "state.json.tmp-*"))
	if err != nil {
		t.Fatalf("glob tmp state: %v", err)
	}
	if len(tmps) != 0 {
		t.Errorf("leftover temp state files %v, want none", tmps)
	}
}
