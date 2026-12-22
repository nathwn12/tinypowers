# Tinypowers

A fork of [Superpowers 7.1.0](https://github.com/obra/superpowers) for agents that need a small prompt and access to the complete workflow. All 17 skills are here: the 15 upstream skills plus two new skills for bounded repair and performance measurement. Each skill starts with a short procedure. The detailed workflow, references, scripts, and templates stay on disk until needed.

## Try it

Run these commands from the checkout with Python 3.9 or newer.

~~~sh
python tinypowers.py --list
python tinypowers.py --why "could you add pagination?"
python tinypowers.py --checklist brainstorming
python tinypowers.py "fix a flaky test"
python tinypowers.py --skill systematic-debugging
~~~

The router reads the selected SKILL.md. Say the exact skill name to select it, use a mode such as 'tinypowers debug', or say 'skip tinypowers' to bypass automatic routing. Explicit user scope, tool restrictions and output format take priority. A workflow never grants permission to spawn workers, publish or delete anything.

Ordinary questions and weak matches stay quiet. For a compact gate review, say `tinypowers checklist brainstorming` or substitute another exact skill name. Muse, OpenCode v2 and Claude Code inject the checklist for this request only. The CLI exposes the same tiers via procedure(name, level="short" | "checklist" | "full"). The --why option reports the rule and a short excerpt locally. It does not log prompts or compute a statistical probability.

## Skill library

| Skill | Mode | First action |
|---|---|---|
| [diagnosing-superpowers](skills/diagnosing-superpowers/SKILL.md) | diagnose | Trace the first divergence between request and actions. |
| [brainstorming](skills/brainstorming/SKILL.md) | design | Identify the user outcome and constraints. |
| [subagent-driven-development](skills/subagent-driven-development/SKILL.md) | workers | Check delegation permission. |
| [receiving-code-review](skills/receiving-code-review/SKILL.md) | feedback | Reproduce each objection against the current implementation. |
| [finishing-a-development-branch](skills/finishing-a-development-branch/SKILL.md) | finish | Verify branch, base, diff and fresh suite results. |
| [bounded-repair](skills/bounded-repair/SKILL.md) | loop | Track the failing check, hypothesis and budget. |
| [dispatching-parallel-agents](skills/dispatching-parallel-agents/SKILL.md) | orchestrate | Check delegation permission and map dependencies. |
| [using-git-worktrees](skills/using-git-worktrees/SKILL.md) | isolate | Check repository, branch and dirty state. |
| [executing-plans](skills/executing-plans/SKILL.md) | execute | Check the plan against current files. |
| [writing-skills](skills/writing-skills/SKILL.md) | skill | Capture a missed trigger or bad response. |
| [requesting-code-review](skills/requesting-code-review/SKILL.md) | review | Inspect the actual change against requirements. |
| [systematic-debugging](skills/systematic-debugging/SKILL.md) | debug | Reproduce the failure. |
| [measuring-performance](skills/measuring-performance/SKILL.md) | speed | Measure a representative baseline, isolate the bottleneck and change one factor. |
| [writing-plans](skills/writing-plans/SKILL.md) | plan | Map requirements to acceptance checks. |
| [test-driven-development](skills/test-driven-development/SKILL.md) | build | Define observable behavior. |
| [verification-before-completion](skills/verification-before-completion/SKILL.md) | verify | Choose a check that would fail if the claim were false. |
| [using-superpowers](skills/using-superpowers/SKILL.md) | act | Route by intended outcome. |

The names using-superpowers and diagnosing-superpowers preserve compatibility with the fork. For a simple task use the short procedure. For an explicit skill request, unfamiliar task, conflicting evidence or repeated failure, read the complete matching skill. Cross-references point to sibling skills in this library.

## Install

### Champion

Use the [Champion integration](https://github.com/nathwn12/champion). It includes tinypowers.py and the skills directory. The mission planner and reviewer choose their own phase skills. The builder uses the task route. The harness owns tool calls, output contracts and verification.

### Muse

The staging script builds a native prompt hook when Go 1.22+ is installed. It uses the standard library, reads the same generated rules as OpenCode, and opens just the selected manual. No server is needed. Without Go, or with TINYPOWERS_PYTHON_ONLY=1 during staging, it installs the Python hook. The presence of preview-roots.txt selects the Python preview policy for prompt handling. Removing the file restores the compiled path.

Run python stage_muse.py to copy the plugin, hook and library to ~/.config/tinypowers. This updates existing staged files. Validate the printed directory with muse plugins validate. Install that directory with muse plugins install and --scope user. For existing installations run muse plugins update tinypowers. Review the hook, then run muse plugins approve tinypowers:hook:route. Verify with muse plugins inspect tinypowers. Expect 17 skills and one prompt hook. Start a fresh session after changing the manifest.

For development only, run `python stage_muse.py --dev ../tinypowers-dev` in a trusted checkout. Test its command locally before installation. Each prompt starts isolated Python against the live checkout, so router and procedure edits apply immediately. Any future change there can execute code under your account. Keep the regular staged installation for everyday use. Native catalog changes still need an update. After rule changes run `python export_routes.py` before building or publishing.

### OpenCode v2

Use the repository root as a directory plugin or copy adapters/opencode into the user plugins directory as tinypowers and copy skills into that plugin directory. Install only one copy. The adapter mirrors upstream's dual V1/V2 plugin structure: V2 registers all 17 manuals through skill.transform and routes the latest user message via session hooks; V1 registers the skills path via the config hook and routes via experimental.chat.messages.transform. Where upstream injects its bootstrap, Tinypowers injects the routed hint instead; child-session suppression and dedup follow upstream. Unmatched prompts skip session lookups and card reads. Cards reload when cards.json changes. Regenerate rules and cards with python export_routes.py when changing the router.

### Claude Code

Install through the dev marketplace in .claude-plugin/marketplace.json (marketplace `tinypowers-dev`, plugin `tinypowers`, source `./`):

~~~sh
claude plugin marketplace add <absolute-path-to-this-checkout>
claude plugin install tinypowers@tinypowers-dev --scope user
~~~

Restart the session so the new hooks load. The in-session equivalents are `/plugin marketplace add <path>` and `/plugin install tinypowers@tinypowers-dev`. The maintainer host has no `claude` binary, so this install path is taken from the marketplace manifest and the hooks are verified by contract (`python check_claude.py`); live Claude sessions remain unverified until run on a host with Claude Code. Confirm flag spelling with `claude plugin --help` on your version.

At session start, the SessionStart hook injects only the short Tinypowers section of using-superpowers; the full upstream workflow stays on disk in SKILL.md and is read when needed. The UserPromptSubmit hook in hooks.json routes each prompt through adapters/claude using the same generated routes and cards as the other native adapters, so regenerate them with `python export_routes.py` after router changes. A matched prompt gets the compact routed hint; unmatched prompts, questions and 'skip tinypowers' stay silent. `python check_claude.py` verifies this contract. The check is contract-tested and does not require a live claude binary.

### Codex

Codex is a first-party host on a skills-only basis, per upstream. The repo ships a local marketplace (`.agents/plugins/marketplace.json`, name `tinypowers-dev`):

~~~sh
codex plugin marketplace add <absolute-path-to-this-checkout>
codex plugin add tinypowers@tinypowers-dev
~~~

Verified with codex-cli 0.179 on the maintainer host (17 skills discovered; a live model turn needs `codex login`). Alternatively use the directory plugin with .codex-plugin/plugin.json or expose skills/ as a single tinypowers directory under ~/.codex/skills. Install only one copy. Like upstream, Codex runs no hook: the manifest declares empty hooks (`hooks: {}`) to suppress auto-discovery of the Claude SessionStart hook, and Codex surfaces all 17 skill descriptions natively, so you ask for the named skill or its Quick checklist (`python check_codex.py` verifies this wiring). Portal packages built by scripts/package-codex-plugin.sh omit hook declarations and stay skills-only. A Codex installation does not install a ChatGPT web integration.

### Other hosts

The inherited adapters, docs and test fixtures remain available. [Upstream instructions](docs/UPSTREAM.md) describe the original project and may refer to its packages. First-party hosts are the Champion integration, Muse, OpenCode v1/v2, Claude Code (hooks contract-verified; live session unverified on the maintainer host) and Codex (skills-only; discovery verified, live model turn needs codex login). The remaining inherited adapters and docs (Cursor, Gemini, Pi, Hermes and others) stay available but uncertified.

### Tinypowers and super-agency

Tinypowers decides the workflow how: which skill or procedure applies, delivered as a compact routed hint. Super-agency decides the specialist who: it prepares briefs and, when authorized, dispatches manager and leaf fleets.

- Tinypowers never grants spawn permission. Super-agency authorization and user scope govern delegation, and the combined fleet cap counts lead, managers and leaves against one budget.
- Both honor silent negatives: 'skip tinypowers' keeps Tinypowers silent and routing no orchestration, and 'no delegation' or 'do not spawn' means super-agency does not dispatch.
- On OpenCode, where both hints share one user message, each adapter excludes the other's hint parts before routing, so neither hint can flip the other's decision. Measured combined hint maximum in QA: 534 bytes.
- Explicit user scope, format and permissions outrank both.

## Source preview

Only enable for a project whose root source files may be sent to the model.
For Muse put one absolute workspace root per line in
~/.config/tinypowers/preview-roots.txt. Remove the entry to revert.
For other callers use context(task, root, trusted=True) after authorization.
For debug and review only, one named top-level source file up to 2048 bytes
can ride along with the prompt. File type, link, size and sensitive-pattern
filters are conservative heuristics. They cannot reliably detect every secret.
Never allowlist an untrusted project or a directory containing private data.

## Validation

Run python -m unittest test_routes, python check_muse.py, python check_opencode.py, python check_codex.py, python check_claude.py (verifies the Claude SessionStart short-only injection and UserPromptSubmit routing contract; contract-tested, no live claude binary required) and python check_lossless.py <upstream-dir> (verifies lossless skill content against the named upstream checkout) from this directory. The tests cover routing, native registration, bypasses, previews, and host parity. See [benchmarks](BENCHMARKS.md) for the measured scope.

Original work copyright Jesse Vincent, 2025. See [MIT license](LICENSE).
