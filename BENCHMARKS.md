# Routing and skill loading

[Paired routing results and limitations](evidence/routing/report.md) cover the native hook, the OpenCode adapter and six paired Muse sessions.

# Full library benchmark

[Raw rows](evidence/full-library.jsonl), [v2 raw rows](evidence/full-library-v2.jsonl), and [runner](benchmarks/full_library.py).

On Windows, four sequential paired Ember 1.1 MAX repairs took 87.004 seconds with Superpowers 522986d and 68.935 seconds with Tinypowers, a 20.8% reduction. Both passed all four. Tinypowers finished first in each pair.

Both arms received their project skill trees in disposable Git repositories. The baseline used the original Bash hook text. Tinypowers used its Python router in a fresh process with authorized small-file preview. Both were supplied to Muse alongside the task. The pre-existing user hook skips both markers. This compares the complete prompt strategies, including preview, on small known repairs. It does not isolate routing latency or establish broad quality parity. Independent checks compared ASTs and ran boundary inputs. Provisioning the workspaces was outside the timer. No billing, multi-agent, or general speed guarantee follows.

To reproduce on the Windows lab machine use python benchmarks/full_library.py OUTPUT.jsonl with an unused output path, Git Bash, the clean baseline worktree, and an authenticated Muse installation. This makes eight model calls.

## December 2026 rerun with preview separated

The runner now separates source preview from hint size: three arms (base, Tinypowers with preview, Tinypowers without preview) over the same four repairs, REPEATS=2, arm order rotated, 24 model calls, `--json` event capture. All 24 passed their AST and boundary checks. Totals: base 172.433s (mean 21.554s), Tinypowers with preview 143.455s (mean 17.932s, 16.8% less than base, faster in 6/8 paired cases), Tinypowers without preview 180.988s (mean 22.623s, 5.0% more than base). Median hint payloads were 3417 bytes (base), 534.5 bytes (preview) and 365 bytes (no preview). Token totals from the final `run.usage` event per call (input / cached / output / reasoning): base 1,566,245 / 1,432,264 / 4,578 / 2,943 over 26 calls; preview 1,117,711 / 994,076 / 5,347 / 4,126 over 19 calls (28.6% fewer input tokens than base); no preview 1,707,651 / 1,584,932 / 3,701 / 1,983 over 29 calls. The no-preview result is the honest control: a nine-times-smaller hint alone did not speed these live repairs and used slightly more input tokens and calls than base, because the model still reads the skill and source files separately; the paired gain came from preview removing those read round trips (fewest calls and tokens in the preview arm). No billing, multi-agent, or general speed guarantee follows. Set REPEATS higher for more pairs; each repeat adds twelve model calls.

## Historical router-only results

The following runs predate restoration of the native skills and do not describe this version.

### Local performance evidence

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
