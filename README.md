<div align="center">

# tinypowers

**One binary, one skill — route matching tasks to a workflow mode and procedure.**

A fork of [obra/superpowers](https://github.com/obra/superpowers), tinypowers packages 17 manuals in a Go router with Muse Code and OpenCode V2 integrations. This fork has no published GitHub releases. Build from source or [install a host plugin](#install).

[![CI](https://github.com/nathwn12/tinypowers/actions/workflows/ci.yml/badge.svg)](https://github.com/nathwn12/tinypowers/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/github/license/nathwn12/tinypowers)](LICENSE)
[![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](go.mod)

[Quick Start](#quick-start) · [Install](#install) · [Modes](#autonomy-modes) · [Verify](#verify) · [Skill contract](tiny-powers/SKILL.md)

</div>

`tinypowers` routes a task to a workflow mode and skill procedure, then gets out of the way: one dependency-free Go binary plus a single `tiny-powers` skill. The binary embeds all 17 skill manuals and serves procedures on demand. It is agnostic to provider, platform, and model — a task goes in on the command line or stdin, a routing decision comes out on stdout. No network, no model calls, no SDKs.

| Problem | Outcome |
|---|---|
| Config drift across hosts (per-host plugins, hooks, generated route cards) | One binary + one skill, identical on every host |
| Wrong workflow mode for the task (debug a plan, plan a fix) | Router picks the mode, skill, and procedure tier for you |
| Prompt stuffing (paste all 17 manuals into context) | Manuals are embedded in the binary and served on demand (`--checklist`, `--skill`) |

## Quick Start

From the repository root with Go 1.23 or newer, run the following commands.

~~~sh
go build -o tinypowers .
./tinypowers --json "fix a flaky test"
~~~

Illustrative JSON excerpt from the routing rule, assuming routing is enabled: `{"route_mode":"debug","skill":"systematic-debugging"}`.

On Windows, build with `go build -o tinypowers.exe .`. Go module dependencies are standard library only. The built router runs offline — no network, no model calls. Copy the `tiny-powers/` folder (the whole skill) into your agent's skills directory.

## Install

| Host | Install | What you get |
|---|---|---|
| OpenCode V2 | `opencode plugin add "tiny-powers@git+https://github.com/nathwn12/tinypowers.git"` (or add that entry to `plugins` in `~/.config/opencode/opencode.jsonc`) | No npm needed: the `tiny-powers` skill plus a session context hook (`ctx.session.hook('context', ...)`) via the root `package.json` git plugin entrypoint. If needed, the plugin attempts a background build when Go is available. |
| Muse Code | `muse plugins marketplace add tinypowers https://github.com/nathwn12/tinypowers.git`, `muse plugins install tiny-powers@tinypowers`, `muse plugins approve tiny-powers` | Native package in `muse-plugin/`: `tiny-powers` skill, `/tiny-powers-route` command, and `UserPromptSubmit` hook. |
| Generic agent | `go build -o tinypowers .` (Go 1.23+) and copy the `tiny-powers/` skill folder into your host's skills directory | Binary + `SKILL.md`. Put the binary on PATH or reference its absolute path in the skill; a pasted skill without the binary still works through its built-in fallback table. |

Resources: [Skill contract](tiny-powers/SKILL.md) · [Muse Code plugin](adapters/muse.md) · [OpenCode V2 plugin](adapters/opencode-v2/) · [17 embedded skill manuals](skills/) · [Muse catalog](marketplace.json) · [Muse native package](muse-plugin/)

## How agents use it

| Call | Result |
|---|---|
| `tinypowers --json "<task>"` | JSON decision: `route_mode`, `skill`, `level`, `procedure`, `base`, `autonomy`, `directive`, `evidence` |
| `tinypowers "<task>"` | Text hint: `[tiny-powers/<mode>] <skill> \| <procedure> <base>` plus an `Autonomy:` line |
| `tinypowers --why "<task>"` | JSON evidence only: matched rule, matched text, current autonomy |
| `tinypowers --list` | The 17 skill names |
| `tinypowers --checklist <skill>` | Quick checklist for one skill |
| `tinypowers --skill <skill>` | Full manual for one skill |
| `tinypowers --mode` / `--mode <mode>` | Show or set the autonomy mode |

Tasks may also arrive on stdin when no argument is given (capped at 8 MiB). Exit codes: `0` routed or switched, `2` usage or I/O error, `3` no route (silent: proceed without a workflow). Saying "skip tinypowers" or setting `TINYPOWERS_OFF=1` forces silence.

Procedure tiers: `short` ships in the hint for routine work, `checklist` serves gates and reviews, `full` prints the complete manual for complex work. Saying an exact skill name routes straight to it; `tinypowers debug` selects a mode directly; `tinypowers checklist <skill>` selects the checklist tier. The router never grants permission to spawn workers, publish, or delete anything. Explicit user scope, tool restrictions, and output format always outrank it.

**Compatibility aliases** (legacy `universal-router` naming): `UNIVERSAL_ROUTER_OFF=1`, `UNIVERSAL_ROUTER_STATE` (state path), "skip universal-router", and task prefixes `universal-router debug` / `universal-router checklist <skill>` still work. The canonical skill id, name, and hint prefix are `tiny-powers`.

## Autonomy modes

Switch autonomy by chat phrase or with `tinypowers --mode <mode>`.

| Mode | Chat phrases | Behavior |
|---|---|---|
| `human` | "human mode", "ask mode" | Gated to the user: ask before ambiguous or consequential choices, checkpoint before acting. |
| `agent` | "agent mode", "auto mode" | Fully autonomous within the stated scope (the default): decide reversible details yourself, proceed without asking, stop only for destructive, irreversible, or out-of-scope actions. |
| `ultra` | "ultra mode", "ultramode", "yolo mode" | Full YOLO: never ask clarifying questions, take the best reversible option, escalate only on irreversible harm or exhausted retries. |

A mode phrase may prefix a task ("human mode: fix the failing test") to switch and route in one call.

### State file

The binary stores the choice in a state file, resolved in this order: `UNIVERSAL_ROUTER_STATE` (exact file path; compatibility alias), else `$XDG_CONFIG_HOME/universal-router/state.json`, else `~/.config/universal-router/state.json`. Sessions share the saved mode when they resolve the same file.

Autonomy state is one small JSON file: `{"autonomy": "agent", "updated_at": "..."}`. A missing or unreadable file falls back to `agent` instead of failing. Delete the file to reset.

## Muse Code

Install the official native plugin from the git marketplace (the repo publishes `marketplace.json` with an integrity digest for `muse-plugin/`):

~~~sh
muse plugins marketplace add tinypowers https://github.com/nathwn12/tinypowers.git
muse plugins install tiny-powers@tinypowers
muse plugins approve tiny-powers
~~~

Already installed? Refresh the marketplace snapshot from GitHub, update the plugin, and validate the local plugin from the repository root (no npm step):

~~~sh
muse plugins marketplace update <marketplace-name>
muse plugins update tiny-powers
muse plugins validate muse-plugin --json
~~~

The plugin contributes a `tiny-powers` skill, a `/tiny-powers-route` command, and a `UserPromptSubmit` hook that injects the matched mode, skill procedure, and autonomy directive without blocking prompts. Full details: [adapters/muse.md](adapters/muse.md).

## OpenCode V2

The root `package.json` exposes `adapters/opencode-v2/index.js` as the git plugin entrypoint, so the install in [Install](#install) needs no npm step. The shim's default export is `{ id: 'tiny-powers', setup(ctx) }`, with `setup` async. Setup awaits both registrations in parallel. Each helper catches registration errors.

- `ctx.skill.transform(cb)` hands the callback an editor. The callback calls `editor.get('tiny-powers')`, checks `editor.list()`, and only then `editor.add(skill)` with `{ id, name, description, path, content }` read from `tiny-powers/SKILL.md`. Nothing host-owned is replaced or mutated.
- `ctx.session.hook('context', cb)` hands the callback a mutable request. When the binary resolves beside the repo root or on PATH, the shim reads the latest user task, pipes it to `tinypowers` on stdin, and pushes `{ type: 'text', text: hint }` onto `request.system` (guarded by `Array.isArray`). If no binary is present, `setup` builds it from Go source on first run when Go is available.

Missing binary (and no Go toolchain), exit 3, `TINYPOWERS_OFF`/`UNIVERSAL_ROUTER_OFF`, or missing APIs suppress routing hints. Point your OpenCode V2 plugin config at the repo root or `adapters/opencode-v2`. Full details and smoke test: [adapters/opencode-v2/README.md](adapters/opencode-v2/README.md).

## Verify

~~~sh
go build -o tinypowers .
go test ./...
~~~

The Go tests cover routing behavior. CI also tests both host adapters and checks generated rules.

## Migrating from tinypowers 1.1.2

Named skills and their manual contents are unchanged (the same 17 manuals, embedded verbatim; rebuild the binary to pick up manual edits).

- Remove old tinypowers plugin or skill copies from your host configuration, then install for your host as above.
- The canonical artifact is the `tinypowers` binary (`tinypowers.exe` on Windows) — no alias binary; canonical skill id and name are `tiny-powers`, Go module is `tinypowers`, hint prefix is `[tiny-powers/<mode>]`.
- `tinypowers checklist <skill>` is canonical; `universal-router checklist <skill>` still routes as a compatibility alias, along with `TINYPOWERS_OFF=1`, `UNIVERSAL_ROUTER_OFF=1`, and "skip tinypowers".
- The Python module API (`route()`, `procedure()`, `select()`) is replaced by the CLI and `--json` output; harnesses should call `--json`, keep owning file access and execution themselves, and pass the task on stdin.

## Benchmarks

A historical comparison reported median times of 363.6 ms for Go and 686.7 ms for Blood per 30 launches across eight paired blocks. The [Blood implementation](contenders/blood/) remains available. This checkout lacks the original timing harness and raw results.

## License

MIT — see [LICENSE](LICENSE). tinypowers is a fork of Superpowers 7.1.0 by Jesse Vincent.