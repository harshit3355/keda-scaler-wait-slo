# Benchmark: design set

290 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 145430464 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | variability-only: late at same cost | variability-only: cost for same late | backlog-only: late at same cost | backlog-only: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 2.43% | 121539 | 4.51% | 134182 (+10.4%) | 4.03% | 169424 (+39.4%) | - | - | - | - | - | - | 2.48% | - |
| 5.00% | 2.42% | 123152 | 4.22% | 134276 (+9.0%) | 3.92% | 170162 (+38.2%) | - | - | - | - | - | - | 2.47% | - |
| 2.00% | 2.42% | 125475 | 3.82% | 134252 (+7.0%) | 3.76% | 169980 (+35.5%) | - | - | - | - | - | - | 2.46% | - |
| 1.00% | 2.40% | 127249 | 3.55% | 134416 (+5.6%) | 3.65% | 171271 (+34.6%) | - | - | - | - | - | - | 2.45% | - |
| 0.50% | 2.40% | 129002 | 3.30% | 134387 (+4.2%) | 3.57% | 171039 (+32.6%) | - | - | - | - | - | - | - | - |
| 0.20% | 2.38% | 131405 | 2.91% | 134521 (+2.4%) | 3.49% | 172093 (+31.0%) | - | - | - | - | - | - | - | - |
| 0.10% | 2.38% | 133232 | 2.59% | 134558 (+1.0%) | 3.42% | 172388 (+29.4%) | - | - | - | - | - | - | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.88% | 149588 | 0% | 75.2% | - |
| queue-length | messages per replica 2 | 1.08% | 146188 | 0.28% | 57.9% | - |
| queue-length | messages per replica 3 | 1.58% | 140918 | 1.01% | 50.0% | - |
| queue-length | messages per replica 5 | 3.13% | 130270 | 2.03% | 40.0% | - |
| queue-length | messages per replica 10 | 7.38% | 109772 | 9.52% | 25.2% | - |
| queue-length | messages per replica 20 | 14.6% | 90172 | 30.5% | 17.2% | - |
| queue-length | messages per replica 50 | 25.3% | 71226 | 62.8% | 9.66% | - |
| cpu | target utilization 0.3 | 0.97% | 322824 | 0.086% | 70.0% | - |
| cpu | target utilization 0.4 | 1.11% | 263226 | 0.18% | 66.6% | - |
| cpu | target utilization 0.5 | 1.75% | 224862 | 0.74% | 54.5% | - |
| cpu | target utilization 0.6 | 2.10% | 187290 | 1.08% | 49.7% | - |
| cpu | target utilization 0.7 | 2.72% | 155703 | 1.88% | 40.0% | - |
| cpu | target utilization 0.8 | 3.62% | 127673 | 3.35% | 27.9% | - |
| cpu | target utilization 0.9 | 5.27% | 106120 | 8.04% | 21.0% | - |
| fixed | pool / busiest-minute load 0.5 | 61.8% | 248544 | 17.8% | 11.0% | - |
| fixed | pool / busiest-minute load 0.75 | 49.5% | 366120 | 4.04% | 35.9% | - |
| fixed | pool / busiest-minute load 1 | 41.5% | 485712 | 0% | 63.8% | - |
| fixed | pool / busiest-minute load 1.25 | 37.0% | 604224 | 0% | 76.6% | - |
| fixed | pool / busiest-minute load 1.5 | 29.2% | 723240 | 0% | 87.2% | - |
| fixed | pool / busiest-minute load 2 | 17.0% | 960552 | 0% | 92.1% | - |
| fixed | pool / busiest-minute load 3 | 5.93% | 1435536 | 0% | 97.9% | - |
| erlang-c | late fraction asked 0.1 | 9.44% | 103554 | 13.6% | 13.4% | 43.4% |
| erlang-c | late fraction asked 0.05 | 9.38% | 105215 | 13.1% | 14.1% | 32.1% |
| erlang-c | late fraction asked 0.02 | 9.31% | 107294 | 12.8% | 14.8% | 21.7% |
| erlang-c | late fraction asked 0.01 | 9.27% | 108941 | 12.4% | 15.9% | 15.9% |
| erlang-c | late fraction asked 0.005 | 9.15% | 110422 | 11.9% | 16.9% | 12.8% |
| erlang-c | late fraction asked 0.002 | 9.07% | 112440 | 11.5% | 17.6% | 8.28% |
| erlang-c | late fraction asked 0.001 | 9.14% | 113896 | 11.0% | 19.0% | 6.55% |
| wait-slo | late fraction asked 0.1 | 2.43% | 121539 | 3.09% | 31.0% | 68.6% |
| wait-slo | late fraction asked 0.05 | 2.42% | 123152 | 2.86% | 32.1% | 58.3% |
| wait-slo | late fraction asked 0.02 | 2.42% | 125475 | 2.51% | 34.1% | 47.2% |
| wait-slo | late fraction asked 0.01 | 2.40% | 127249 | 2.36% | 35.5% | 35.5% |
| wait-slo | late fraction asked 0.005 | 2.40% | 129002 | 2.28% | 36.2% | 27.6% |
| wait-slo | late fraction asked 0.002 | 2.38% | 131405 | 2.02% | 37.6% | 20.7% |
| wait-slo | late fraction asked 0.001 | 2.38% | 133232 | 1.99% | 38.6% | 16.2% |
| variability-only | late fraction asked 0.1 | 7.88% | 105804 | 12.1% | 15.2% | 46.9% |
| variability-only | late fraction asked 0.05 | 7.61% | 108108 | 10.5% | 16.9% | 35.9% |
| variability-only | late fraction asked 0.02 | 7.40% | 111163 | 9.64% | 19.0% | 25.9% |
| variability-only | late fraction asked 0.01 | 7.22% | 113381 | 9.55% | 21.0% | 21.0% |
| variability-only | late fraction asked 0.005 | 7.14% | 115584 | 9.12% | 21.7% | 14.8% |
| variability-only | late fraction asked 0.002 | 6.99% | 118445 | 8.70% | 23.8% | 10.7% |
| variability-only | late fraction asked 0.001 | 6.87% | 120614 | 8.61% | 24.5% | 8.28% |
| backlog-only | late fraction asked 0.1 | 2.48% | 120471 | 3.21% | 30.0% | 68.3% |
| backlog-only | late fraction asked 0.05 | 2.48% | 121707 | 2.96% | 30.7% | 57.6% |
| backlog-only | late fraction asked 0.02 | 2.47% | 123285 | 2.71% | 32.1% | 44.8% |
| backlog-only | late fraction asked 0.01 | 2.46% | 124568 | 2.51% | 33.1% | 33.1% |
| backlog-only | late fraction asked 0.005 | 2.46% | 125757 | 2.45% | 33.8% | 26.9% |
| backlog-only | late fraction asked 0.002 | 2.45% | 127407 | 2.28% | 35.5% | 19.0% |
| backlog-only | late fraction asked 0.001 | 2.47% | 128634 | 2.21% | 36.9% | 15.2% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.97; wait-slo 0.65; variability-only 0.89; backlog-only 0.65;

