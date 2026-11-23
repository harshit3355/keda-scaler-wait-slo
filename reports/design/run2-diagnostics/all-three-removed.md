# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late |
|---:|---:|---:|---:|---:|
| 10.0% | 0.024% | 75805 | 1.95% | 126067 (+66.3%) |
| 5.00% | 0.023% | 77146 | 1.82% | 126046 (+63.4%) |
| 2.00% | 0.021% | 79024 | 1.65% | 126018 (+59.5%) |
| 1.00% | 0.019% | 80426 | 1.53% | 125994 (+56.7%) |
| 0.50% | 0.018% | 81834 | 1.47% | 125979 (+53.9%) |
| 0.20% | 0.016% | 83702 | 1.40% | 125955 (+50.5%) |
| 0.10% | 0.015% | 85158 | 1.34% | 125942 (+47.9%) |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.000% | 124721 | 0% | 99.7% | - |
| queue-length | messages per replica 2 | 0.069% | 126346 | 0% | 85.2% | - |
| queue-length | messages per replica 3 | 0.19% | 125366 | 0% | 80.3% | - |
| queue-length | messages per replica 5 | 0.65% | 110507 | 0% | 72.4% | - |
| queue-length | messages per replica 10 | 1.53% | 80410 | 0.035% | 61.0% | - |
| queue-length | messages per replica 20 | 4.34% | 60319 | 4.26% | 44.8% | - |
| queue-length | messages per replica 50 | 9.41% | 47243 | 36.6% | 29.3% | - |
| wait-slo | late fraction asked 0.1 | 0.024% | 75805 | 0% | 89.7% | 99.7% |
| wait-slo | late fraction asked 0.05 | 0.023% | 77146 | 0% | 90.7% | 97.2% |
| wait-slo | late fraction asked 0.02 | 0.021% | 79024 | 0% | 91.7% | 94.8% |
| wait-slo | late fraction asked 0.01 | 0.019% | 80426 | 0% | 92.1% | 92.1% |
| wait-slo | late fraction asked 0.005 | 0.018% | 81834 | 0% | 92.1% | 87.6% |
| wait-slo | late fraction asked 0.002 | 0.016% | 83702 | 0% | 92.8% | 80.3% |
| wait-slo | late fraction asked 0.001 | 0.015% | 85158 | 0% | 93.4% | 75.2% |

Calibration error, mean |log10(got / asked)| over the asked fractions: wait-slo 1.72;

