# Tinypowers routing iteration

Superpowers 522986d vs Tinypowers revised router. Windows, Muse Ember 1.1 MAX. No source preview.

## Live selection and skill loading

| Expected skill | Automatic Tinypowers hint | Base answer | Tiny answer | Base s | Tiny s |
|---|---|---|---|---:|---:|
| dispatching-parallel-agents | dispatching-parallel-agents | dispatching-parallel-agents | dispatching-parallel-agents | 17.32 | 15.937 |
| executing-plans | executing-plans | executing-plans | executing-plans | 16.489 | 15.665 |
| requesting-code-review | requesting-code-review | requesting-code-review | requesting-code-review | 14.475 | 15.633 |
| systematic-debugging | systematic-debugging | systematic-debugging | systematic-debugging | 15.973 | 15.021 |
| test-driven-development | test-driven-development | brainstorming | test-driven-development | 16.117 | 14.611 |
| writing-plans | writing-plans | writing-plans | writing-plans | 14.359 | 14.779 |

| Metric | Base | Tiny |
|---|---:|---:|
| Correct ID plus one successful read | 5 | 6 |
| Wall seconds | 94.733 | 91.646 |
| Model calls | 12 | 12 |
| Input tokens | 699917 | 688239 |
| Cached tokens | 590960 | 586352 |
| Output tokens | 2684 | 2062 |

## Interpretation

The revised router matched 6/6 implicit cases, 4/4 explicit cases and abstained on all 6 custom negative controls. It passed 24/24 additional author-written cases. The public cases informed tuning. The 24 additional cases were committed to a local file before editing but were known to the author. These are regression tests, not blind estimates of general accuracy.

The first 20 SWE-bench Lite test descriptions were combined with five directive types. Before the second revision, 11 implementation requests were overridden by background text. The final rules matched 100/100 combinations on those issues and 100/100 on 20 more starting at offset 100. This measures directive priority, not solving the issues.

## Timing and scope

Over 32 alternating cold process comparisons, the original Bash hook had a 55.71 ms median and the compiled hook 15.22 ms. Tiny won all 32. Its median injected text was 321.5 bytes versus 3,417. Superpowers starts once per session while Tiny routes on each prompt, so long sessions can incur more total hook time. OpenCode warm adapter medians were 0.9 microseconds for Superpowers and 3.6 for Tiny (previous Tiny 72.1). These use real hook functions with a simulated host, 100 warmups and 1,000 calls per adapter.

The live test adapted the implicit Superpowers prompts into single-skill classification requests. Fresh temporary workspaces carried the corresponding project skills. Both arms had the user plugin visible, with duplicate injection suppressed. Each response was checked against the successful read_skill name. No execution of the tasks or delegation was requested. Timings include launch, hook and inference. The final background-text revision produced identical live prompt bytes, checked separately. Raw model counts include cached tokens. One pair per case cannot establish a universal speedup, billing reduction or statistically reliable quality difference.

## Sources

- [Original implicit tests](https://github.com/obra/superpowers/tree/09046c046b23486e707b0beebb7c6e777b3c426f/tests/skill-triggering)
- [Explicit tests](https://github.com/obra/superpowers/tree/522986dabe61efd8bee711a6ffe30df679cf6195/tests/explicit-skill-requests)
- [SWE-bench Lite](https://huggingface.co/datasets/princeton-nlp/SWE-bench_Lite)

See live.jsonl, routing.json, stress.json, timing.json and opencode.json alongside this report.


## Installed checks and corrections

A live Muse probe originally read writing-skills because an ordinary phrase mentioning Tinypowers skill was parsed as a command. After restricting mode shortcuts to command position, the identical prompt successfully opened plugin:tinypowers:executing-plans and returned [tinypowers/execute]. The final hook emitted identical text to the live comparison on all 16 original inputs. A hosted fixture before the last correction reported 155 ms including Muse overhead. Standalone cold timings do not include that overhead.

Champion passed a clean 33-test run, a real first-attempt Ember artifact check and a focused 13-test rerun after the last correction. Muse registered 17 skills and all 11 repository checks passed. The OpenCode standalone test used an offline local model stub, observed exactly one debug hint and confirmed the full manual was delivered after the native skill call. This verifies transport, not OpenCode model quality.