## Scenario wait-10s

10 s wait target.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | variability-only: late at same cost | variability-only: cost for same late | backlog-only: late at same cost | backlog-only: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 5.10% | 142944 | 7.57% | 146590 (+2.6%) | 5.30% | 146765 (+2.7%) | - | - | - | - | - | - | 5.33% | - |
| 5.00% | 5.00% | 145300 | 6.09% | 146668 (+0.9%) | 5.17% | 148622 (+2.3%) | - | - | - | - | - | - | 5.29% | - |
| 2.00% | 4.91% | 148692 | 3.10% | 146748 (-1.3%) | 5.00% | 150500 (+1.2%) | - | - | - | - | - | - | 5.25% | - |
| 1.00% | 4.84% | 151323 | - | 146807 (-3.0%) | 4.87% | 151912 (+0.4%) | - | - | - | - | - | - | 5.22% | - |
| 0.50% | 4.80% | 153993 | - | 146846 (-4.6%) | 4.74% | 152833 (-0.8%) | - | - | - | - | - | - | 5.19% | - |
| 0.20% | 4.73% | 157510 | - | 146907 (-6.7%) | 4.60% | 154283 (-2.0%) | - | - | - | - | - | - | - | - |
| 0.10% | 4.67% | 160280 | - | 146957 (-8.3%) | 4.51% | 155466 (-3.0%) | - | - | - | - | - | - | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 2.51% | 149588 | 4.75% | 25.5% | - |
| queue-length | messages per replica 2 | 5.61% | 146188 | 12.2% | 11.4% | - |
| queue-length | messages per replica 3 | 9.14% | 140918 | 17.7% | 4.83% | - |
| queue-length | messages per replica 5 | 13.3% | 130270 | 25.5% | 2.41% | - |
| queue-length | messages per replica 10 | 18.7% | 109772 | 40.1% | 1.03% | - |
| queue-length | messages per replica 20 | 25.8% | 90172 | 61.2% | 0.69% | - |
| queue-length | messages per replica 50 | 39.2% | 71226 | 79.8% | 0% | - |
| cpu | target utilization 0.3 | 2.00% | 322824 | 1.63% | 45.9% | - |
| cpu | target utilization 0.4 | 2.31% | 263226 | 2.02% | 41.4% | - |
| cpu | target utilization 0.5 | 3.00% | 224862 | 3.23% | 32.1% | - |
| cpu | target utilization 0.6 | 3.70% | 187290 | 4.34% | 21.7% | - |
| cpu | target utilization 0.7 | 4.66% | 155703 | 5.92% | 17.6% | - |
| cpu | target utilization 0.8 | 6.16% | 127673 | 9.20% | 13.1% | - |
| cpu | target utilization 0.9 | 8.63% | 106120 | 16.0% | 6.21% | - |
| fixed | pool / busiest-minute load 0.5 | 63.8% | 248544 | 27.3% | 5.17% | - |
| fixed | pool / busiest-minute load 0.75 | 51.5% | 366120 | 10.7% | 15.5% | - |
| fixed | pool / busiest-minute load 1 | 43.2% | 485712 | 1.52% | 46.9% | - |
| fixed | pool / busiest-minute load 1.25 | 38.5% | 604224 | 0% | 65.5% | - |
| fixed | pool / busiest-minute load 1.5 | 30.8% | 723240 | 0% | 77.6% | - |
| fixed | pool / busiest-minute load 2 | 18.3% | 960552 | 0% | 88.6% | - |
| fixed | pool / busiest-minute load 3 | 6.76% | 1435536 | 0% | 96.6% | - |
| erlang-c | late fraction asked 0.1 | 19.8% | 107786 | 22.2% | 5.86% | 31.4% |
| erlang-c | late fraction asked 0.05 | 19.1% | 110538 | 21.2% | 7.93% | 21.0% |
| erlang-c | late fraction asked 0.02 | 18.6% | 114117 | 19.8% | 8.62% | 13.1% |
| erlang-c | late fraction asked 0.01 | 18.4% | 116799 | 19.3% | 10.3% | 10.3% |
| erlang-c | late fraction asked 0.005 | 18.2% | 119301 | 18.4% | 10.7% | 8.28% |
| erlang-c | late fraction asked 0.002 | 18.0% | 122642 | 18.2% | 12.4% | 5.17% |
| erlang-c | late fraction asked 0.001 | 17.8% | 125017 | 17.2% | 13.4% | 2.41% |
| wait-slo | late fraction asked 0.1 | 5.10% | 142944 | 7.22% | 14.5% | 56.2% |
| wait-slo | late fraction asked 0.05 | 5.00% | 145300 | 6.94% | 16.2% | 45.2% |
| wait-slo | late fraction asked 0.02 | 4.91% | 148692 | 6.16% | 19.3% | 26.9% |
| wait-slo | late fraction asked 0.01 | 4.84% | 151323 | 5.43% | 20.3% | 20.3% |
| wait-slo | late fraction asked 0.005 | 4.80% | 153993 | 5.32% | 21.7% | 16.9% |
| wait-slo | late fraction asked 0.002 | 4.73% | 157510 | 4.87% | 23.1% | 10.0% |
| wait-slo | late fraction asked 0.001 | 4.67% | 160280 | 4.69% | 24.5% | 6.21% |
| variability-only | late fraction asked 0.1 | 13.4% | 111883 | 19.6% | 7.24% | 35.5% |
| variability-only | late fraction asked 0.05 | 12.5% | 115818 | 18.5% | 10.3% | 29.7% |
| variability-only | late fraction asked 0.02 | 11.7% | 120895 | 17.0% | 11.7% | 19.7% |
| variability-only | late fraction asked 0.01 | 11.4% | 124587 | 15.7% | 13.8% | 13.8% |
| variability-only | late fraction asked 0.005 | 11.1% | 128161 | 14.6% | 16.2% | 11.7% |
| variability-only | late fraction asked 0.002 | 10.8% | 132731 | 13.1% | 18.6% | 6.21% |
| variability-only | late fraction asked 0.001 | 10.6% | 136127 | 12.6% | 20.0% | 4.14% |
| backlog-only | late fraction asked 0.1 | 5.34% | 142019 | 7.65% | 12.8% | 56.2% |
| backlog-only | late fraction asked 0.05 | 5.32% | 143781 | 7.24% | 14.5% | 43.4% |
| backlog-only | late fraction asked 0.02 | 5.28% | 146104 | 6.60% | 15.5% | 21.4% |
| backlog-only | late fraction asked 0.01 | 5.26% | 147961 | 6.28% | 16.6% | 16.6% |
| backlog-only | late fraction asked 0.005 | 5.24% | 149769 | 5.52% | 17.2% | 12.1% |
| backlog-only | late fraction asked 0.002 | 5.21% | 152303 | 5.52% | 18.6% | 7.24% |
| backlog-only | late fraction asked 0.001 | 5.19% | 154116 | 5.31% | 19.0% | 4.14% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 1.27; wait-slo 0.77; variability-only 1.06; backlog-only 0.80;

