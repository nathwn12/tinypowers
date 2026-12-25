---
name: universal-router
description: Route any task through the universal-router binary before acting. Use for every request unless the user says to skip it. The binary picks the workflow mode and skill procedure; follow its output and the active autonomy mode (human, agent, or ultra).
---

# Universal router

One binary routes; you execute. Run the binary with the user's task, then follow what it returns. The binary is provider-, platform-, and model-agnostic: it reads a task from its arguments or stdin and writes only to stdout. It never calls a model, never touches the network, and never grants permission to spawn workers, publish, or delete anything. User scope, tool restrictions, and requested output format always outrank the router.

## Call it

Preferred (machine-readable):

    universal-router --json "<user task>"

Plain-text form:

    universal-router "<user task>"

Stdin form (when the task is long or quoted):

    <task on stdin> | universal-router --json

Exit codes: 0 means routed (or a mode switch, below). 3 means no route: proceed normally without a workflow. 2 means usage or error: read stderr and fix the call.

- JSON fields: `route_mode` (debug, build, plan, review, verify, and others), `skill`, `level` (short, checklist, full), `procedure` (the steps to follow), `base` (standing laws), `autonomy` and `directive` (current mode, below), and `evidence` (the rule that matched).
- Text form prints `[universal-router/<route_mode>] <skill> | <procedure> <base>` plus an `Autonomy:` line. Follow the procedure it carries.

To inspect without acting: `--why "<task>"` prints `route_mode` (null if none), `rule`, `matched`, and `autonomy` as JSON and exits 0 (usage errors exit 2). `--list` prints the 17 skill names. A task starting with `-` can be passed after `--`.

## Autonomy modes

Three modes, set only by the user's own chat words. Never switch modes on your own initiative, and never call `--mode <name>` yourself. The choice persists in `~/.config/universal-router/state.json` (override with `UNIVERSAL_ROUTER_STATE`), so it survives new sessions and hosts on this machine.

- human — phrases "human mode", "ask mode". Gated to the user: ask before ambiguous or consequential choices, checkpoint before acting, and never proceed on assumptions.
- agent — phrases "agent mode", "auto mode". Fully autonomous within the stated scope: decide reversible details yourself and proceed without asking; stop only for destructive, irreversible, or out-of-scope actions. This is the default.
- ultra — phrases "ultra mode", "ultramode", "yolo mode". Full YOLO: never ask clarifying questions, take the best reversible option and proceed, and escalate only on irreversible harm or exhausted retries.

A mode phrase may prefix a task: "human mode: fix the failing test" switches mode and routes the rest. The binary prints the active mode on every routed hint; obey its directive line. Check the current mode anytime with `universal-router --mode`.

## Procedure tiers

- short (default): the compact procedure in the routed hint. Enough for routine work.
- checklist: for gates and reviews. `universal-router --checklist <skill>` prints it, and the task prefix `universal-router checklist <skill>` selects it.
- full: `universal-router --skill <skill>` prints the complete manual. Read it for complex, unfamiliar, or contested work.

Saying an exact skill name (for example "systematic-debugging") routes straight to that skill. Saying `universal-router` plus a mode word (for example "universal-router debug") routes to that mode.

## Bypass

Saying "skip universal-router" or "skip tinypowers", or setting `UNIVERSAL_ROUTER_OFF` (or `TINYPOWERS_OFF`) to `1`, `true`, `yes`, or `on`, makes the binary stay silent (exit 3). Proceed without a workflow. Ordinary questions and weak matches stay silent by design; do not force a workflow onto them.

## If the binary is missing

Proceed without routing rather than inventing procedures, and tell the user the binary was not found. As a minimum fallback, pick the smallest workflow by intended outcome using the first action for each skill:

| Skill | First action |
|---|---|
| diagnosing-superpowers | Trace the first divergence between request and actions. |
| brainstorming | Identify the user outcome and constraints. |
| subagent-driven-development | Check delegation permission. |
| receiving-code-review | Reproduce each objection against the current implementation. |
| finishing-a-development-branch | Verify branch, base, diff and fresh suite results. |
| bounded-repair | Track the failing check, hypothesis and budget. |
| dispatching-parallel-agents | Check delegation permission and map dependencies. |
| using-git-worktrees | Check repository, branch and dirty state. |
| executing-plans | Check the plan against current files. |
| writing-skills | Capture a missed trigger or bad response. |
| requesting-code-review | Inspect the actual change against requirements. |
| systematic-debugging | Reproduce the failure. |
| measuring-performance | Measure a representative baseline, isolate the bottleneck and change one factor. |
| writing-plans | Map requirements to acceptance checks. |
| test-driven-development | Define observable behavior. |
| verification-before-completion | Choose a check that would fail if the claim were false. |
| using-superpowers | Route by intended outcome. |

Explicit user scope, permissions, and output format always take priority over everything above. Verify before claiming done.
