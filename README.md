# Tinypowers

A compact derivative of Jesse Vincent's MIT-licensed Superpowers v7.1.0 (522986d).
This branch replaces the upstream plugin collection with one Python 3.9+ module.
Use commit 522986d for upstream platforms and long-form reference skills.

Run `python tinypowers.py "fix failing tests"` or pipe a task on stdin.
Import `route(task)` in a prompt hook and append its nonempty result once.
Use `work=True` for assigned missions that need a fallback workflow.
The first matching mode wins. Override with `tinypowers review`, `debug`,
`speed`, `plan`, `build` or `verify` after the name. Say `skip tinypowers`
or set TINYPOWERS_OFF=1 to bypass. Only the first 8192 characters are matched.
Routing is heuristic. Guidance has no tool permissions and never executes task text.
Run `python -m unittest` to check routing.

## Integrations

- Champion 0.5 uses the existing authorized file payload. Copy tinypowers.py
  next to mission.py, then check and apply adapters/champion.patch with git apply
  from the harness root. The patch targets the local 0.5 tree. It leaves the
  model chain, JSON protocol, proof and retry policy to Champion.
- Muse uses a UserPromptSubmit hook. Run python stage_muse.py to stage the
  module and adapter in ~/.config/tinypowers (replaces those files).
  Run muse plugins validate on that directory, then muse plugins install
  with the directory and --scope user. Review the hook before running
  muse plugins approve tinypowers:hook:route. Use muse plugins disable
  tinypowers to pause it. Existing sessions may need a restart.
- For OpenCode v2 copy adapters/opencode into ~/.config/opencode/plugins/tinypowers.
  Restart the host. It selects a hint in JS from the latest user message
  without executing Python or reading project files. After rule changes run
  python export_routes.py and refresh that copy.

## Source preview

Only enable for a project whose root source files may be sent to the model.
For Muse put one absolute workspace root per line in
~/.config/tinypowers/preview-roots.txt. Remove the entry to revert.
For other callers use context(task, root, trusted=True) after authorization.
For debug and review only, one named top-level source file up to 2048 bytes
can ride along with the prompt. File type, link, size and sensitive-pattern
filters are conservative heuristics. They cannot reliably detect every secret.
Never allowlist an untrusted project or a directory containing private data.

## Scope

The compact routes include loop, orchestrate, feedback, finish, isolate, execute and skill.
They provide workflow guidance, not worktree automation, independent reviewers,
full upstream tutorials or enforcement. Hosts retain authority over checks,
permissions, model choice and delegation. Skip the router for exact workflows
that require original skills. Use git show 522986d:skills/NAME/SKILL.md for
the original text.

## Benchmarks

bench.py takes a clean upstream checkout at 522986d and a Bash executable.
Its timing includes fixed replay and a separate Python verification process.
Live scripts in benchmarks are Windows lab fixtures for this workspace layout.
Run from the directory containing outputs/tinypowers and work. They expect
Git Bash, Muse Ember 1.1 MAX and the baseline under ~/.codex/worktrees/tpbase/tinypowers.
Use fresh results directories or archive earlier JSONL first. The installed
fixtures require the Muse plugin and temporarily create the preview allowlist
for a disposable workspace. Avoid concurrent sessions. Earlier scripts represent
development iterations and were measured before installing the plugin.

For repeated failures, the loop route suggests a changed diagnosis and bounded
retries. The orchestrate route checks permission, dependencies, isolation
and combined proof. Hosts enforce budgets and execute any authorized work.
See [benchmark results and limits](BENCHMARKS.md).