## Scenario wait-120s

120 s wait target.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | variability-only: late at same cost | variability-only: cost for same late | backlog-only: late at same cost | backlog-only: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 0.021% | 106573 | 0.56% | 145461 (+36.5%) | 1.33% | 183264 (+72.0%) | - | - | - | - | 0.32% | - | 0.022% | - |
| 5.00% | 0.021% | 107258 | 0.53% | 145502 (+35.7%) | 1.30% | 183413 (+71.0%) | - | - | - | - | - | - | 0.022% | - |
| 2.00% | 0.020% | 108146 | 0.50% | 145571 (+34.6%) | 1.27% | 183665 (+69.8%) | - | - | - | - | - | - | 0.022% | - |
| 1.00% | 0.020% | 108947 | 0.47% | 145600 (+33.6%) | 1.24% | 183771 (+68.7%) | - | - | - | - | - | - | 0.022% | - |
| 0.50% | 0.020% | 109695 | 0.45% | 145615 (+32.7%) | 1.22% | 183822 (+67.6%) | - | - | - | - | - | - | 0.022% | - |
| 0.20% | 0.020% | 110697 | 0.43% | 145630 (+31.6%) | 1.19% | 183877 (+66.1%) | - | - | - | - | - | - | - | - |
| 0.10% | 0.020% | 111420 | 0.41% | 145659 (+30.7%) | 1.16% | 183983 (+65.1%) | - | - | - | - | - | - | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.000% | 149588 | 0% | 100.0% | - |
| queue-length | messages per replica 2 | 0.018% | 146188 | 0% | 94.5% | - |
| queue-length | messages per replica 3 | 0.061% | 140918 | 0% | 92.4% | - |
| queue-length | messages per replica 5 | 0.15% | 130270 | 0% | 84.5% | - |
| queue-length | messages per replica 10 | 0.45% | 109772 | 0% | 77.6% | - |
| queue-length | messages per replica 20 | 1.67% | 90172 | 0% | 65.5% | - |
| queue-length | messages per replica 50 | 6.69% | 71226 | 4.56% | 44.5% | - |
| cpu | target utilization 0.3 | 0% | 322824 | 0% | 100.0% | - |
| cpu | target utilization 0.4 | 0% | 263226 | 0% | 100.0% | - |
| cpu | target utilization 0.5 | 0.003% | 224862 | 0% | 99.7% | - |
| cpu | target utilization 0.6 | 0.016% | 187290 | 0% | 99.3% | - |
| cpu | target utilization 0.7 | 0.13% | 155703 | 0% | 96.2% | - |
| cpu | target utilization 0.8 | 0.75% | 127673 | 0% | 89.7% | - |
| cpu | target utilization 0.9 | 1.34% | 106120 | 0% | 74.1% | - |
| fixed | pool / busiest-minute load 0.5 | 59.2% | 248544 | 3.66% | 44.5% | - |
| fixed | pool / busiest-minute load 0.75 | 47.0% | 366120 | 0% | 67.9% | - |
| fixed | pool / busiest-minute load 1 | 39.3% | 485712 | 0% | 82.1% | - |
| fixed | pool / busiest-minute load 1.25 | 33.5% | 604224 | 0% | 89.3% | - |
| fixed | pool / busiest-minute load 1.5 | 26.7% | 723240 | 0% | 93.1% | - |
| fixed | pool / busiest-minute load 2 | 15.4% | 960552 | 0% | 96.6% | - |
| fixed | pool / busiest-minute load 3 | 5.41% | 1435536 | 0% | 99.0% | - |
| erlang-c | late fraction asked 0.1 | 0.53% | 100117 | 0% | 84.8% | 96.2% |
| erlang-c | late fraction asked 0.05 | 0.53% | 100818 | 0% | 84.8% | 94.1% |
| erlang-c | late fraction asked 0.02 | 0.52% | 101677 | 0% | 85.5% | 87.9% |
| erlang-c | late fraction asked 0.01 | 0.52% | 102292 | 0% | 85.5% | 85.5% |
| erlang-c | late fraction asked 0.005 | 0.40% | 102934 | 0% | 85.9% | 82.1% |
| erlang-c | late fraction asked 0.002 | 0.40% | 103846 | 0% | 86.2% | 79.0% |
| erlang-c | late fraction asked 0.001 | 0.40% | 104451 | 0% | 86.2% | 77.6% |
| wait-slo | late fraction asked 0.1 | 0.021% | 106573 | 0% | 94.5% | 99.0% |
| wait-slo | late fraction asked 0.05 | 0.021% | 107258 | 0% | 94.5% | 98.3% |
| wait-slo | late fraction asked 0.02 | 0.020% | 108146 | 0% | 94.5% | 97.2% |
| wait-slo | late fraction asked 0.01 | 0.020% | 108947 | 0% | 94.5% | 94.5% |
| wait-slo | late fraction asked 0.005 | 0.020% | 109695 | 0% | 94.5% | 90.0% |
| wait-slo | late fraction asked 0.002 | 0.020% | 110697 | 0% | 94.8% | 86.9% |
| wait-slo | late fraction asked 0.001 | 0.020% | 111420 | 0% | 94.5% | 84.1% |
| variability-only | late fraction asked 0.1 | 0.36% | 100881 | 0% | 86.2% | 96.6% |
| variability-only | late fraction asked 0.05 | 0.36% | 101750 | 0% | 86.6% | 94.5% |
| variability-only | late fraction asked 0.02 | 0.36% | 102878 | 0% | 86.9% | 89.3% |
| variability-only | late fraction asked 0.01 | 0.37% | 103812 | 0% | 87.2% | 87.2% |
| variability-only | late fraction asked 0.005 | 0.33% | 104674 | 0% | 87.2% | 83.4% |
| variability-only | late fraction asked 0.002 | 0.32% | 105815 | 0% | 87.9% | 81.0% |
| variability-only | late fraction asked 0.001 | 0.32% | 106661 | 0% | 88.3% | 80.0% |
| backlog-only | late fraction asked 0.1 | 0.022% | 106114 | 0% | 94.1% | 99.0% |
| backlog-only | late fraction asked 0.05 | 0.022% | 106690 | 0% | 94.1% | 98.3% |
| backlog-only | late fraction asked 0.02 | 0.022% | 107401 | 0% | 94.1% | 97.2% |
| backlog-only | late fraction asked 0.01 | 0.022% | 107930 | 0% | 94.1% | 94.1% |
| backlog-only | late fraction asked 0.005 | 0.022% | 108489 | 0% | 94.5% | 89.3% |
| backlog-only | late fraction asked 0.002 | 0.022% | 109281 | 0% | 94.5% | 86.2% |
| backlog-only | late fraction asked 0.001 | 0.022% | 109816 | 0% | 94.5% | 84.5% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.59; wait-slo 1.69; variability-only 0.66; backlog-only 1.66;

