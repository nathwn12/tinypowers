# Local performance evidence

Sequential Windows tests with Muse Ember 1.1 MAX, alternating arm order.
Each live pair used fresh temporary workspaces. The baseline was 522986d
with the original SessionStart output supplied in the task and, for coding
tasks, its project skills available. Individual skill calls were not audited.
The installed baseline also incurred a bypassed Tinypowers hook.
The candidate used the installed UserPromptSubmit plugin with source preview
enabled for the fixture. No universal performance or quality guarantee follows.

| Live suite | Pairs | Base seconds | Tiny seconds | Tiny faster | Correct per arm |
|---|---:|---:|---:|---:|---:|
| Initial expression | 6 | 64.066 | 64.801 | 2 | 6 |
| Initial review | 4 | 73.813 | 70.917 | 2 | 4 |
| Initial repair | 4 | 96.777 | 88.480 | 2 | 4 |
| Preview review | 4 | 88.547 | 42.248 | 4 | 4 |
| Preview repair | 4 | 86.560 | 72.027 | 4 | 4 |
| Installed review | 4 | 76.376 | 45.845 | 4 | 3 |
| Installed repair | 4 | 81.968 | 63.221 | 4 | 4 |

Installed totals were 158.344 s versus 109.066 s, 31.1% less wall time.
Both missed the constrained clamp review. All installed repairs passed AST
checks and independent inputs. Timings include model calls and scoring.
The small examples were reused across iterations. They are not a held-out
assessment of general engineering quality. The last two routing additions
for loops and orchestration were tested separately after the live run.

The final 30-pair deterministic replay had median payloads of 3562 vs 364
bytes and median verified completion of 98.70 vs 39.38 ms. This compares
Git Bash startup with an in-process call, not two model sessions.
No token billing, large-project, long-loop or multi-agent speed claims.
Champion was tested offline and OpenCode through host loading and hook tests.
The source preview that drove the largest gain requires explicit workspace
authorization and is off by default. Raw paired results are in evidence/.
