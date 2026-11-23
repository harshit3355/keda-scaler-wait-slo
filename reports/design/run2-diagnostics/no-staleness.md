# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late |
|---:|---:|---:|---:|---:|
| 10.0% | 0.91% | 77660 | 3.03% | 95333 (+22.8%) |
| 5.00% | 0.91% | 78924 | 2.83% | 95420 (+20.9%) |
| 2.00% | 0.90% | 80726 | 2.56% | 95528 (+18.3%) |
| 1.00% | 0.90% | 82063 | 2.38% | 95603 (+16.5%) |
| 0.50% | 0.89% | 83413 | 2.21% | 95669 (+14.7%) |
| 0.20% | 0.89% | 85223 | 2.01% | 95737 (+12.3%) |
| 0.10% | 0.89% | 86610 | 1.86% | 95795 (+10.6%) |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.62% | 104841 | 0% | 78.6% | - |
| queue-length | messages per replica 2 | 0.75% | 98603 | 0.046% | 64.1% | - |
| queue-length | messages per replica 3 | 0.93% | 94975 | 0.16% | 58.3% | - |
| queue-length | messages per replica 5 | 1.74% | 87825 | 0.77% | 51.7% | - |
| queue-length | messages per replica 10 | 3.57% | 74687 | 2.65% | 37.9% | - |
| queue-length | messages per replica 20 | 6.80% | 62971 | 13.7% | 29.0% | - |
| queue-length | messages per replica 50 | 11.4% | 51093 | 43.5% | 20.0% | - |
| wait-slo | late fraction asked 0.1 | 0.91% | 77660 | 0.36% | 63.1% | 88.6% |
| wait-slo | late fraction asked 0.05 | 0.91% | 78924 | 0.32% | 64.1% | 82.1% |
| wait-slo | late fraction asked 0.02 | 0.90% | 80726 | 0.28% | 65.5% | 72.8% |
| wait-slo | late fraction asked 0.01 | 0.90% | 82063 | 0.24% | 66.2% | 66.2% |
| wait-slo | late fraction asked 0.005 | 0.89% | 83413 | 0.22% | 67.2% | 60.3% |
| wait-slo | late fraction asked 0.002 | 0.89% | 85223 | 0.20% | 68.6% | 50.3% |
| wait-slo | late fraction asked 0.001 | 0.89% | 86610 | 0.19% | 69.3% | 44.5% |

Calibration error, mean |log10(got / asked)| over the asked fractions: wait-slo 0.57;