## Scenario pod-start-60s

pods ready 60 s after creation (slow image pull or start-up).

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | variability-only: late at same cost | variability-only: cost for same late | backlog-only: late at same cost | backlog-only: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 5.94% | 135613 | 24.0% | 254407 (+87.6%) | 6.34% | 141165 (+4.1%) | - | 1434590 (+957.9%) | - | - | - | - | 6.03% | - |
| 5.00% | 5.90% | 136991 | 23.8% | 254385 (+85.7%) | 6.24% | 141732 (+3.5%) | - | - | - | - | - | - | 6.02% | - |
| 2.00% | 5.83% | 138988 | 23.5% | 254341 (+83.0%) | 6.10% | 142861 (+2.8%) | - | - | - | - | - | - | 6.00% | - |
| 1.00% | 5.79% | 140517 | 23.3% | 254321 (+81.0%) | 5.99% | 143388 (+2.0%) | - | - | - | - | - | - | 5.98% | - |
| 0.50% | 5.79% | 142080 | 23.2% | 254319 (+79.0%) | 5.88% | 143434 (+1.0%) | - | - | - | - | - | - | 5.97% | - |
| 0.20% | 5.75% | 144304 | 23.0% | 254294 (+76.2%) | 5.73% | 144073 (-0.2%) | - | - | - | - | - | - | - | - |
| 0.10% | 5.72% | 145978 | 22.8% | 254280 (+74.2%) | 5.62% | 144427 (-1.1%) | - | - | - | - | - | - | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 3.11% | 231213 | 5.69% | 24.5% | - |
| queue-length | messages per replica 2 | 5.66% | 254244 | 11.3% | 12.8% | - |
| queue-length | messages per replica 3 | 9.76% | 256072 | 17.3% | 6.90% | - |
| queue-length | messages per replica 5 | 14.7% | 236288 | 23.0% | 3.45% | - |
| queue-length | messages per replica 10 | 19.5% | 187077 | 32.1% | 2.76% | - |
| queue-length | messages per replica 20 | 23.5% | 138333 | 45.0% | 1.03% | - |
| queue-length | messages per replica 50 | 33.8% | 88589 | 66.2% | 0.34% | - |
| cpu | target utilization 0.3 | 3.06% | 289639 | 3.87% | 36.9% | - |
| cpu | target utilization 0.4 | 3.53% | 223502 | 5.43% | 30.7% | - |
| cpu | target utilization 0.5 | 4.32% | 179484 | 7.66% | 23.4% | - |
| cpu | target utilization 0.6 | 5.31% | 150947 | 9.69% | 19.0% | - |
| cpu | target utilization 0.7 | 6.89% | 128407 | 13.8% | 14.8% | - |
| cpu | target utilization 0.8 | 9.11% | 109668 | 18.6% | 13.1% | - |
| cpu | target utilization 0.9 | 11.6% | 94783 | 26.6% | 9.66% | - |
| fixed | pool / busiest-minute load 0.5 | 61.8% | 248544 | 17.8% | 11.0% | - |
| fixed | pool / busiest-minute load 0.75 | 49.5% | 366120 | 4.04% | 35.9% | - |
| fixed | pool / busiest-minute load 1 | 41.5% | 485712 | 0% | 63.8% | - |
| fixed | pool / busiest-minute load 1.25 | 37.0% | 604224 | 0% | 76.6% | - |
| fixed | pool / busiest-minute load 1.5 | 29.2% | 723240 | 0% | 87.2% | - |
| fixed | pool / busiest-minute load 2 | 17.0% | 960552 | 0% | 92.1% | - |
| fixed | pool / busiest-minute load 3 | 5.93% | 1435536 | 0% | 97.9% | - |
| erlang-c | late fraction asked 0.1 | 14.0% | 105640 | 20.4% | 8.62% | 33.8% |
| erlang-c | late fraction asked 0.05 | 13.9% | 107318 | 20.0% | 9.66% | 24.1% |
| erlang-c | late fraction asked 0.02 | 13.7% | 109405 | 19.5% | 11.4% | 15.9% |
| erlang-c | late fraction asked 0.01 | 13.6% | 111054 | 18.8% | 11.7% | 11.7% |
| erlang-c | late fraction asked 0.005 | 13.5% | 112557 | 18.1% | 12.1% | 9.66% |
| erlang-c | late fraction asked 0.002 | 13.4% | 114591 | 17.9% | 12.4% | 4.48% |
| erlang-c | late fraction asked 0.001 | 13.5% | 116060 | 18.0% | 12.4% | 3.10% |
| wait-slo | late fraction asked 0.1 | 5.94% | 135613 | 8.94% | 15.9% | 51.7% |
| wait-slo | late fraction asked 0.05 | 5.90% | 136991 | 8.72% | 16.2% | 38.3% |
| wait-slo | late fraction asked 0.02 | 5.83% | 138988 | 8.37% | 17.2% | 24.1% |
| wait-slo | late fraction asked 0.01 | 5.79% | 140517 | 8.00% | 17.9% | 17.9% |
| wait-slo | late fraction asked 0.005 | 5.79% | 142080 | 7.74% | 19.3% | 14.5% |
| wait-slo | late fraction asked 0.002 | 5.75% | 144304 | 7.58% | 20.0% | 8.62% |
| wait-slo | late fraction asked 0.001 | 5.72% | 145978 | 7.51% | 20.0% | 6.90% |
| variability-only | late fraction asked 0.1 | 11.8% | 107824 | 18.1% | 11.4% | 35.9% |
| variability-only | late fraction asked 0.05 | 11.4% | 110091 | 17.6% | 12.1% | 28.3% |
| variability-only | late fraction asked 0.02 | 11.1% | 113178 | 17.4% | 13.1% | 17.9% |
| variability-only | late fraction asked 0.01 | 10.9% | 115368 | 15.8% | 13.1% | 13.1% |
| variability-only | late fraction asked 0.005 | 10.7% | 117571 | 15.4% | 14.1% | 11.0% |
| variability-only | late fraction asked 0.002 | 10.5% | 120500 | 15.4% | 15.5% | 6.90% |
| variability-only | late fraction asked 0.001 | 10.3% | 122656 | 15.4% | 15.9% | 4.83% |
| backlog-only | late fraction asked 0.1 | 6.04% | 135048 | 9.55% | 14.8% | 51.0% |
| backlog-only | late fraction asked 0.05 | 6.03% | 136113 | 9.41% | 15.2% | 37.9% |
| backlog-only | late fraction asked 0.02 | 6.01% | 137485 | 8.37% | 16.9% | 21.0% |
| backlog-only | late fraction asked 0.01 | 6.00% | 138635 | 8.14% | 17.2% | 17.2% |
| backlog-only | late fraction asked 0.005 | 5.99% | 139654 | 8.00% | 16.9% | 12.8% |
| backlog-only | late fraction asked 0.002 | 5.98% | 141151 | 7.90% | 17.9% | 6.90% |
| backlog-only | late fraction asked 0.001 | 5.97% | 142242 | 7.90% | 17.9% | 5.17% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 1.14; wait-slo 0.83; variability-only 1.04; backlog-only 0.84;

