---
description: Route a task through Tiny Powers and follow the matched procedure
argument-hint: <task or question>
---

Route the following task through Tiny Powers before acting. If a `[tiny-powers/<mode>]` hint was injected into this turn, follow it and its `Autonomy:` directive. Otherwise run `tinypowers --json "$ARGUMENTS"` (or pipe the task on stdin) and follow the returned `procedure`, `base`, and `autonomy` directive. If the binary is missing, proceed without a workflow and say so. Explicit user scope, permissions, tools and format always take priority. Verify before claiming done.

$ARGUMENTS