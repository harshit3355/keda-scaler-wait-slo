# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 1.91% | 81758 | 2.42% | 86029 (+5.2%) | - | 373086 (+356.3%) | - | - |
| 5.00% | 1.90% | 82950 | 2.27% | 86137 (+3.8%) | - | 373174 (+349.9%) | - | - |
| 2.00% | 1.89% | 84667 | 2.06% | 86255 (+1.9%) | - | 373270 (+340.9%) | - | - |
| 1.00% | 1.88% | 85935 | 1.92% | 86335 (+0.5%) | - | 373336 (+334.4%) | - | - |
| 0.50% | 1.87% | 87221 | 1.79% | 86406 (-0.9%) | - | 373394 (+328.1%) | - | - |
| 0.20% | 1.86% | 88982 | 1.58% | 86506 (-2.8%) | - | 373475 (+319.7%) | - | - |
| 0.10% | 1.85% | 90281 | 1.41% | 86585 (-4.1%) | - | 373541 (+313.8%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.62% | 104935 | 0% | 79.0% | - |
| queue-length | messages per replica 2 | 0.75% | 98613 | 0.046% | 64.1% | - |
| queue-length | messages per replica 3 | 0.92% | 95138 | 0.16% | 58.3% | - |
| queue-length | messages per replica 5 | 1.70% | 88126 | 0.77% | 52.1% | - |
| queue-length | messages per replica 10 | 3.54% | 74963 | 2.65% | 39.3% | - |
| queue-length | messages per replica 20 | 6.53% | 63187 | 13.0% | 29.0% | - |
| queue-length | messages per replica 50 | 11.3% | 51325 | 42.5% | 20.7% | - |
| fixed | pool / busiest-minute load 0.5 | 15.4% | 248544 | 3.96% | 32.8% | - |
| fixed | pool / busiest-minute load 0.75 | 3.07% | 366120 | 0% | 82.4% | - |
| fixed | pool / busiest-minute load 1 | 0.001% | 485712 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 604224 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0.000% | 723240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 960552 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1435536 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 5.71% | 69281 | 8.13% | 17.2% | 55.9% |
| erlang-c | late fraction asked 0.05 | 5.65% | 70634 | 7.46% | 19.3% | 42.1% |
| erlang-c | late fraction asked 0.02 | 5.56% | 72300 | 6.91% | 19.7% | 29.3% |
| erlang-c | late fraction asked 0.01 | 5.52% | 73605 | 6.75% | 21.7% | 21.7% |
| erlang-c | late fraction asked 0.005 | 5.48% | 74811 | 6.45% | 22.8% | 15.5% |
| erlang-c | late fraction asked 0.002 | 5.44% | 76467 | 6.44% | 23.4% | 11.4% |
| erlang-c | late fraction asked 0.001 | 5.40% | 77649 | 6.11% | 24.8% | 7.93% |
| wait-slo | late fraction asked 0.1 | 1.91% | 81758 | 1.85% | 39.3% | 73.8% |
| wait-slo | late fraction asked 0.05 | 1.90% | 82950 | 1.66% | 40.7% | 66.6% |
| wait-slo | late fraction asked 0.02 | 1.89% | 84667 | 1.57% | 42.8% | 53.8% |
| wait-slo | late fraction asked 0.01 | 1.88% | 85935 | 1.36% | 43.8% | 43.8% |
| wait-slo | late fraction asked 0.005 | 1.87% | 87221 | 1.34% | 44.8% | 36.2% |
| wait-slo | late fraction asked 0.002 | 1.86% | 88982 | 1.30% | 46.6% | 26.6% |
| wait-slo | late fraction asked 0.001 | 1.85% | 90281 | 1.11% | 47.6% | 21.0% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.81; wait-slo 0.61;

