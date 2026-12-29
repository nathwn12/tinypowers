# Codex (generic adapter)

Codex has no tinypowers routing hook, and none is invented here. The generic
path only:

1. Build the Go binary and put it on `PATH`: `go build -o tinypowers .`
   (Windows: `tinypowers.exe`).
2. Copy the single skill into a Codex skills root, for example
   `.agents/skills/tiny-powers/SKILL.md` in the project, or
   `$HOME/.agents/skills/tiny-powers/SKILL.md` for the user profile.
3. The skill instructs the agent to run `tinypowers --json "<task>"` and
   follow the returned decision (see `protocol/PROTOCOL.md`). Exit `3`
   means no route: proceed without a workflow.

No Codex trust state, hook config, or MCP server is written by this repo.
A portable Codex `plugin.json` is deferred until a live host smoke proves
the current manifest shape and precedence.
