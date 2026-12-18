---
name: bounded-repair
description: Use for repeated failures, repair loops and bounded retries.
---

## Tinypowers

Track the failing check, hypothesis and budget. Change diagnosis on repeated failure. Reserve a final verification run. Stop on proof, missing authority or exhausted budget.

## Quick checklist

- Reproduce smallest failing input + passing control; record error, revision, first bad boundary.
- State falsifiable hypothesis; change one cause only and compare failure fingerprint.
- If fingerprint repeats, shrink reproduction or change probe; never relax acceptance criteria.
- Reserve final verification from clean state; stop on proof, missing authority, or exhausted budget.
- Read full manual when multi-component or budget is tight; respect host/user permissions and scope.

Use this procedure for routine work. For complex cases follow the detailed workflow below within user and host constraints. Explicit scope, permissions, output format and tool limits always take priority.

<!-- detailed workflow -->

# Bounded repair

Use the host budget. Start with the smallest reproducible failing input and a control that should pass. Keep the actual error, affected revision and first bad boundary together.

1. State a falsifiable hypothesis. Predict which observation would disprove it.
2. Run that check. Change one cause only. Preserve passing controls.
3. Compare the new failure to the previous one by failing assertion and location. Ignore incidental timestamps. A repeated fingerprint with no new evidence requires a different probe or a smaller reproduction.
4. If a dependency blocks progress, continue independent checks. Request a decision only when the missing choice changes correctness or authority.
5. When delegated work is authorized, return the failed assertion and exact reproduction to the owner. Do not duplicate independent passing work.
6. Verify from a clean starting state. If verification cannot run, preserve the last result, remaining risk and exact next check.

Never relax acceptance criteria to end a loop. For multi-component failures use systematic-debugging. Before reporting success use verification-before-completion.
