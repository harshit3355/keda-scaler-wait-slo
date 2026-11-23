# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | drain-after-start: late at same cost | drain-after-start: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 1.91% | 81590 | 2.45% | 86109 (+5.5%) | 3.03% | 120722 (+48.0%) | - | 373079 (+357.3%) | - | - | - | - |
| 5.00% | 1.90% | 82778 | 2.29% | 86219 (+4.2%) | 2.96% | 121350 (+46.6%) | - | 373167 (+350.8%) | - | - | - | - |
| 2.00% | 1.89% | 84492 | 2.09% | 86340 (+2.2%) | 2.87% | 122037 (+44.4%) | - | 373264 (+341.8%) | - | - | - | - |
| 1.00% | 1.88% | 85763 | 1.95% | 86422 (+0.8%) | 2.82% | 122501 (+42.8%) | - | 373329 (+335.3%) | - | - | - | - |
| 0.50% | 1.87% | 87062 | 1.81% | 86493 (-0.7%) | 2.77% | 122904 (+41.2%) | - | 373386 (+328.9%) | - | - | - | - |
| 0.20% | 1.86% | 88796 | 1.60% | 86603 (-2.5%) | 2.71% | 123535 (+39.1%) | - | 373474 (+320.6%) | - | - | - | - |
| 0.10% | 1.85% | 90128 | 1.42% | 86687 (-3.8%) | 2.67% | 124010 (+37.6%) | - | 373541 (+314.5%) | - | - | 1.49% | - |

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
| cpu | target utilization 0.3 | 0.76% | 227412 | 0.029% | 73.8% | - |
| cpu | target utilization 0.4 | 0.88% | 183448 | 0.081% | 70.7% | - |
| cpu | target utilization 0.5 | 1.47% | 155384 | 0.29% | 60.3% | - |
| cpu | target utilization 0.6 | 1.79% | 127393 | 0.50% | 56.9% | - |
| cpu | target utilization 0.7 | 2.25% | 103845 | 1.05% | 49.7% | - |
| cpu | target utilization 0.8 | 2.86% | 84511 | 2.03% | 39.3% | - |
| cpu | target utilization 0.9 | 3.76% | 70386 | 4.79% | 30.0% | - |
| fixed | pool / busiest-minute load 0.5 | 15.4% | 248544 | 3.96% | 32.8% | - |
| fixed | pool / busiest-minute load 0.75 | 3.07% | 366120 | 0% | 82.4% | - |
| fixed | pool / busiest-minute load 1 | 0.001% | 485712 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 604224 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0.000% | 723240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 960552 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1435536 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 6.18% | 69118 | 8.35% | 16.9% | 55.5% |
| erlang-c | late fraction asked 0.05 | 6.14% | 70459 | 7.72% | 18.3% | 41.4% |
| erlang-c | late fraction asked 0.02 | 6.05% | 72094 | 7.18% | 19.0% | 28.6% |
| erlang-c | late fraction asked 0.01 | 5.99% | 73416 | 6.90% | 20.7% | 20.7% |
| erlang-c | late fraction asked 0.005 | 5.95% | 74606 | 6.71% | 21.7% | 15.5% |
| erlang-c | late fraction asked 0.002 | 5.88% | 76251 | 6.49% | 22.4% | 11.0% |
| erlang-c | late fraction asked 0.001 | 5.85% | 77447 | 6.34% | 23.8% | 7.93% |
| wait-slo | late fraction asked 0.1 | 1.91% | 81590 | 1.88% | 39.3% | 73.8% |
| wait-slo | late fraction asked 0.05 | 1.90% | 82778 | 1.67% | 40.7% | 66.6% |
| wait-slo | late fraction asked 0.02 | 1.89% | 84492 | 1.58% | 42.8% | 53.8% |
| wait-slo | late fraction asked 0.01 | 1.88% | 85763 | 1.40% | 43.8% | 43.8% |
| wait-slo | late fraction asked 0.005 | 1.87% | 87062 | 1.35% | 44.8% | 35.9% |
| wait-slo | late fraction asked 0.002 | 1.86% | 88796 | 1.30% | 46.6% | 26.6% |
| wait-slo | late fraction asked 0.001 | 1.85% | 90128 | 1.21% | 47.6% | 21.0% |
| drain-after-start | late fraction asked 0.1 | 1.49% | 90005 | 1.16% | 47.6% | 79.7% |
| drain-after-start | late fraction asked 0.05 | 1.48% | 91030 | 1.06% | 49.3% | 70.3% |
| drain-after-start | late fraction asked 0.02 | 1.47% | 92520 | 0.94% | 51.4% | 59.7% |
| drain-after-start | late fraction asked 0.01 | 1.47% | 93632 | 0.84% | 52.1% | 52.1% |
| drain-after-start | late fraction asked 0.005 | 1.46% | 94790 | 0.79% | 53.8% | 41.7% |
| drain-after-start | late fraction asked 0.002 | 1.46% | 96334 | 0.76% | 54.1% | 32.1% |
| drain-after-start | late fraction asked 0.001 | 1.45% | 97560 | 0.74% | 54.5% | 25.9% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.84; wait-slo 0.61; drain-after-start 0.59;