## Scenario execution-noise

each execution time multiplied by a mean-1 lognormal factor (sigma 1): the trace's percentiles are of 30-second averages, so single executions vary more.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | variability-only: late at same cost | variability-only: cost for same late | backlog-only: late at same cost | backlog-only: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 2.47% | 122839 | 4.77% | 134151 (+9.2%) | 3.67% | 156776 (+27.6%) | - | - | - | - | 7.01% | - | 2.55% | - |
| 5.00% | 2.44% | 125322 | 4.30% | 134299 (+7.2%) | 3.54% | 158206 (+26.2%) | - | - | - | - | 6.85% | - | 2.51% | - |
| 2.00% | 2.40% | 128676 | 3.75% | 134480 (+4.5%) | 3.40% | 159952 (+24.3%) | - | - | - | - | 6.66% | - | - | - |
| 1.00% | 2.38% | 131246 | 3.17% | 134620 (+2.6%) | 3.30% | 161302 (+22.9%) | - | - | - | - | - | - | - | - |
| 0.50% | 2.33% | 133777 | 2.55% | 134847 (+0.8%) | 3.20% | 163491 (+22.2%) | - | - | - | - | - | - | - | - |
| 0.20% | 2.28% | 137193 | 1.91% | 135093 (-1.5%) | 3.07% | 165865 (+20.9%) | - | - | - | - | - | - | - | - |
| 0.10% | 2.25% | 139768 | 1.53% | 135232 (-3.2%) | 2.97% | 167214 (+19.6%) | - | - | - | - | - | - | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.83% | 145262 | 0% | 76.9% | - |
| queue-length | messages per replica 2 | 1.04% | 145802 | 0.43% | 56.9% | - |
| queue-length | messages per replica 3 | 1.50% | 139998 | 0.93% | 50.3% | - |
| queue-length | messages per replica 5 | 3.57% | 129873 | 2.43% | 37.6% | - |
| queue-length | messages per replica 10 | 7.92% | 110584 | 9.43% | 25.2% | - |
| queue-length | messages per replica 20 | 14.7% | 90894 | 27.2% | 15.5% | - |
| queue-length | messages per replica 50 | 25.9% | 72573 | 64.1% | 9.66% | - |
| cpu | target utilization 0.3 | 0.82% | 314021 | 0.068% | 70.3% | - |
| cpu | target utilization 0.4 | 1.00% | 255236 | 0.17% | 65.9% | - |
| cpu | target utilization 0.5 | 1.64% | 217235 | 0.71% | 55.2% | - |
| cpu | target utilization 0.6 | 2.00% | 180472 | 0.98% | 51.4% | - |
| cpu | target utilization 0.7 | 2.63% | 150001 | 1.58% | 41.7% | - |
| cpu | target utilization 0.8 | 3.60% | 123852 | 3.02% | 28.6% | - |
| cpu | target utilization 0.9 | 5.23% | 103780 | 7.03% | 19.0% | - |
| fixed | pool / busiest-minute load 0.5 | 61.8% | 248544 | 17.4% | 12.8% | - |
| fixed | pool / busiest-minute load 0.75 | 49.8% | 366120 | 3.83% | 33.1% | - |
| fixed | pool / busiest-minute load 1 | 41.7% | 485712 | 0% | 64.1% | - |
| fixed | pool / busiest-minute load 1.25 | 37.0% | 604224 | 0% | 76.6% | - |
| fixed | pool / busiest-minute load 1.5 | 29.4% | 723240 | 0% | 85.9% | - |
| fixed | pool / busiest-minute load 2 | 16.8% | 960552 | 0% | 92.8% | - |
| fixed | pool / busiest-minute load 3 | 5.94% | 1435536 | 0% | 97.6% | - |
| erlang-c | late fraction asked 0.1 | 10.7% | 104304 | 16.4% | 6.55% | 38.3% |
| erlang-c | late fraction asked 0.05 | 10.6% | 105967 | 15.7% | 8.28% | 26.2% |
| erlang-c | late fraction asked 0.02 | 10.6% | 108111 | 14.4% | 9.31% | 13.8% |
| erlang-c | late fraction asked 0.01 | 10.4% | 109693 | 14.2% | 10.3% | 10.3% |
| erlang-c | late fraction asked 0.005 | 10.3% | 111240 | 13.6% | 11.0% | 7.24% |
| erlang-c | late fraction asked 0.002 | 10.2% | 113247 | 12.9% | 11.7% | 5.52% |
| erlang-c | late fraction asked 0.001 | 10.2% | 114740 | 12.6% | 12.8% | 3.45% |
| wait-slo | late fraction asked 0.1 | 2.47% | 122839 | 4.08% | 24.5% | 69.0% |
| wait-slo | late fraction asked 0.05 | 2.44% | 125322 | 3.49% | 25.5% | 56.2% |
| wait-slo | late fraction asked 0.02 | 2.40% | 128676 | 3.26% | 29.7% | 40.7% |
| wait-slo | late fraction asked 0.01 | 2.38% | 131246 | 3.18% | 30.7% | 30.7% |
| wait-slo | late fraction asked 0.005 | 2.33% | 133777 | 3.02% | 32.8% | 23.8% |
| wait-slo | late fraction asked 0.002 | 2.28% | 137193 | 2.68% | 34.5% | 14.8% |
| wait-slo | late fraction asked 0.001 | 2.25% | 139768 | 2.62% | 34.5% | 13.1% |
| variability-only | late fraction asked 0.1 | 8.14% | 109991 | 13.6% | 8.62% | 43.1% |
| variability-only | late fraction asked 0.05 | 7.78% | 113274 | 12.5% | 10.7% | 33.8% |
| variability-only | late fraction asked 0.02 | 7.33% | 117484 | 11.8% | 14.8% | 24.1% |
| variability-only | late fraction asked 0.01 | 7.18% | 120510 | 10.5% | 16.2% | 16.2% |
| variability-only | late fraction asked 0.005 | 6.97% | 123510 | 9.98% | 19.0% | 11.7% |
| variability-only | late fraction asked 0.002 | 6.72% | 127407 | 8.91% | 22.4% | 7.59% |
| variability-only | late fraction asked 0.001 | 6.59% | 130304 | 8.55% | 23.8% | 5.52% |
| backlog-only | late fraction asked 0.1 | 2.57% | 119540 | 4.47% | 21.7% | 67.9% |
| backlog-only | late fraction asked 0.05 | 2.57% | 120771 | 4.18% | 22.8% | 54.1% |
| backlog-only | late fraction asked 0.02 | 2.56% | 122422 | 3.75% | 23.8% | 36.6% |
| backlog-only | late fraction asked 0.01 | 2.52% | 123695 | 3.64% | 24.8% | 24.8% |
| backlog-only | late fraction asked 0.005 | 2.52% | 124943 | 3.47% | 27.2% | 17.9% |
| backlog-only | late fraction asked 0.002 | 2.51% | 126575 | 3.36% | 28.3% | 12.1% |
| backlog-only | late fraction asked 0.001 | 2.50% | 127830 | 3.34% | 29.3% | 9.66% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 1.02; wait-slo 0.64; variability-only 0.88; backlog-only 0.66;

