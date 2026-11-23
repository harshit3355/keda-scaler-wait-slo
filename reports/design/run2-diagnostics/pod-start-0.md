# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late |
|---:|---:|---:|---:|---:|
| 10.0% | 0.91% | 78329 | 0.29% | 64096 (-18.2%) |
| 5.00% | 0.90% | 79560 | 0.28% | 64132 (-19.4%) |
| 2.00% | 0.89% | 81330 | 0.27% | 64183 (-21.1%) |
| 1.00% | 0.89% | 82642 | 0.26% | 64219 (-22.3%) |
| 0.50% | 0.89% | 83973 | 0.25% | 64247 (-23.5%) |
| 0.20% | 0.88% | 85758 | 0.24% | 64281 (-25.0%) |
| 0.10% | 0.88% | 87129 | 0.23% | 64304 (-26.2%) |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.23% | 87211 | 0% | 92.8% | - |
| queue-length | messages per replica 2 | 0.33% | 73625 | 0% | 78.3% | - |
| queue-length | messages per replica 3 | 0.47% | 69167 | 0% | 74.5% | - |
| queue-length | messages per replica 5 | 0.94% | 63794 | 0.003% | 67.2% | - |
| queue-length | messages per replica 10 | 1.93% | 57476 | 0.23% | 57.6% | - |
| queue-length | messages per replica 20 | 4.74% | 52057 | 5.23% | 42.4% | - |
| queue-length | messages per replica 50 | 9.74% | 46047 | 36.6% | 27.9% | - |
| wait-slo | late fraction asked 0.1 | 0.91% | 78329 | 0.32% | 64.5% | 89.0% |
| wait-slo | late fraction asked 0.05 | 0.90% | 79560 | 0.30% | 65.5% | 82.4% |
| wait-slo | late fraction asked 0.02 | 0.89% | 81330 | 0.24% | 66.9% | 74.1% |
| wait-slo | late fraction asked 0.01 | 0.89% | 82642 | 0.23% | 67.9% | 67.9% |
| wait-slo | late fraction asked 0.005 | 0.89% | 83973 | 0.20% | 68.3% | 60.3% |
| wait-slo | late fraction asked 0.002 | 0.88% | 85758 | 0.20% | 69.3% | 50.7% |
| wait-slo | late fraction asked 0.001 | 0.88% | 87129 | 0.19% | 69.7% | 45.5% |

Calibration error, mean |log10(got / asked)| over the asked fractions: wait-slo 0.58;

