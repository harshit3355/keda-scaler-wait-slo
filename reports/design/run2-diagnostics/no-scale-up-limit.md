# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late |
|---:|---:|---:|---:|---:|
| 10.0% | 1.56% | 82894 | 3.88% | 117280 (+41.5%) |
| 5.00% | 1.55% | 84093 | 3.76% | 117579 (+39.8%) |
| 2.00% | 1.54% | 85836 | 3.59% | 117879 (+37.3%) |
| 1.00% | 1.54% | 87121 | 3.47% | 118048 (+35.5%) |
| 0.50% | 1.53% | 88442 | 3.34% | 118200 (+33.6%) |
| 0.20% | 1.52% | 90207 | 3.19% | 118489 (+31.4%) |
| 0.10% | 1.52% | 91565 | 3.07% | 118683 (+29.6%) |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.000% | 156323 | 0% | 99.7% | - |
| queue-length | messages per replica 2 | 0.088% | 164257 | 0% | 83.1% | - |
| queue-length | messages per replica 3 | 0.23% | 164611 | 0% | 76.6% | - |
| queue-length | messages per replica 5 | 0.74% | 150175 | 0.011% | 69.0% | - |
| queue-length | messages per replica 10 | 1.74% | 112609 | 0.26% | 54.5% | - |
| queue-length | messages per replica 20 | 4.54% | 77077 | 8.46% | 39.0% | - |
| queue-length | messages per replica 50 | 9.86% | 52703 | 43.5% | 25.2% | - |
| wait-slo | late fraction asked 0.1 | 1.56% | 82894 | 1.68% | 39.7% | 75.9% |
| wait-slo | late fraction asked 0.05 | 1.55% | 84093 | 1.55% | 40.7% | 66.6% |
| wait-slo | late fraction asked 0.02 | 1.54% | 85836 | 1.46% | 43.4% | 54.8% |
| wait-slo | late fraction asked 0.01 | 1.54% | 87121 | 1.32% | 44.8% | 44.8% |
| wait-slo | late fraction asked 0.005 | 1.53% | 88442 | 1.22% | 45.2% | 37.6% |
| wait-slo | late fraction asked 0.002 | 1.52% | 90207 | 1.15% | 47.9% | 26.9% |
| wait-slo | late fraction asked 0.001 | 1.52% | 91565 | 1.06% | 48.6% | 21.0% |

Calibration error, mean |log10(got / asked)| over the asked fractions: wait-slo 0.59;

