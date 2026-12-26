# tinypowers

One binary, one skill. Any agent that can execute a tool can run it.

`tinypowers` routes a task to a workflow mode and skill procedure, then gets out of the way. It replaces the multi-adapter tinypowers layout (per-host plugins, hooks, and generated route cards) with a single dependency-free Go binary plus a single `tiny-powers` skill. The binary embeds all 17 skill manuals and serves procedures on demand. It is agnostic to provider, platform, and model: a task goes in on the command line or stdin, a routing decision comes out on stdout. No network, no model calls, no SDKs.

## Install

| Host | Install | What you get |
|---|---|---|
| OpenCode V2 | `opencode plugin add "tiny-powers@git+https://github.com/nathwn12/tinypowers.git"` (or add that entry to `plugins` in `~/.config/opencode/opencode.jsonc`) | No npm needed: the `tiny-powers` skill plus a session context hook (`ctx.session.hook('context', ...)`) via the root `package.json` git plugin entrypoint. Go builds the binary on first run if needed. |
| Muse Code | `muse plugins marketplace add tinypowers https://github.com/nathwn12/tinypowers.git`, `muse plugins install tiny-powers@tinypowers`, `muse plugins approve tiny-powers` | Native package in `muse-plugin/`: `tiny-powers` skill, `/tiny-powers-route` command, and `UserPromptSubmit` hook. |
| Generic agent | `go build -o tinypowers .` (Go 1.23+) and copy the `tiny-powers/` skill folder into your host's skills directory | Binary + `SKILL.md`. Put the binary on PATH or reference its absolute path in the skill; a pasted skill without the binary still works through its built-in fallback table. |

## Topics

