# OpenCode V2 plugin

Install: `opencode plugin add "tiny-powers@git+https://github.com/nathwn12/tinypowers.git"` (or add that entry to `plugins` in `~/.config/opencode/opencode.jsonc`).

The root `package.json` exports `adapters/opencode-v2/index.js` as the git plugin entrypoint, so no npm install is needed. The shim's default export is `{ id: 'tiny-powers', setup(ctx) }`, with `setup` async. Each registration is attached with its rejection swallowed inside a try/catch, so a broken host never sees a throw; setup returns without waiting for the Registration promises to settle:

- `ctx.skill.transform(cb)` hands the callback an editor. The callback calls `editor.get('tiny-powers')`, checks `editor.list()`, and only then `editor.add(skill)` with `{ id, name, description, path, content }` read from `../../tiny-powers/SKILL.md`. Nothing host-owned is replaced or mutated.
- `ctx.session.hook('context', cb)` hands the callback a mutable request. When the binary resolves beside the repo root or on PATH, the shim reads the latest user task, pipes it to `tinypowers` on stdin, and pushes `{ type: 'text', text: hint }` onto `request.system` (guarded by `Array.isArray`). If no binary is present, `setup` builds it from Go source on first run when Go is available. Point `TINYPOWERS_BIN` or `TINYPOWERS_PATH` at a specific executable if needed.

Missing binary (and no Go toolchain), exit 3, `TINYPOWERS_OFF`/`UNIVERSAL_ROUTER_OFF`, or missing APIs make it a silent no-op.

## Smoke test

~~~sh
node --test adapters/opencode-v2/index.test.js
~~~

## See also

- [README Topics](../../README.md#topics) — install matrix and documentation index.
- [Skill contract](../../tiny-powers/SKILL.md) — routing contract, autonomy modes, bypass, fallback table.
- [Muse Code plugin](../muse.md) — native `muse-plugin/` package and marketplace install.
