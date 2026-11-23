# Benchmark: held-out set

306 queue-triggered functions of the Azure Functions 2019 trace, days 1-3, 225329267 messages. A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.

## Scenario main

30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 1.57% | 94520 | 3.15% | 106826 (+13.0%) | 2.76% | 148758 (+57.4%) | - | 413287 (+337.2%) | - | - |
| 5.00% | 1.56% | 95672 | 2.96% | 106840 (+11.7%) | 2.70% | 149709 (+56.5%) | - | 413312 (+332.0%) | - | - |
| 2.00% | 1.56% | 97264 | 2.71% | 106851 (+9.9%) | 2.61% | 150491 (+54.7%) | - | 413332 (+325.0%) | - | - |
| 1.00% | 1.56% | 98531 | 2.53% | 106856 (+8.4%) | 2.55% | 150784 (+53.0%) | - | 413340 (+319.5%) | - | - |
| 0.50% | 1.56% | 99824 | 2.36% | 106872 (+7.1%) | 2.49% | 151891 (+52.2%) | - | 413368 (+314.1%) | - | - |
| 0.20% | 1.56% | 101574 | 2.15% | 106878 (+5.2%) | 2.41% | 152325 (+50.0%) | - | 413379 (+307.0%) | - | - |
| 0.10% | 1.55% | 102886 | 2.00% | 106883 (+3.9%) | 2.35% | 152687 (+48.4%) | - | 413389 (+301.8%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.71% | 112522 | 0% | 83.7% | - |
| queue-length | messages per replica 2 | 0.83% | 109640 | 0.038% | 62.7% | - |
| queue-length | messages per replica 3 | 1.05% | 109408 | 0.12% | 58.8% | - |
| queue-length | messages per replica 5 | 1.65% | 106499 | 0.45% | 53.9% | - |
| queue-length | messages per replica 10 | 3.21% | 94154 | 3.28% | 41.5% | - |
| queue-length | messages per replica 20 | 4.92% | 77660 | 11.2% | 26.8% | - |
| queue-length | messages per replica 50 | 8.32% | 58606 | 38.3% | 18.6% | - |
| cpu | target utilization 0.3 | 1.20% | 257798 | 0.031% | 79.1% | - |
| cpu | target utilization 0.4 | 1.29% | 203941 | 0.093% | 75.5% | - |
| cpu | target utilization 0.5 | 1.50% | 169745 | 0.31% | 64.7% | - |
| cpu | target utilization 0.6 | 1.61% | 137878 | 0.49% | 60.1% | - |
| cpu | target utilization 0.7 | 1.87% | 114943 | 0.94% | 51.6% | - |
| cpu | target utilization 0.8 | 2.68% | 96065 | 1.68% | 39.9% | - |
| cpu | target utilization 0.9 | 3.59% | 80874 | 3.54% | 30.4% | - |
| fixed | pool / busiest-minute load 0.5 | 54.4% | 264312 | 3.80% | 28.8% | - |
| fixed | pool / busiest-minute load 0.75 | 12.1% | 389448 | 0% | 78.8% | - |
| fixed | pool / busiest-minute load 1 | 0.000% | 516744 | 0% | 99.7% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 641520 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 5.36% | 77622 | 6.81% | 20.9% | 57.8% |
| erlang-c | late fraction asked 0.05 | 5.32% | 79116 | 6.00% | 21.9% | 46.1% |
| erlang-c | late fraction asked 0.02 | 5.31% | 81008 | 5.26% | 23.5% | 33.0% |
| erlang-c | late fraction asked 0.01 | 5.29% | 82490 | 4.89% | 25.2% | 25.2% |
| erlang-c | late fraction asked 0.005 | 5.25% | 83882 | 4.27% | 26.1% | 20.3% |
| erlang-c | late fraction asked 0.002 | 5.23% | 85729 | 4.12% | 28.1% | 13.7% |
| erlang-c | late fraction asked 0.001 | 5.19% | 87079 | 3.95% | 29.4% | 10.1% |
| wait-slo | late fraction asked 0.1 | 1.57% | 94520 | 1.08% | 48.4% | 85.0% |
| wait-slo | late fraction asked 0.05 | 1.56% | 95672 | 1.02% | 50.0% | 74.8% |
| wait-slo | late fraction asked 0.02 | 1.56% | 97264 | 0.89% | 52.0% | 65.7% |
| wait-slo | late fraction asked 0.01 | 1.56% | 98531 | 0.86% | 54.6% | 54.6% |
| wait-slo | late fraction asked 0.005 | 1.56% | 99824 | 0.78% | 55.6% | 43.1% |
| wait-slo | late fraction asked 0.002 | 1.56% | 101574 | 0.72% | 56.2% | 31.4% |
| wait-slo | late fraction asked 0.001 | 1.55% | 102886 | 0.72% | 58.5% | 27.5% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.80; wait-slo 0.60;

## Scenario wait-10s

10 s wait target.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 2.16% | 141943 | - | 111318 (-21.6%) | 2.23% | 148995 (+5.0%) | - | 434860 (+206.4%) | - | - |
| 5.00% | 2.14% | 142590 | - | 111381 (-21.9%) | 2.22% | 150956 (+5.9%) | - | 435073 (+205.1%) | - | - |
| 2.00% | 2.12% | 143654 | - | 111458 (-22.4%) | 2.21% | 153311 (+6.7%) | - | 435329 (+203.0%) | - | - |
| 1.00% | 2.10% | 144567 | - | 111519 (-22.9%) | 2.20% | 155183 (+7.3%) | - | 435532 (+201.3%) | - | - |
| 0.50% | 2.08% | 145544 | - | 111577 (-23.3%) | 2.19% | 156973 (+7.9%) | - | 435727 (+199.4%) | - | - |
| 0.20% | 2.06% | 147078 | - | 111667 (-24.1%) | 2.18% | 159710 (+8.6%) | - | 436024 (+196.5%) | - | - |
| 0.10% | 2.04% | 148196 | - | 111708 (-24.6%) | 2.16% | 160982 (+8.6%) | - | 436162 (+194.3%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 1.83% | 112522 | 3.17% | 35.9% | - |
| queue-length | messages per replica 2 | 2.71% | 109640 | 7.30% | 21.2% | - |
| queue-length | messages per replica 3 | 5.38% | 109408 | 10.4% | 10.8% | - |
| queue-length | messages per replica 5 | 9.60% | 106499 | 15.5% | 3.92% | - |
| queue-length | messages per replica 10 | 13.3% | 94154 | 24.8% | 3.27% | - |
| queue-length | messages per replica 20 | 15.5% | 77660 | 38.3% | 2.94% | - |
| queue-length | messages per replica 50 | 23.2% | 58606 | 61.2% | 2.29% | - |
| cpu | target utilization 0.3 | 1.60% | 257798 | 0.76% | 55.9% | - |
| cpu | target utilization 0.4 | 1.70% | 203941 | 1.10% | 48.0% | - |
| cpu | target utilization 0.5 | 1.97% | 169745 | 1.68% | 35.9% | - |
| cpu | target utilization 0.6 | 2.27% | 137878 | 2.45% | 27.1% | - |
| cpu | target utilization 0.7 | 2.79% | 114943 | 3.92% | 21.9% | - |
| cpu | target utilization 0.8 | 3.63% | 96065 | 6.35% | 16.7% | - |
| cpu | target utilization 0.9 | 4.95% | 80874 | 10.7% | 9.48% | - |
| fixed | pool / busiest-minute load 0.5 | 56.8% | 264312 | 9.53% | 10.5% | - |
| fixed | pool / busiest-minute load 0.75 | 13.9% | 389448 | 1.29% | 47.4% | - |
| fixed | pool / busiest-minute load 1 | 0.075% | 516744 | 0% | 95.8% | - |
| fixed | pool / busiest-minute load 1.25 | 0.001% | 641520 | 0% | 99.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0.000% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0.000% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 9.65% | 81315 | 13.5% | 5.23% | 42.2% |
| erlang-c | late fraction asked 0.05 | 9.40% | 83840 | 11.6% | 6.86% | 27.8% |
| erlang-c | late fraction asked 0.02 | 9.18% | 87017 | 10.6% | 7.84% | 15.0% |
| erlang-c | late fraction asked 0.01 | 9.01% | 89400 | 9.59% | 10.1% | 10.1% |
| erlang-c | late fraction asked 0.005 | 8.92% | 91729 | 8.85% | 11.8% | 6.54% |
| erlang-c | late fraction asked 0.002 | 8.77% | 94655 | 8.04% | 13.4% | 3.27% |
| erlang-c | late fraction asked 0.001 | 8.63% | 96816 | 7.61% | 14.7% | 1.63% |
| wait-slo | late fraction asked 0.1 | 2.16% | 141943 | 3.42% | 27.5% | 73.9% |
| wait-slo | late fraction asked 0.05 | 2.14% | 142590 | 2.85% | 30.7% | 62.4% |
| wait-slo | late fraction asked 0.02 | 2.12% | 143654 | 2.42% | 33.3% | 43.8% |
| wait-slo | late fraction asked 0.01 | 2.10% | 144567 | 2.28% | 35.0% | 35.0% |
| wait-slo | late fraction asked 0.005 | 2.08% | 145544 | 2.19% | 35.9% | 26.5% |
| wait-slo | late fraction asked 0.002 | 2.06% | 147078 | 1.89% | 36.9% | 18.3% |
| wait-slo | late fraction asked 0.001 | 2.04% | 148196 | 1.72% | 39.2% | 14.4% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.96; wait-slo 0.62;

## Scenario wait-120s

120 s wait target.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 0.001% | 78839 | 0.78% | 110161 (+39.7%) | - | 117350 (+48.8%) | - | 1123879 (+1325.5%) | - | - |
| 5.00% | 0.001% | 79377 | 0.77% | 110166 (+38.8%) | - | 117394 (+47.9%) | - | 1124742 (+1317.0%) | - | - |
| 2.00% | 0.001% | 80134 | 0.76% | 110178 (+37.5%) | - | 117501 (+46.6%) | - | 1126841 (+1306.2%) | - | - |
| 1.00% | 0.001% | 80709 | 0.74% | 110196 (+36.5%) | - | 117656 (+45.8%) | - | 1129883 (+1299.9%) | - | - |
| 0.50% | 0.001% | 81292 | 0.73% | 110206 (+35.6%) | 0.42% | 117745 (+44.8%) | - | 1131630 (+1292.0%) | - | - |
| 0.20% | 0.001% | 82085 | 0.72% | 110221 (+34.3%) | 0.37% | 117875 (+43.6%) | - | 1134165 (+1281.7%) | - | - |
| 0.10% | 0.001% | 82686 | 0.71% | 110229 (+33.3%) | 0.35% | 117938 (+42.6%) | - | 1135398 (+1273.2%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0% | 112522 | 0% | 100.0% | - |
| queue-length | messages per replica 2 | 0.004% | 109640 | 0% | 95.8% | - |
| queue-length | messages per replica 3 | 0.032% | 109408 | 0% | 91.2% | - |
| queue-length | messages per replica 5 | 0.097% | 106499 | 0% | 88.6% | - |
| queue-length | messages per replica 10 | 0.53% | 94154 | 0% | 75.8% | - |
| queue-length | messages per replica 20 | 0.81% | 77660 | 0% | 68.6% | - |
| queue-length | messages per replica 50 | 1.35% | 58606 | 0.004% | 58.2% | - |
| cpu | target utilization 0.3 | 0% | 257798 | 0% | 100.0% | - |
| cpu | target utilization 0.4 | 0% | 203941 | 0% | 100.0% | - |
| cpu | target utilization 0.5 | 0% | 169745 | 0% | 100.0% | - |
| cpu | target utilization 0.6 | 0% | 137878 | 0% | 100.0% | - |
| cpu | target utilization 0.7 | 0.002% | 114943 | 0% | 99.7% | - |
| cpu | target utilization 0.8 | 0.060% | 96065 | 0% | 94.1% | - |
| cpu | target utilization 0.9 | 0.44% | 80874 | 0% | 81.4% | - |
| fixed | pool / busiest-minute load 0.5 | 51.6% | 264312 | 0% | 67.0% | - |
| fixed | pool / busiest-minute load 0.75 | 9.83% | 389448 | 0% | 94.1% | - |
| fixed | pool / busiest-minute load 1 | 0% | 516744 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.25 | 0% | 641520 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 0.029% | 74497 | 0% | 90.8% | 98.4% |
| erlang-c | late fraction asked 0.05 | 0.028% | 75103 | 0% | 91.2% | 96.7% |
| erlang-c | late fraction asked 0.02 | 0.027% | 75892 | 0% | 91.2% | 94.1% |
| erlang-c | late fraction asked 0.01 | 0.027% | 76502 | 0% | 91.8% | 91.8% |
| erlang-c | late fraction asked 0.005 | 0.027% | 77115 | 0% | 91.8% | 89.5% |
| erlang-c | late fraction asked 0.002 | 0.026% | 77883 | 0% | 92.2% | 86.9% |
| erlang-c | late fraction asked 0.001 | 0.026% | 78490 | 0% | 92.2% | 84.0% |
| wait-slo | late fraction asked 0.1 | 0.001% | 78839 | 0% | 98.7% | 100.0% |
| wait-slo | late fraction asked 0.05 | 0.001% | 79377 | 0% | 98.7% | 100.0% |
| wait-slo | late fraction asked 0.02 | 0.001% | 80134 | 0% | 98.7% | 99.3% |
| wait-slo | late fraction asked 0.01 | 0.001% | 80709 | 0% | 98.7% | 98.7% |
| wait-slo | late fraction asked 0.005 | 0.001% | 81292 | 0% | 98.7% | 96.1% |
| wait-slo | late fraction asked 0.002 | 0.001% | 82085 | 0% | 98.7% | 93.5% |
| wait-slo | late fraction asked 0.001 | 0.001% | 82686 | 0% | 98.7% | 90.5% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 1.56; wait-slo 2.91;

## Scenario pod-start-60s

pods ready 60 s after creation (slow image pull or start-up).

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 2.33% | 202660 | 9.27% | 197364 (-2.6%) | 2.47% | 216475 (+6.8%) | - | 408675 (+101.7%) | - | - |
| 5.00% | 2.32% | 201931 | 9.84% | 197032 (-2.4%) | 2.48% | 216850 (+7.4%) | - | 408694 (+102.4%) | - | - |
| 2.00% | 2.32% | 200801 | 10.8% | 197157 (-1.8%) | 2.49% | 216710 (+7.9%) | - | 408687 (+103.5%) | - | - |
| 1.00% | 2.32% | 200377 | 11.2% | 196836 (-1.8%) | 2.49% | 217072 (+8.3%) | - | 408705 (+104.0%) | - | - |
| 0.50% | 2.32% | 200023 | 11.5% | 196390 (-1.8%) | 2.50% | 217577 (+8.8%) | - | 408730 (+104.3%) | - | - |
| 0.20% | 2.32% | 199764 | 11.7% | 196358 (-1.7%) | 2.50% | 217612 (+8.9%) | - | 408732 (+104.6%) | - | - |
| 0.10% | 2.31% | 199684 | 11.8% | 196087 (-1.8%) | 2.50% | 217919 (+9.1%) | - | 408747 (+104.7%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 2.02% | 167784 | 3.07% | 36.3% | - |
| queue-length | messages per replica 2 | 2.57% | 218422 | 6.38% | 25.2% | - |
| queue-length | messages per replica 3 | 5.10% | 238454 | 11.8% | 15.4% | - |
| queue-length | messages per replica 5 | 11.0% | 233498 | 16.7% | 5.88% | - |
| queue-length | messages per replica 10 | 16.0% | 195919 | 21.7% | 4.90% | - |
| queue-length | messages per replica 20 | 17.9% | 148816 | 28.2% | 4.58% | - |
| queue-length | messages per replica 50 | 20.4% | 93037 | 41.7% | 3.92% | - |
| cpu | target utilization 0.3 | 2.23% | 226688 | 1.38% | 46.7% | - |
| cpu | target utilization 0.4 | 2.80% | 172924 | 2.23% | 37.9% | - |
| cpu | target utilization 0.5 | 3.34% | 137049 | 3.63% | 32.0% | - |
| cpu | target utilization 0.6 | 3.74% | 114240 | 4.63% | 28.1% | - |
| cpu | target utilization 0.7 | 4.26% | 97305 | 6.79% | 23.5% | - |
| cpu | target utilization 0.8 | 5.42% | 83724 | 9.63% | 19.6% | - |
| cpu | target utilization 0.9 | 6.86% | 72894 | 14.3% | 14.4% | - |
| fixed | pool / busiest-minute load 0.5 | 54.4% | 264312 | 3.80% | 28.8% | - |
| fixed | pool / busiest-minute load 0.75 | 12.1% | 389448 | 0% | 78.8% | - |
| fixed | pool / busiest-minute load 1 | 0.000% | 516744 | 0% | 99.7% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 641520 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 7.21% | 78541 | 10.8% | 12.1% | 49.0% |
| erlang-c | late fraction asked 0.05 | 7.18% | 80081 | 9.78% | 12.1% | 35.3% |
| erlang-c | late fraction asked 0.02 | 7.11% | 81967 | 9.08% | 12.1% | 19.3% |
| erlang-c | late fraction asked 0.01 | 7.09% | 83468 | 8.58% | 13.1% | 13.1% |
| erlang-c | late fraction asked 0.005 | 7.05% | 84897 | 8.46% | 13.4% | 9.15% |
| erlang-c | late fraction asked 0.002 | 7.02% | 86738 | 8.38% | 13.7% | 5.56% |
| erlang-c | late fraction asked 0.001 | 6.98% | 88108 | 8.02% | 14.1% | 2.61% |
| wait-slo | late fraction asked 0.1 | 2.33% | 202660 | 3.07% | 32.0% | 73.9% |
| wait-slo | late fraction asked 0.05 | 2.32% | 201931 | 2.84% | 32.4% | 62.4% |
| wait-slo | late fraction asked 0.02 | 2.32% | 200801 | 2.56% | 34.3% | 44.1% |
| wait-slo | late fraction asked 0.01 | 2.32% | 200377 | 2.39% | 35.6% | 35.6% |
| wait-slo | late fraction asked 0.005 | 2.32% | 200023 | 2.27% | 34.6% | 29.1% |
| wait-slo | late fraction asked 0.002 | 2.32% | 199764 | 2.20% | 36.3% | 21.9% |
| wait-slo | late fraction asked 0.001 | 2.31% | 199684 | 2.04% | 36.3% | 16.7% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.89; wait-slo 0.64;

## Scenario execution-noise

each execution time multiplied by a mean-1 lognormal factor (sigma 1): the trace's percentiles are of 30-second averages, so single executions vary more.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 1.56% | 95745 | 2.85% | 105561 (+10.3%) | 2.50% | 131081 (+36.9%) | - | 437858 (+357.3%) | - | - |
| 5.00% | 1.56% | 97400 | 2.58% | 105616 (+8.4%) | 2.42% | 131538 (+35.0%) | - | 437937 (+349.6%) | - | - |
| 2.00% | 1.55% | 99640 | 2.25% | 105658 (+6.0%) | 2.31% | 132193 (+32.7%) | - | 438050 (+339.6%) | - | - |
| 1.00% | 1.55% | 101377 | 2.02% | 105675 (+4.2%) | 2.23% | 132614 (+30.8%) | - | 438122 (+332.2%) | - | - |
| 0.50% | 1.54% | 103167 | 1.81% | 105699 (+2.5%) | 2.15% | 133207 (+29.1%) | - | 438224 (+324.8%) | - | - |
| 0.20% | 1.54% | 105549 | 1.57% | 105710 (+0.2%) | 2.05% | 133481 (+26.5%) | - | 438271 (+315.2%) | - | - |
| 0.10% | 1.53% | 107379 | 1.14% | 105720 (-1.5%) | 1.98% | 133717 (+24.5%) | - | 438312 (+308.2%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.58% | 111537 | 0% | 85.6% | - |
| queue-length | messages per replica 2 | 0.68% | 109597 | 0.10% | 63.7% | - |
| queue-length | messages per replica 3 | 0.90% | 108705 | 0.21% | 57.5% | - |
| queue-length | messages per replica 5 | 1.56% | 105639 | 0.69% | 52.9% | - |
| queue-length | messages per replica 10 | 3.21% | 93774 | 3.82% | 37.9% | - |
| queue-length | messages per replica 20 | 4.85% | 77381 | 10.9% | 24.8% | - |
| queue-length | messages per replica 50 | 8.29% | 58911 | 36.2% | 17.3% | - |
| cpu | target utilization 0.3 | 1.02% | 251515 | 0.039% | 77.8% | - |
| cpu | target utilization 0.4 | 1.16% | 198282 | 0.11% | 73.9% | - |
| cpu | target utilization 0.5 | 1.43% | 164196 | 0.27% | 66.3% | - |
| cpu | target utilization 0.6 | 1.53% | 134039 | 0.47% | 61.1% | - |
| cpu | target utilization 0.7 | 1.79% | 112307 | 0.84% | 52.6% | - |
| cpu | target utilization 0.8 | 2.57% | 94311 | 1.66% | 38.6% | - |
| cpu | target utilization 0.9 | 3.53% | 79823 | 3.83% | 25.2% | - |
| fixed | pool / busiest-minute load 0.5 | 54.7% | 264312 | 4.01% | 27.1% | - |
| fixed | pool / busiest-minute load 0.75 | 12.1% | 389448 | 0% | 79.1% | - |
| fixed | pool / busiest-minute load 1 | 0.056% | 516744 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 641520 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0.000% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 6.05% | 78003 | 9.02% | 12.1% | 52.3% |
| erlang-c | late fraction asked 0.05 | 6.02% | 79499 | 8.46% | 13.1% | 35.3% |
| erlang-c | late fraction asked 0.02 | 5.98% | 81454 | 7.81% | 13.7% | 22.9% |
| erlang-c | late fraction asked 0.01 | 5.95% | 82866 | 7.41% | 15.4% | 15.4% |
| erlang-c | late fraction asked 0.005 | 5.94% | 84270 | 6.90% | 16.7% | 8.50% |
| erlang-c | late fraction asked 0.002 | 5.88% | 86082 | 6.42% | 17.3% | 5.56% |
| erlang-c | late fraction asked 0.001 | 5.85% | 87420 | 5.89% | 18.3% | 3.92% |
| wait-slo | late fraction asked 0.1 | 1.56% | 95745 | 1.52% | 38.6% | 84.0% |
| wait-slo | late fraction asked 0.05 | 1.56% | 97400 | 1.38% | 39.9% | 74.8% |
| wait-slo | late fraction asked 0.02 | 1.55% | 99640 | 1.33% | 44.8% | 57.5% |
| wait-slo | late fraction asked 0.01 | 1.55% | 101377 | 1.20% | 46.1% | 46.1% |
| wait-slo | late fraction asked 0.005 | 1.54% | 103167 | 1.15% | 47.7% | 32.4% |
| wait-slo | late fraction asked 0.002 | 1.54% | 105549 | 1.04% | 48.7% | 22.9% |
| wait-slo | late fraction asked 0.001 | 1.53% | 107379 | 0.98% | 51.0% | 17.3% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.84; wait-slo 0.60;

## Scenario bursty

each minute's messages all arrive in its first second.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 3.27% | 130956 | 14.7% | - | 3.46% | 138357 (+5.7%) | - | 700762 (+435.1%) | - | - |
| 5.00% | 3.26% | 131908 | 14.7% | - | 3.44% | 138753 (+5.2%) | - | 700977 (+431.4%) | - | - |
| 2.00% | 3.24% | 133229 | 14.7% | - | 3.40% | 139417 (+4.6%) | - | 701337 (+426.4%) | - | - |
| 1.00% | 3.22% | 134245 | 14.7% | - | 3.37% | 140018 (+4.3%) | - | 701663 (+422.7%) | - | - |
| 0.50% | 3.21% | 135296 | 14.6% | - | 3.35% | 140690 (+4.0%) | - | 702027 (+418.9%) | - | - |
| 0.20% | 3.18% | 136657 | 14.6% | - | 3.31% | 141535 (+3.6%) | - | 702486 (+414.0%) | - | - |
| 0.10% | 3.17% | 137720 | 14.6% | - | 3.28% | 142006 (+3.1%) | - | 702742 (+410.3%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 11.9% | 191159 | 6.10% | 17.3% | - |
| queue-length | messages per replica 2 | 13.2% | 169289 | 10.4% | 3.92% | - |
| queue-length | messages per replica 3 | 13.8% | 157898 | 13.2% | 2.61% | - |
| queue-length | messages per replica 5 | 14.5% | 143621 | 16.3% | 1.96% | - |
| queue-length | messages per replica 10 | 14.9% | 122203 | 20.3% | 1.31% | - |
| queue-length | messages per replica 20 | 15.0% | 98703 | 25.0% | 0.65% | - |
| queue-length | messages per replica 50 | 16.8% | 70278 | 48.8% | 0.33% | - |
| cpu | target utilization 0.3 | 1.75% | 343656 | 0.91% | 51.6% | - |
| cpu | target utilization 0.4 | 1.92% | 271760 | 1.26% | 47.1% | - |
| cpu | target utilization 0.5 | 2.24% | 222153 | 2.10% | 34.0% | - |
| cpu | target utilization 0.6 | 2.48% | 182574 | 2.75% | 26.8% | - |
| cpu | target utilization 0.7 | 2.94% | 151501 | 3.98% | 22.9% | - |
| cpu | target utilization 0.8 | 3.59% | 126283 | 5.97% | 16.7% | - |
| cpu | target utilization 0.9 | 4.60% | 105333 | 8.69% | 11.4% | - |
| fixed | pool / busiest-minute load 0.5 | 62.8% | 264312 | 15.7% | 6.54% | - |
| fixed | pool / busiest-minute load 0.75 | 31.3% | 389448 | 4.87% | 19.9% | - |
| fixed | pool / busiest-minute load 1 | 16.5% | 516744 | 1.27% | 45.1% | - |
| fixed | pool / busiest-minute load 1.25 | 7.74% | 641520 | 0.38% | 62.7% | - |
| fixed | pool / busiest-minute load 1.5 | 1.22% | 768240 | 0.073% | 79.7% | - |
| fixed | pool / busiest-minute load 2 | 0.002% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 38.3% | 77638 | 26.6% | 0.65% | 15.4% |
| erlang-c | late fraction asked 0.05 | 38.1% | 79126 | 25.9% | 0.98% | 6.86% |
| erlang-c | late fraction asked 0.02 | 38.0% | 81038 | 24.6% | 0.98% | 2.61% |
| erlang-c | late fraction asked 0.01 | 37.9% | 82433 | 24.1% | 0.98% | 0.98% |
| erlang-c | late fraction asked 0.005 | 37.9% | 83819 | 23.7% | 1.96% | 0.65% |
| erlang-c | late fraction asked 0.002 | 37.8% | 85594 | 22.7% | 2.29% | 0.65% |
| erlang-c | late fraction asked 0.001 | 37.7% | 86912 | 22.3% | 2.29% | 0% |
| wait-slo | late fraction asked 0.1 | 3.27% | 130956 | 5.99% | 8.50% | 64.7% |
| wait-slo | late fraction asked 0.05 | 3.26% | 131908 | 5.74% | 9.48% | 46.4% |
| wait-slo | late fraction asked 0.02 | 3.24% | 133229 | 5.29% | 10.1% | 21.2% |
| wait-slo | late fraction asked 0.01 | 3.22% | 134245 | 5.15% | 10.8% | 10.8% |
| wait-slo | late fraction asked 0.005 | 3.21% | 135296 | 4.95% | 11.4% | 4.90% |
| wait-slo | late fraction asked 0.002 | 3.18% | 136657 | 4.78% | 12.1% | 1.63% |
| wait-slo | late fraction asked 0.001 | 3.17% | 137720 | 4.60% | 13.4% | 0.33% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 1.58; wait-slo 0.70;

## Scenario fresh-inputs

Prometheus scraped every 5 s, modelled as no staleness (the main scenario's one-sync staleness matches a 30 s scrape); KEDA's own queue scalers read the broker live in every scenario.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 0.77% | 89113 | 3.66% | 110940 (+24.5%) | 3.06% | - | - | 421524 (+373.0%) | - | - |
| 5.00% | 0.77% | 90362 | 3.54% | 110968 (+22.8%) | 2.99% | - | - | 421540 (+366.5%) | - | - |
| 2.00% | 0.77% | 92076 | 3.39% | 111017 (+20.6%) | 2.89% | - | - | 421569 (+357.9%) | - | - |
| 1.00% | 0.77% | 93426 | 3.27% | 111051 (+18.9%) | 2.82% | - | - | 421589 (+351.3%) | - | - |
| 0.50% | 0.77% | 94800 | 3.10% | 111092 (+17.2%) | 2.74% | - | - | 421613 (+344.7%) | - | - |
| 0.20% | 0.77% | 96635 | 2.81% | 111117 (+15.0%) | 2.65% | - | - | 421627 (+336.3%) | - | - |
| 0.10% | 0.77% | 98020 | 2.61% | 111112 (+13.4%) | 2.58% | - | - | 421624 (+330.1%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.71% | 112522 | 0% | 83.7% | - |
| queue-length | messages per replica 2 | 0.83% | 109640 | 0.038% | 62.7% | - |
| queue-length | messages per replica 3 | 1.05% | 109408 | 0.12% | 58.8% | - |
| queue-length | messages per replica 5 | 1.65% | 106499 | 0.45% | 53.9% | - |
| queue-length | messages per replica 10 | 3.21% | 94154 | 3.28% | 41.5% | - |
| queue-length | messages per replica 20 | 4.92% | 77660 | 11.2% | 26.8% | - |
| queue-length | messages per replica 50 | 8.32% | 58606 | 38.3% | 18.6% | - |
| cpu | target utilization 0.3 | 1.20% | 257798 | 0.031% | 79.1% | - |
| cpu | target utilization 0.4 | 1.29% | 203941 | 0.093% | 75.5% | - |
| cpu | target utilization 0.5 | 1.50% | 169745 | 0.31% | 64.7% | - |
| cpu | target utilization 0.6 | 1.61% | 137878 | 0.49% | 60.1% | - |
| cpu | target utilization 0.7 | 1.87% | 114943 | 0.94% | 51.6% | - |
| cpu | target utilization 0.8 | 2.68% | 96065 | 1.68% | 39.9% | - |
| cpu | target utilization 0.9 | 3.59% | 80874 | 3.54% | 30.4% | - |
| fixed | pool / busiest-minute load 0.5 | 54.4% | 264312 | 3.80% | 28.8% | - |
| fixed | pool / busiest-minute load 0.75 | 12.1% | 389448 | 0% | 78.8% | - |
| fixed | pool / busiest-minute load 1 | 0.000% | 516744 | 0% | 99.7% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 641520 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 4.51% | 77219 | 4.63% | 26.1% | 64.7% |
| erlang-c | late fraction asked 0.05 | 4.48% | 78716 | 3.95% | 28.4% | 53.3% |
| erlang-c | late fraction asked 0.02 | 4.43% | 80572 | 3.53% | 31.4% | 40.5% |
| erlang-c | late fraction asked 0.01 | 4.41% | 82041 | 3.41% | 31.7% | 31.7% |
| erlang-c | late fraction asked 0.005 | 4.38% | 83435 | 2.98% | 33.0% | 25.8% |
| erlang-c | late fraction asked 0.002 | 4.33% | 85309 | 2.59% | 35.6% | 19.3% |
| erlang-c | late fraction asked 0.001 | 4.31% | 86623 | 2.40% | 36.9% | 15.4% |
| wait-slo | late fraction asked 0.1 | 0.77% | 89113 | 0.20% | 72.5% | 92.5% |
| wait-slo | late fraction asked 0.05 | 0.77% | 90362 | 0.19% | 73.5% | 88.2% |
| wait-slo | late fraction asked 0.02 | 0.77% | 92076 | 0.16% | 74.5% | 81.4% |
| wait-slo | late fraction asked 0.01 | 0.77% | 93426 | 0.13% | 74.8% | 74.8% |
| wait-slo | late fraction asked 0.005 | 0.77% | 94800 | 0.14% | 74.8% | 69.0% |
| wait-slo | late fraction asked 0.002 | 0.77% | 96635 | 0.12% | 75.2% | 55.9% |
| wait-slo | late fraction asked 0.001 | 0.77% | 98020 | 0.12% | 76.5% | 48.0% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.76; wait-slo 0.59;

## Scenario fast-scale-up

no HPA scale-up rate limit (a KEDA scaleUp policy can set this) for every method.

### Same cost, same lateness

For each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; "-" means outside the range its settings reach).

| wait-slo asked | got | replica-hours | queue-length: late at same cost | queue-length: cost for same late | cpu: late at same cost | cpu: cost for same late | fixed: late at same cost | fixed: cost for same late | erlang-c: late at same cost | erlang-c: cost for same late |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.0% | 1.04% | 95684 | 2.57% | 150882 (+57.7%) | 2.70% | 234124 (+144.7%) | - | 418080 (+336.9%) | - | - |
| 5.00% | 1.04% | 96860 | 2.47% | 151170 (+56.1%) | 2.64% | 234792 (+142.4%) | - | 418112 (+331.7%) | - | - |
| 2.00% | 1.03% | 98496 | 2.34% | 151565 (+53.9%) | 2.55% | 235707 (+139.3%) | - | 418156 (+324.5%) | - | - |
| 1.00% | 1.03% | 99812 | 2.24% | 151757 (+52.0%) | 2.49% | 236152 (+136.6%) | - | 418177 (+319.0%) | - | - |
| 0.50% | 1.03% | 101140 | 2.14% | 152176 (+50.5%) | 2.43% | 237122 (+134.4%) | - | 418223 (+313.5%) | - | - |
| 0.20% | 1.03% | 102928 | 2.02% | 152329 (+48.0%) | 2.35% | 237475 (+130.7%) | - | 418240 (+306.3%) | - | - |
| 0.10% | 1.02% | 104283 | 1.93% | 152410 (+46.1%) | 2.29% | 237663 (+127.9%) | - | 418249 (+301.1%) | - | - |

### Every setting

| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |
|---|---:|---:|---:|---:|---:|---:|
| queue-length | messages per replica 1 | 0.000% | 146536 | 0% | 100.0% | - |
| queue-length | messages per replica 2 | 0.075% | 177989 | 0% | 77.8% | - |
| queue-length | messages per replica 3 | 0.27% | 197713 | 0.002% | 72.9% | - |
| queue-length | messages per replica 5 | 0.72% | 189277 | 0.025% | 66.3% | - |
| queue-length | messages per replica 10 | 1.09% | 145413 | 0.35% | 55.6% | - |
| queue-length | messages per replica 20 | 1.91% | 104573 | 4.57% | 38.6% | - |
| queue-length | messages per replica 50 | 6.98% | 65688 | 36.7% | 21.9% | - |
| cpu | target utilization 0.3 | 0.84% | 287521 | 0.027% | 80.7% | - |
| cpu | target utilization 0.4 | 1.12% | 216739 | 0.075% | 76.1% | - |
| cpu | target utilization 0.5 | 1.50% | 169745 | 0.31% | 64.7% | - |
| cpu | target utilization 0.6 | 1.61% | 137878 | 0.49% | 60.1% | - |
| cpu | target utilization 0.7 | 1.87% | 114943 | 0.94% | 51.6% | - |
| cpu | target utilization 0.8 | 2.68% | 96065 | 1.68% | 39.9% | - |
| cpu | target utilization 0.9 | 3.59% | 80874 | 3.54% | 30.4% | - |
| fixed | pool / busiest-minute load 0.5 | 54.4% | 264312 | 3.80% | 28.8% | - |
| fixed | pool / busiest-minute load 0.75 | 12.1% | 389448 | 0% | 78.8% | - |
| fixed | pool / busiest-minute load 1 | 0.000% | 516744 | 0% | 99.7% | - |
| fixed | pool / busiest-minute load 1.25 | 0.000% | 641520 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 1.5 | 0% | 768240 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 2 | 0% | 1021104 | 0% | 100.0% | - |
| fixed | pool / busiest-minute load 3 | 0% | 1526040 | 0% | 100.0% | - |
| erlang-c | late fraction asked 0.1 | 5.32% | 78800 | 6.81% | 21.2% | 58.5% |
| erlang-c | late fraction asked 0.05 | 5.28% | 80358 | 6.00% | 21.9% | 46.4% |
| erlang-c | late fraction asked 0.02 | 5.26% | 82348 | 5.21% | 23.5% | 33.3% |
| erlang-c | late fraction asked 0.01 | 5.24% | 83878 | 4.75% | 25.5% | 25.5% |
| erlang-c | late fraction asked 0.005 | 5.19% | 85333 | 4.24% | 26.5% | 20.3% |
| erlang-c | late fraction asked 0.002 | 5.17% | 87253 | 4.12% | 28.8% | 14.1% |
| erlang-c | late fraction asked 0.001 | 5.13% | 88674 | 3.95% | 30.1% | 10.5% |
| wait-slo | late fraction asked 0.1 | 1.04% | 95684 | 0.97% | 50.3% | 88.2% |
| wait-slo | late fraction asked 0.05 | 1.04% | 96860 | 0.85% | 52.0% | 81.0% |
| wait-slo | late fraction asked 0.02 | 1.03% | 98496 | 0.76% | 54.6% | 68.0% |
| wait-slo | late fraction asked 0.01 | 1.03% | 99812 | 0.68% | 56.5% | 56.5% |
| wait-slo | late fraction asked 0.005 | 1.03% | 101140 | 0.67% | 57.5% | 45.1% |
| wait-slo | late fraction asked 0.002 | 1.03% | 102928 | 0.56% | 58.8% | 33.0% |
| wait-slo | late fraction asked 0.001 | 1.02% | 104283 | 0.53% | 60.1% | 28.8% |

Calibration error, mean |log10(got / asked)| over the asked fractions: erlang-c 0.80; wait-slo 0.57;

