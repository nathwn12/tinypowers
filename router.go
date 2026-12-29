package main

import (
	"embed"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed skills
var skillsFS embed.FS

// baseDirective is appended to every routed hint. Verbatim from tinypowers.py BASE.
const baseDirective = "Honor scope, permissions, tools and format. Verify. Use the checklist for gates, full skill for complex work."

type rule struct {
	mode    string
	pattern string
	skill   string
}

// rules is ordered exactly like the RULES dict in tinypowers.py. Order matters:
// intents are built from this order, and the first matching intent wins.
var rules = []rule{
	{"diagnose", `diagnose (?:tinypowers|superpowers)|missed skill|skill routing|session went wrong`, "diagnosing-superpowers"},
	{"design", `brainstorm\w*|design|explore options|ideate`, "brainstorming"},
	{"workers", `subagent.driven|implement with agents|agent.driven development`, "subagent-driven-development"},
	{"feedback", `review feedback|review comments?|address (?:the )?review|respond to review`, "receiving-code-review"},
	{"finish", `finish (?:the )?branch|merge (?:the )?branch|open (?:a )?pr|pull request creation|prepare (?:a )?release`, "finishing-a-development-branch"},
	{"loop", `retry loop|repair loop|iterate until|repeat until|keep trying|same failure|failed twice|stuck in a loop|repeated failures?`, "bounded-repair"},
	{"orchestrate", `orchestrat\w*|delegat(?:e|ion|ing)|coordinate workers?|multi[- ]agent|parallelize|fan.out|parallel agents?|dispatch agents?`, "dispatching-parallel-agents"},
	{"isolate", `worktrees?`, "using-git-worktrees"},
	{"execute", `execute (?:the |this )?plan|implement (?:the |this )?plan|carry out (?:the )?plan`, "executing-plans"},
	{"skill", `(?:write|add|create|edit|test|improve) (?:a |the )?skill|skill routing|diagnose tinypowers`, "writing-skills"},
	{"review", `review|audit|critique|inspect|read-only`, "requesting-code-review"},
	{"debug", `fix|debug|bug|fails?|failed|failing|broken|crash\w*|regression|error\w*|flaky|repair|troubleshoot`, "systematic-debugging"},
	{"speed", `optim\w*|slow\w*|latency|performance|faster|benchmark\w*`, "measuring-performance"},
	{"plan", `plan|architect\w*|specification`, "writing-plans"},
	{"build", `tdd|test.driven|(?:add|build|implement|create|change|update|edit|write|refactor|migrate|integrate|develop|replace|remove|rename|ship|make|install|configure|rebuild|test)\s+[\w./-]+`, "test-driven-development"},
	{"verify", `(?:verify|validate|confirm|prove|check)\s+[\w./-]+`, "verification-before-completion"},
	{"act", `^\s*(?:please )?(?:(?:use|invoke|activate|run) )?(?:tinypowers|universal-router)(?:\s*,\s*go)?[.!]?\s*$`, "using-superpowers"},
}

var (
	byName     = map[string]string{} // skill name -> route mode
	ruleByMode = map[string]rule{}
)

func word(fragment string) string { return `\b(?:` + fragment + `)\b` }

// negatedPattern mirrors NEGATED in tinypowers.py: a restriction list that
// ends in a delegation word. Restriction lists with no delegation word do
// not match, so a later positive directive survives.
const negatedPattern = `\b(?:no|without|never|avoid|do not|don't|don't use|do not use|don't spawn|do not spawn)\s+(?:(?:any|other)\s+)?(?:(?:tools?|shell|files?|(?:file\s+)?(?:changes?|edits?|writes?))(?:\s*,\s*(?:(?:or|and)\s+)?|\s+(?:or|and)\s+)){0,6}(?:delegat\w*|sub-?agents?|parallel agents?|orchestrat\w*)\b`

var filterRe = regexp.MustCompile(`(?i)` + negatedPattern)

type intent struct {
	key string
	re  *regexp.Regexp
}

var (
	intents          []intent
	actionRe         *regexp.Regexp
	offRe            *regexp.Regexp
	offPatternSrc    string
	actionPatternSrc string
)

func init() {
	for _, r := range rules {
		byName[r.skill] = r.mode
		ruleByMode[r.mode] = r
	}
	compileIntents()
}

// compileIntents builds the ordered intent list exactly like INTENTS in
// tinypowers.py: guards and specific forms first, broad rule keywords last.
func compileIntents() {
	modes := make([]string, len(rules))
	skillNames := make([]string, 0, len(rules))
	for i, r := range rules {
		modes[i] = r.mode
		skillNames = append(skillNames, r.skill)
	}
	add := func(key, pattern string) {
		intents = append(intents, intent{key, regexp.MustCompile(`(?i)` + pattern)})
	}
	offPattern := word(`(?:skip|disable|no|without) (?:tinypowers|universal-router)`)
	offPatternSrc = offPattern
	offRe = regexp.MustCompile(`(?i)` + offPattern)
	add("off", offPattern)
	add("review", `^\s*(?:please )?(?:review|audit|inspect) [^\n]{1,180}[.:!?]\s*\n`)
	add("verify", `^\s*(?:please )?(?:verify|validate|confirm) [^\n]{1,180}[.:!?]\s*\n`)
	add("debug", `^\s*(?:please )?(?:fix|debug|reproduce|troubleshoot) [^\n]{1,180}[.:!?]\s*\n`)
	add("plan", `^\s*(?:please )?(?:write|draft|create) (?:an? |the )?(?:implementation )?plan\b[^\n]{0,170}[.:!?]\s*\n`)
	add("build", `^\s*(?:please )?(?:implement|build|add) (?:the |this |a |an )?(?:requested |following |new )?(?:behavior|feature|function|class|api|endpoint|change|support)\b[^\n]{0,160}[.:!?]\s*\n`)
	add("explicit", `^\s*(?:please\s+)?(?:(?:use|invoke|activate)\s+)?(?:tinypowers|universal-router)\s+(?:checklist\s+)?(?:`+strings.Join(modes, "|")+`)\b`)
	add("none", `^\s*(?:please\s+)?(?:translate|rephrase|paraphrase|proofread|thanks?|thank you|summari[sz]e)\b`)
	add("none", `^\s*(?:please )?(?:write|compose|draft|make|create|give me)\b.{0,64}\b(?:poem|greeting|birthday card|song|recipe|book review|movie review|haiku|short story|cover letter)\b`)
	add("none", `^\s*(?:please\s+)?(?:add|sum|subtract|multiply|divide)\s+(?:[-+]?\d+(?:\.\d+)?\s*(?:[+*/-]|(?:to|and|from|by)\s+[-+]?\d)|[\w-]+\s+(?:to|and|from)\s+(?:one|two|three|four|five|six|seven|eight|nine|ten)\b)`)
	add("question", `^\s*(?:(?:hey|hi|hello|quick\s+q|quick\s+question|tell\s+me)\b[^?\n]{0,64}?\s*)?(?:(?:can|could|would) you\s+)?(?:what(?:\s+(?:is|are|does|would))?|explain|define|why (?:is|does)|how (?:do i|does|can i|would|could|can we)|(?:is|would|could|might) there (?:be )?(?:any |a )?way|(?:are )?you aware|do you (?:have|know|support|use)|can (?:i|we)|is it possible|could we)\b`)
	add("named", word(strings.Join(skillNames, "|")))
	add("none", `^\s*(?:please )?(?:make|check|add|write|update|change|create|code|feature|test|tests|testing|edit|build)[.!?]*\s*$`)
	add("review", `^\s*(?:please )?(?:recon|investigate|look into|check (?:the )?(?:source|codebase))\b`)
	add("act", ruleByMode["act"].pattern)
	add("execute", word(`(?:execute|implement|follow|carry out|run|apply) (?:the |this |our )?(?:existing |approved |saved )?plan|plan (?:document|file).{0,160}(?:execute\w*|implement\w*)`))
	add("orchestrate", word(`(?:unrelated|independent|separate) (?:issues|investigations|failures|tasks|problems|bugs|workstreams)|(?:split|distribute).{0,80}(?:workers|agents)`))
	add("plan", word(`(?:multiple|several|many) (?:steps|stages|phases)|multi[- ]step|implementation plan|write (?:a |the )?plan`))
	add("verify", `^\s*(?:please\s+)?(?:confirm|verify|validate|check whether|prove)\b`)
	add("speed", word(`speed up|(?:reduce|cut|lower|measure|profile|compare|trim).{0,40}(?:token (?:costs?|usage|count|budget)|tokens|cpu usage|prompt size|inference cost)`))
	add("speed", word(`(?:reduce|improve|optimi[sz]e|measure|profile).{0,48}(?:latency|performance|throughput|memory|startup|runtime)`))
	for _, r := range rules {
		if r.mode == "act" || r.mode == "build" || r.mode == "verify" {
			continue
		}
		add(r.mode, word(r.pattern))
	}
	add("verify", word(ruleByMode["verify"].pattern))
	add("build", word(ruleByMode["build"].pattern))
	actionPatternSrc = word(`(?:and|then|please) (?:then )?(?:fix|implement|add|build|change|update|write|verify|debug|use|review)`)
	actionRe = regexp.MustCompile(`(?i)` + actionPatternSrc)
}

type evidence struct {
	Rule       string   `json:"rule"`
	Matched    string   `json:"matched"`
	Negated    []string `json:"negated"`
	Suppressed []string `json:"suppressed"`
}

func offEnv() bool {
	return truthyEnv("UNIVERSAL_ROUTER_OFF") || truthyEnv("TINYPOWERS_OFF")
}

func truthyEnv(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func runeLen(s string) int { return utf8.RuneCountInString(s) }

// selectMode mirrors select() in tinypowers.py. It returns "" for no route.
func selectMode(task string, work bool, ev *evidence) string {
	if ev != nil {
		ev.Negated = []string{}
		ev.Suppressed = []string{}
	}
	record := func(rule, hit string) {
		if ev != nil {
			ev.Rule = rule
			ev.Matched = truncateRunes(hit, 100)
		}
	}
	if offEnv() || strings.TrimSpace(task) == "" {
		record("disabled-or-empty", "")
		return ""
	}
	if runeLen(task) > 8192 && offRe.MatchString(task) {
		record("off", "")
		return ""
	}
	// Strip sibling-plugin hint lines so routing never sees another
	// adapter's text. Parity with tinypowers.py.
	var kept []string
	for _, ln := range strings.Split(task, "\n") {
		if !strings.HasPrefix(ln, "[Super Agency / auto]") {
			kept = append(kept, ln)
		}
	}
	task = strings.Join(kept, "\n")
	worker := false
	if idx := strings.Index(task, "\n"); idx >= 0 {
		header := task[:idx]
		if strings.HasPrefix(header, "You are a single Muse worker managed by ") &&
			strings.HasSuffix(strings.TrimRightFunc(header, unicode.IsSpace), "Report evidence and limitations.") {
			worker = true
			task = task[idx+1:]
		}
	}
	lowered := strings.ToLower(truncateRunes(task, 8192))
	q := filterRe.ReplaceAllString(lowered, " ")
	if ev != nil {
		for _, hit := range filterRe.FindAllString(lowered, 4) {
			ev.Negated = append(ev.Negated, truncateRunes(hit, 100))
		}
	}
	for _, it := range intents {
		loc := it.re.FindStringIndex(q)
		if loc == nil {
			continue
		}
		match := q[loc[0]:loc[1]]
		if (it.key == "orchestrate" || it.key == "workers") && (worker || filterRe.MatchString(task)) {
			if ev != nil {
				ev.Suppressed = append(ev.Suppressed, it.key)
			}
			continue
		}
		record(it.key, match)
		switch it.key {
		case "off", "none":
			return ""
		case "question":
			if actionRe.MatchString(q) {
				continue
			}
			return ""
		case "named":
			return byName[match]
		case "explicit":
			fields := strings.Fields(match)
			return fields[len(fields)-1]
		}
		return it.key
	}
	if work {
		record("work-default", "")
		return "act"
	}
	record("no-match", "")
	return ""
}

// procedure returns one tier of a skill manual: "short", "checklist", or
// "full". Tier extraction mirrors procedure() in tinypowers.py exactly,
// including the 2048-rune read limit for the short and checklist tiers.
func procedure(name, level string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	if _, ok := byName[key]; !ok {
		return "", fmt.Errorf("unknown skill %q", name)
	}
	data, err := skillsFS.ReadFile("skills/" + key + "/SKILL.md")
	if err != nil {
		return "", err
	}
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	switch level {
	case "full":
		return content, nil
	case "short":
		return tier(content, "## Tinypowers\n\n")
	case "checklist":
		return tier(content, "## Quick checklist\n\n")
	}
	return "", fmt.Errorf("unknown procedure level %q", level)
}

func tier(content, marker string) (string, error) {
	head := truncateRunes(content, 2048)
	parts := strings.SplitN(head, marker, 2)
	if len(parts) < 2 {
		return "", fmt.Errorf("procedure marker %q not found", marker)
	}
	return strings.SplitN(parts[1], "\n\n", 2)[0], nil
}

func levelFor(task string) string {
	lower := strings.ToLower(strings.TrimSpace(task))
	lower = strings.TrimSpace(strings.TrimPrefix(lower, "please "))
	if strings.HasPrefix(lower, "tinypowers checklist ") || strings.HasPrefix(lower, "universal-router checklist ") {
		return "checklist"
	}
	return "short"
}

// routeText mirrors route() in tinypowers.py with the tiny-powers prefix.
func routeText(task string, work bool, ev *evidence) (hint, mode string, err error) {
	mode = selectMode(task, work, ev)
	if mode == "" {
		return "", "", nil
	}
	r := ruleByMode[mode]
	proc, err := procedure(r.skill, levelFor(task))
	if err != nil {
		return "", mode, err
	}
	return fmt.Sprintf("[tiny-powers/%s] %s | %s %s", mode, r.skill, proc, baseDirective), mode, nil
}
