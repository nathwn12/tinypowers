# Muse Code plugin

Install: `muse plugins marketplace add tinypowers https://github.com/nathwn12/tinypowers.git` && `muse plugins install tiny-powers@tinypowers` && `muse plugins approve tiny-powers`.

Tiny Powers ships an official native Muse Code plugin at `muse-plugin/`. The manifest lives at `muse-plugin/.muse-plugin/plugin.json` and declares one skill (`tiny-powers`), one command (`tiny-powers-route`, backed by `commands/tiny-powers.md`), and one `UserPromptSubmit` hook (`route`). The hook is a thin local Node ESM adapter with no hardcoded paths and no shell: it first asks the `tinypowers` binary for one protocol v1 decision (`--json`, see `protocol/PROTOCOL.md`), validates it, and injects `[tiny-powers/<mode>] <skill> | <procedure> ...` plus the active `Autonomy:` line via camelCase `additionalContext`. Only when the binary is absent or its output is invalid does it fall back to the generated static table (`hooks/rules.json`, produced by `tools/generate-rules.mjs` from the Go core) — a frozen port that is never expanded. It fails open to an empty context on any error and never blocks a prompt.

## Install from the git marketplace

The repository publishes a native `marketplace.json` catalog with an integrity digest for `muse-plugin/`. Add the repo as a marketplace, install the plugin by name, and approve the hook:

~~~sh
muse plugins marketplace add tinypowers https://github.com/nathwn12/tinypowers.git
muse plugins install tiny-powers@tinypowers
muse plugins approve tiny-powers
~~~

You can pin a branch, tag, or commit with `#ref` on the git source, and use the GitHub shorthand `nathwn12/tinypowers` in place of the URL. `approve` trusts the `route` hook's current definition; approval takes effect in a new session. Skills and commands are active as soon as the plugin is installed and enabled. See [README Topics](../README.md#topics) for the host install matrix, and [adapters/opencode-v2/README.md](opencode-v2/README.md) for the OpenCode V2 equivalent.

## What the plugin does

- `UserPromptSubmit` hook: reads the prompt from stdin, gets the routing decision from the `tinypowers` binary (protocol v1 `--json`), and prints exactly one JSON object with `hookSpecificOutput.additionalContext`. The generated `rules.json` fallback answers only when the binary is absent or invalid.
- Skill `/tiny-powers`: the routing contract, autonomy modes, binary usage, and checklist.
- Command `/tiny-powers-route` (or `/tiny-powers:tiny-powers-route`): routes `$ARGUMENTS` through the injected hint or the `tinypowers` binary.
- Autonomy state stays HOME-relative (`~/.config/universal-router/state.json`, override `UNIVERSAL_ROUTER_STATE`). No absolute paths anywhere in the package; no symlinks; no network calls.

## Verify locally

~~~sh
muse plugins validate muse-plugin --json
muse skills validate muse-plugin/skills/tiny-powers --json
node --test muse-plugin/hooks/route.test.js
~~~

The test suite checks the official payload shape, camelCase output, fail-open behavior, absence of absolute paths, and exact parity with the Go binary on representative tasks from `router_test.go`.

## Retired flow

The old absolute-path staging flow (copying a generated plugin into a fixed user-profile directory, or installing a local staging path with hardcoded paths) is retired. Do not stage the plugin into a shared store by path; use the git marketplace commands above so the package digest and hook approval stay verifiable.
