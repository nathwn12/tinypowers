---
name: measuring-performance
description: Use for speed, latency, throughput and efficiency comparisons.
---

## Tinypowers

Measure a representative baseline, isolate the bottleneck and change one factor. Alternate run order, validate identical outputs, report regressions and separate startup from steady-state time.

Use this procedure for routine work. For complex cases follow the detailed workflow below within user and host constraints. Explicit scope, permissions, output format and tool limits always take priority.

<!-- detailed workflow -->

# Measuring performance

Define the end condition before timing. Measure time to a correct result, including retries. Separate setup, routing, model latency and verification where possible.

1. Pin revisions, workspace inputs, provider, effort, tool access and timeouts. Keep the original implementation available as a control.
2. Include small, representative and adversarial cases. Keep a held-out set. Record warm and cold conditions separately.
3. Alternate baseline and candidate order. Use a monotonic clock and retain raw samples, including timeouts. Run independent correctness checks on each result.
4. Report paired wins and losses, median latency, total time and quality separately. Avoid tail estimates from tiny samples. A smaller prompt alone does not prove lower cost.
5. Recheck regressions on the unchanged fixture. Narrow claims to the environment tested. If correctness falls, investigate before adopting the optimization.
