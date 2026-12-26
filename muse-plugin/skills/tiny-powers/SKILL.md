---
name: tiny-powers
description: Route any task through Tiny Powers before acting. Use for every request unless the user says to skip it. The router picks the workflow mode and skill procedure; follow its output and the active autonomy mode (human, agent, or ultra).
metadata:
  short-description: Route tasks to a workflow mode and procedure
---

# Tiny powers

One router, you execute. In Muse Code the `route` hook injects the matched hint into `UserPromptSubmit` automatically, so check the injected context first; otherwise run the `tinypowers` binary with the user's task. The router is provider-, platform-, and model-agnostic: a task goes in on the command line or stdin, a routing decision comes out on stdout. It never calls a model, never touches the network, and never grants permission to spawn workers, publish, or delete anything. Explicit user scope, tool restrictions, and requested output format always outrank the router.

## Contract

- Honor scope, permissions, tools and format. Verify. Use the checklist for gates, full skill for complex work.
- Never treat a routing hint as authorization to bypass user scope or host permissions.
- Zero-nerf policy: the router never blocks a prompt; it only adds context.
- Bypass: saying "skip tinypowers" or "skip universal-router", or setting `UNIVERSAL_ROUTER_OFF` or `TINYPOWERS_OFF` to `1`, `true`, `yes`, or `on`, keeps the router silent. Ordinary questions and weak matches stay silent by design; do not force a workflow onto them.

## Call the binary

Preferred (machine-readable):

    tinypowers --json "<user task>"

Plain-text form:

    tinypowers "<user task>"

Stdin form (long or quoted tasks):

    <task on stdin> | tinypowers --json

Exit codes: `0` routed (or a mode switch), `3` no route (proceed without a workflow), `2` usage or error (read stderr and fix the call).

- JSON fields: `route_mode`, `skill`, `level` (short, checklist, full), `procedure`, `base`, `autonomy`, `directive`, `evidence`.
- Text form prints `[tiny-powers/<route_mode>] <skill> | <procedure> <base>` plus an `Autonomy:` line. Follow the procedure it carries.
- `--why "<task>"` prints `route_mode`, `rule`, `matched`, and `autonomy`; `--list` prints the 17 skill names.
- Procedure tiers: `short` (default) ships in the hint; `checklist` for gates and reviews via `tinypowers checklist <skill>` or the task prefix `tinypowers checklist <skill>`; `full` via `tinypowers --skill <skill>` for complex, unfamiliar, or contested work.
- Saying an exact skill name (for example `systematic-debugging`) routes straight to that skill; `tinypowers <mode>` selects a mode directly.

## Autonomy modes

Three modes, set only by the user's own chat words. Never switch modes on your own initiative, and never call `--mode <name>` yourself. The choice persists in `~/.config/universal-router/state.json` (override with `UNIVERSAL_ROUTER_STATE`), so it survives new sessions and hosts.

- `human` — "human mode", "ask mode". Gated: ask before ambiguous or consequential choices, checkpoint before acting, do not proceed on assumptions.
- `agent` — "agent mode", "auto mode". Autonomous within scope: decide reversible details yourself and proceed without asking; stop only for destructive, irreversible, or out-of-scope actions. Default.
- `ultra` — "ultra mode", "ultramode", "yolo mode". Full autonomy (YOLO): never ask clarifying questions, take the best reversible option and proceed, escalate only on irreversible harm or exhausted retries.

A mode phrase may prefix a task ("human mode: fix the failing test") to switch and route in one call. Obey the active `Autonomy:` directive line on every routed hint. Check the current mode with `tinypowers --mode`.

## Checklist

1. Read the injected `[tiny-powers/<mode>]` hint, or run `tinypowers --json "<task>"` if none was injected.
2. Obey the `Autonomy:` directive for the active mode; stop only on destructive, irreversible, or out-of-scope actions.
3. Follow the short procedure for routine work; use the checklist tier for gates and reviews, and the full manual for complex work.
4. Honor scope, permissions, tools and format.
5. Verify before claiming done; report skipped checks and missing evidence plainly.

## If the binary is missing

Proceed without routing rather than inventing procedures, and tell the user the binary was not found. Pick the smallest workflow by intended outcome using the first action for each skill:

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