# Tinypowers host regression checks

The previous fork at 0a8cd39 matched 6 of the 17 targeted cases in INTENT_CASES. The revised router matched 17. These are development regressions, not a held-out quality or speed benchmark.

- Run python -m unittest test_routes for 14 tests including every checklist, weak triggers and explicit invocation.
- Run python check_muse.py with and without TINYPOWERS_PYTHON_ONLY=1. Both passed 81 parity cases, plus wrapped read-only and edit tasks, missing manuals, preview controls and live development edits.
- Run python check_opencode.py for 85 prompt cases plus root, child and unknown session guards.
- Champion passed 83 tests in an isolated copy of the local tree. The local tree includes unrelated changes.
- Live Muse Ember 1.1 MAX initially misread the launcher policy as the task. After separating the worker header, two question probes had no workflow marker, explicit debug loaded the native manual, and a checklist request returned the first brainstorming bullet without a full read. All four sessions completed.
- Three standalone OpenCode v2 runs used a loopback fixture provider. Observed quiet context, a single checklist, and one debugging hint per request with the native skill tool returning the detailed manual. This exercises integration, not model quality.
- Codex app-server skills/list returned 17 enabled names under tinypowers with no discovery errors. No Codex model or ChatGPT web session was tested.

No inference about native Muse cancellation or universal routing accuracy follows from these checks.

## Live paired follow-up

The first live pair exposed a misroute on a negative list ending in "or delegation". Ember solved the example through native skill discovery despite the missing debug hint. Added a failing test first and fixed the shared filter. Current checks total 15 unit tests, 86 JavaScript parity cases and 82 Muse parity cases per implementation.

On replay, Muse Ember 1.1 MAX and OpenCode Go HY4 Flash (standalone) each passed three live probes. Both opened systematic-debugging through their native skill tool and corrected a half-open interval, returned the first brainstorming checklist bullet without a full skill call, and answered NONE on an awareness probe. Muse logged the debug and design hints. OpenCode exports preserved all three original user messages. This is a targeted integration check, not a speed comparison.
