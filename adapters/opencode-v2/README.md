# OpenCode V2 plugin

Install: `opencode plugin add "tiny-powers@git+https://github.com/nathwn12/tinypowers.git"` (or add that entry to `plugins` in `~/.config/opencode/opencode.jsonc`).

The root `package.json` exports `adapters/opencode-v2/index.js` as the git plugin entrypoint, so no npm install is needed.

The context hook sends the latest user text to `tinypowers --why` over stdin. It inserts only the selected skill's short procedure. Automatic routing never switches autonomy. The manual `tiny-powers` skill remains available. Rebuild older binaries with `go build -o tinypowers .` (Windows: `tinypowers.exe`) for the skill field.

Set `TINYPOWERS_BIN` or `TINYPOWERS_PATH` to a native executable. Otherwise the plugin checks the checkout and PATH, then starts a Go build in the background. Requests during that build pass through. Missing tools, invalid output, inputs over 65,536 characters and timeouts (750 ms) leave requests unchanged. Set `TINYPOWERS_OFF=1` or say “skip tinypowers” to skip automatic routing.

The cache keeps a digest and hint for each of up to 64 sessions for one minute. No task text is saved to disk.

## Smoke test

~~~sh
node --test adapters/opencode-v2/index.test.js
~~~

## See also

- [README Topics](../../README.md#topics) — install matrix and documentation index.
- [Skill contract](../../tiny-powers/SKILL.md) — routing contract, autonomy modes, bypass, fallback table.
- [Muse Code plugin](../muse.md) — native `muse-plugin/` package and marketplace install.