- [Skill contract](tiny-powers/SKILL.md) — how agents call the binary, autonomy modes, procedure tiers, bypass, fallback table.
- [Muse Code plugin](adapters/muse.md) — native package, marketplace install, hook details.
- [OpenCode V2 plugin](adapters/opencode-v2/) — git plugin entrypoint, skill registration, context hook, smoke test.
- [17 embedded skill manuals](skills/) — procedures embedded in the binary at build time.
- [Muse catalog](marketplace.json) — marketplace entry and pinned `muse-plugin/` integrity digest.
- [Muse native package](muse-plugin/) — manifest, skill, command, and hook source.
- In this README: [Autonomy modes](#autonomy-modes), [State file](#state-file), [Building and testing](#building-and-testing).

## Quickstart

~~~sh
go build -o tinypowers .
./tinypowers --json "fix a flaky test"
~~~

Copy the `tiny-powers/` folder (the whole skill) into your agent's skills directory. On Windows the binary is `tinypowers.exe`. Building needs Go 1.23 or newer; Go module dependencies are standard library only.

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

Three modes, switched only by the user's chat words and persisted across sessions:

| Mode | Chat phrases | Behavior |
|---|---|---|
| `human` | "human mode", "ask mode" | Gated to the user: ask before ambiguous or consequential choices, checkpoint before acting. |
| `agent` | "agent mode", "auto mode" | Fully autonomous within the stated scope (the default): decide reversible details yourself, proceed without asking, stop only for destructive, irreversible, or out-of-scope actions. |
| `ultra` | "ultra mode", "ultramode", "yolo mode" | Full YOLO: never ask clarifying questions, take the best reversible option, escalate only on irreversible harm or exhausted retries. |

A mode phrase may prefix a task ("human mode: fix the failing test") to switch and route in one call. The binary stores the choice in a state file, resolved in this order: `UNIVERSAL_ROUTER_STATE` (exact file path; compatibility alias), else `$XDG_CONFIG_HOME/universal-router/state.json`, else `~/.config/universal-router/state.json`. Every new session on the machine reads the same file, so the mode survives hosts and restarts.

## Muse Code

Install the official native plugin from the git marketplace (the repo publishes `marketplace.json` with an integrity digest for `muse-plugin/`):

~~~sh
muse plugins marketplace add tinypowers https://github.com/nathwn12/tinypowers.git
muse plugins install tiny-powers@tinypowers
muse plugins approve tiny-powers
~~~

The plugin contributes a `tiny-powers` skill, a `/tiny-powers-route` command, and a `UserPromptSubmit` hook that injects the matched mode, skill procedure, and autonomy directive without blocking prompts. The old absolute-path staging flow is retired. Full details: [adapters/muse.md](adapters/muse.md).

## OpenCode V2

The root `package.json` exposes `adapters/opencode-v2/index.js` as the git plugin entrypoint, so the install in [Install](#install) needs no npm step. The shim's default export is `{ id: 'tiny-powers', setup(ctx) }`, with `setup` async. Each registration is attached with its rejection swallowed inside a try/catch, so a broken host never sees a throw; setup returns without waiting for the Registration promises to settle:

- `ctx.skill.transform(cb)` hands the callback an editor. The callback calls `editor.get('tiny-powers')`, checks `editor.list()`, and only then `editor.add(skill)` with `{ id, name, description, path, content }` read from `tiny-powers/SKILL.md`. Nothing host-owned is replaced or mutated.
- `ctx.session.hook('context', cb)` hands the callback a mutable request. When the binary resolves beside the repo root or on PATH, the shim reads the latest user task, pipes it to `tinypowers` on stdin, and pushes `{ type: 'text', text: hint }` onto `request.system` (guarded by `Array.isArray`). If no binary is present, `setup` builds it from Go source on first run when Go is available.

Missing binary (and no Go toolchain), exit 3, `TINYPOWERS_OFF`/`UNIVERSAL_ROUTER_OFF`, or missing APIs make it a silent no-op. Point your OpenCode V2 plugin config at the repo root or `adapters/opencode-v2`. Full details and smoke test: [adapters/opencode-v2/README.md](adapters/opencode-v2/README.md).

## Migrating from tinypowers 1.1.2

Named skills and their manual contents are unchanged (the same 17 manuals, embedded verbatim; rebuild the binary to pick up manual edits). What changed:

- The canonical artifact is the `tinypowers` binary (`tinypowers.exe` on Windows); the executable is no longer called `universal-router` and no alias binary is shipped. The canonical skill id and name are `tiny-powers` (in `tiny-powers/SKILL.md`), and the Go module is `tinypowers`. `universal-router` remains only as a compatibility alias for env vars and task prefixes.
- The hint prefix is `[tiny-powers/<mode>]` instead of `[universal-router/<mode>]`.
- All old per-host plugins, hooks, adapters, and generated cards are gone. Remove the old tinypowers plugin or skill copies from your host configuration, then install for your host as above. Host-specific code is the root `package.json` git entrypoint pointing at `adapters/opencode-v2/` and the native Muse Code package in `muse-plugin/`.
- `tinypowers checklist <skill>` is the canonical spelling; `universal-router checklist <skill>` still routes as a compatibility alias. `TINYPOWERS_OFF=1`, `UNIVERSAL_ROUTER_OFF=1`, and "skip tinypowers" stay honored.
- The Python module API (`route()`, `procedure()`, `select()`) is replaced by the CLI and `--json` output.
- The source-preview helper (`context()`) and the Champion-specific `champion_hint()` are dropped. Harnesses that used them should call `--json` and keep owning file access and execution themselves, passing the task on stdin.

## Building and testing

~~~sh
go build -o tinypowers .
go test ./...
~~~

Routing decisions are preserved from tinypowers.py: the Go tests port the Python intent cases, and a differential run against the Python router covers the recorded evidence corpus.

## State file

Autonomy state is one small JSON file: `{"autonomy": "agent", "updated_at": "..."}`. A missing or unreadable file falls back to `agent` instead of failing. Delete the file to reset.

## Go vs Blood: strobe verdict

A strobe 0.44.1 race (exp_876750, primary run.duration, --pairs auto) between this Go binary (base) and the Blood implementation (head) ended refused (exit code 4, verdict_kind refused, decided=false): strobe ended a descendant process at exit (RunIncomplete) before any timed pair completed, so pairs kept = 0 and launches = 0, and no run.duration or cpu.work medians exist for either side; a Go-vs-Go A/A check refused the same way, so the refusal is a harness/console-host teardown issue with these fast console executables, not a Go/Blood difference. Under the winner rule (Blood primary only if strobe decisively favors Blood; any other outcome keeps Go primary), Go stays primary at the repo root, and the losing Blood implementation is preserved under contenders/blood/.

## License

MIT. Universal Router is a refactor of tinypowers, itself a fork of Superpowers 7.1.0 by Jesse Vincent. See [LICENSE](LICENSE).

## Strobe retry with wrapped blocks

The single-spawn race above was refused (RunIncomplete, exit 4; the A/A sanity refused identically). Retry with each side wrapped in a 30-spawn loop decided the comparison: verdict_kind worse for Blood, decided=true, confidence 0.984375, n=8 pairs, block medians Go 363.6ms vs Blood 686.7ms per 30 spawns (run.duration; relative estimate 0.902, CI 0.784-0.982). Direct alternating timing agreed (Go median 11.431ms vs Blood 23.034ms per spawn). Blood is not faster on this host; Go stays primary. Race JSON retained as race2.json with the benchmark record.