## Scenario bursty

each minute's messages all arrive in its first second.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late | variability-only: late at same cost | variability-only: cost for same late | backlog-only: late at same cost | backlog-only: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 6.68% | 148005 | 13.7% | - | 6.97% | 152578 (+3.1%) | - | - | - | - | - | - | 6.75% | - |
| 5.00% | 6.65% | 149157 | 13.6% | - | 6.89% | 153063 (+2.6%) | - | - | - | - | - | - | 6.74% | - |
| 2.00% | 6.61% | 150866 | 13.5% | - | 6.78% | 153613 (+1.8%) | - | - | - | - | - | - | 6.73% | - |
| 1.00% | 6.58% | 152182 | 13.4% | - | 6.70% | 154065 (+1.2%) | - | - | - | - | - | - | 6.72% | - |
| 0.50% | 6.55% | 153483 | 13.3% | - | 6.62% | 154536 (+0.7%) | - | - | - | - | - | - | 6.71% | - |
| 0.20% | 6.52% | 155314 | 13.1% | - | 6.51% | 155020 (-0.2%) | - | - | - | - | - | - | - | - |
| 0.10% | 6.49% | 156759 | 13.0% | - | 6.42% | 155529 (-0.8%) | - | - | - | - | - | - | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 7.51% | 218211 | 7.74% | 14.5% | - |
| queue-length | messages per replica 2 | 10.6% | 190203 | 11.9% | 2.41% | - |
| queue-length | messages per replica 3 | 11.9% | 175516 | 15.5% | 1.72% | - |
| queue-length | messages per replica 5 | 12.9% | 157599 | 19.9% | 1.38% | - |
| queue-length | messages per replica 10 | 15.3% | 131056 | 30.7% | 0.69% | - |
| queue-length | messages per replica 20 | 20.7% | 105862 | 43.8% | 0.34% | - |
| queue-length | messages per replica 50 | 28.6% | 79222 | 71.8% | 0% | - |
| cpu | target utilization 0.3 | 2.82% | 400212 | 2.12% | 40.7% | - |
| cpu | target utilization 0.4 | 3.15% | 324171 | 3.06% | 37.2% | - |
| cpu | target utilization 0.5 | 3.91% | 272628 | 4.57% | 28.6% | - |
| cpu | target utilization 0.6 | 4.45% | 227092 | 5.96% | 24.5% | - |
| cpu | target utilization 0.7 | 5.26% | 189195 | 6.77% | 18.3% | - |
| cpu | target utilization 0.8 | 6.42% | 156715 | 9.55% | 14.8% | - |
| cpu | target utilization 0.9 | 8.21% | 130654 | 14.0% | 10.0% | - |
| fixed | pool / busiest-minute load 0.5 | 68.1% | 248544 | 34.4% | 3.10% | - |
| fixed | pool / busiest-minute load 0.75 | 56.5% | 366120 | 18.6% | 8.97% | - |
| fixed | pool / busiest-minute load 1 | 47.1% | 485712 | 9.12% | 19.0% | - |
| fixed | pool / busiest-minute load 1.25 | 41.3% | 604224 | 4.16% | 32.1% | - |
| fixed | pool / busiest-minute load 1.5 | 33.8% | 723240 | 1.90% | 43.8% | - |
| fixed | pool / busiest-minute load 2 | 20.3% | 960552 | 0.15% | 67.9% | - |
| fixed | pool / busiest-minute load 3 | 7.99% | 1435536 | 0% | 90.0% | - |
| erlang-c | late fraction asked 0.1 | 34.2% | 103961 | 32.8% | 1.03% | 11.4% |
| erlang-c | late fraction asked 0.05 | 33.8% | 105565 | 31.6% | 1.38% | 6.90% |
| erlang-c | late fraction asked 0.02 | 33.6% | 107609 | 31.5% | 1.38% | 4.14% |
| erlang-c | late fraction asked 0.01 | 33.5% | 109168 | 31.3% | 3.45% | 3.45% |
| erlang-c | late fraction asked 0.005 | 33.4% | 110655 | 31.2% | 3.79% | 1.72% |
| erlang-c | late fraction asked 0.002 | 33.1% | 112701 | 30.7% | 3.79% | 0.69% |
| erlang-c | late fraction asked 0.001 | 33.0% | 114117 | 29.9% | 3.79% | 0.34% |
| wait-slo | late fraction asked 0.1 | 6.68% | 148005 | 9.31% | 5.17% | 51.7% |
| wait-slo | late fraction asked 0.05 | 6.65% | 149157 | 9.18% | 5.86% | 34.1% |
| wait-slo | late fraction asked 0.02 | 6.61% | 150866 | 9.14% | 6.21% | 15.5% |
| wait-slo | late fraction asked 0.01 | 6.58% | 152182 | 9.01% | 7.24% | 7.24% |
| wait-slo | late fraction asked 0.005 | 6.55% | 153483 | 8.99% | 7.59% | 2.41% |
| wait-slo | late fraction asked 0.002 | 6.52% | 155314 | 8.96% | 8.28% | 1.38% |
| wait-slo | late fraction asked 0.001 | 6.49% | 156759 | 8.85% | 8.62% | 0.34% |
| variability-only | late fraction asked 0.1 | 31.0% | 106198 | 30.5% | 1.03% | 15.5% |
| variability-only | late fraction asked 0.05 | 30.1% | 108447 | 29.5% | 1.03% | 7.24% |
| variability-only | late fraction asked 0.02 | 28.9% | 111436 | 28.4% | 1.72% | 3.45% |
| variability-only | late fraction asked 0.01 | 28.2% | 113627 | 28.1% | 2.76% | 2.76% |
| variability-only | late fraction asked 0.005 | 27.7% | 115763 | 27.4% | 2.76% | 1.38% |
| variability-only | late fraction asked 0.002 | 26.9% | 118609 | 26.0% | 3.45% | 1.03% |
| variability-only | late fraction asked 0.001 | 26.3% | 120708 | 25.0% | 4.14% | 0.34% |
| backlog-only | late fraction asked 0.1 | 6.75% | 147674 | 9.54% | 5.17% | 51.0% |
| backlog-only | late fraction asked 0.05 | 6.74% | 148708 | 9.26% | 5.52% | 32.8% |
| backlog-only | late fraction asked 0.02 | 6.73% | 150005 | 9.26% | 5.86% | 14.1% |
| backlog-only | late fraction asked 0.01 | 6.73% | 151081 | 9.18% | 7.24% | 7.24% |
| backlog-only | late fraction asked 0.005 | 6.72% | 152094 | 9.18% | 7.93% | 3.45% |
| backlog-only | late fraction asked 0.002 | 6.71% | 153519 | 9.18% | 7.93% | 1.03% |
| backlog-only | late fraction asked 0.001 | 6.70% | 154507 | 8.98% | 7.93% | 0.34% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 1.53; wait-slo 0.87; variability-only 1.45; backlog-only 0.88;

