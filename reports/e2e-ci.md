# e2e in CI: kind, KEDA 2.21.0, Redis, Prometheus

[`e2e/run.sh`](../e2e/run.sh): a producer pushes Poisson arrivals (4 per second) onto a Redis list. Workers take one message at a time and sleep its exponential service time. Prometheus scrapes the queue's counters every 5 s, and KEDA scales the workers through this scaler. The target: at most 1% of messages wait longer than 2 s. Phase A has 0.5 s mean service, then phase B slows it to 2 s, then the producer stops. Late counts cover the last 120 s of each phase.

## Current run (CI run 45140725200, default HPA behaviour)

| phase | replicas at the end | scaler's answers (lowest of last 60 s, highest of last 330 s) | late |
|---|---:|---:|---:|
| messages start | KEDA scaled up from 0 within 6 s | | |
| A: 0.5 s service | 14 | 3-14 | 0 of 490 |
| B: 2 s service | 11 | 11-12 | 0 of 491 |
| producer stops | back to 0 within 86 s | | |

The e2e checks the scaler's settled answer, its lowest in the last minute: 3 in phase A and 11 in phase B, as queueing theory gives for 2 and 8 busy workers. It also checks that the Deployment stays between that answer and the highest answer the HPA's 300 s window can still hold.

No message was late, but the pool over-provisions after a change:
- **Phase A** ended at 14 workers where 3 were enough. Right after scaling up from zero, no service time was known yet, so one worker ran while a backlog built. The backlog term then asked for up to 14, and the 300 s window had not expired when the 3-minute phase ended.
- **In run 45137516454** (same settings) phase A held 6 (asked 4-6, 0 of 508 late). Phase B held 21 (asked 11-27, 0 of 487 late) after the slowdown built a backlog. Its 5 s replica samples: [`e2e-ci-samples.csv`](e2e-ci-samples.csv).
- **Run 45139609733** (same settings) failed on an old check that phase A replicas lie within 2-6. It ended at 7, holding a scale-up peak of 12, with 0 of 480 late. The check now looks at the scaler's settled answer instead.

## Earlier runs, with the HPA's scale-down window shortened to 30 s

| CI run | change | phase A | phase B |
|---|---|---|---|
| 45129305818 | first version | did not scale up from 0 | |
| 45131487167 | one worker when no service time is known | 3 replicas (asked 3), 0 of 500 late | 12 (asked 11), 1 of 474 late (0.2%) |
| 45133928460 | `podStartSeconds: "1"` | 3 (asked 3), 0 of 457 late | **failed**: 20 replicas against the last answer of 13, 47 of 484 late (9.7%) |
| 45135482857 | phase B settles 150 s before measuring | 4 (asked 3-4), 2 of 487 late (0.4%) | 12 (asked 11-20), **44 of 482 late (9.1%)** |

- **The first run found a deadlock.** KEDA 2.21 asks for the metric before it scales up from zero, and treats an error as a failing trigger. The scaler returned an error while no service time was known. With no workers, none was ever measured, so the pool stayed at zero.
- **With a 30 s scale-down window, phase B oscillated.** At a 2 s target with 2 s jobs, every waiting message adds a worker. The workers left 30 s after the backlog cleared, the backlog came back, and up to 9.7% of messages were late. The test now keeps the HPA's default 300 s window, as the benchmark does.
