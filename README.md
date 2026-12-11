# keda-scaler-wait-slo

**A KEDA external scaler for queue workers that takes the target a queue's owner actually has, "at most 1% of messages wait longer than 30 s", instead of "N messages per replica". On 225 million messages from 306 real queue-triggered functions it reached the same lateness as KEDA's queue-length scaling with 7.8% fewer replica-hours, or 15.9% fewer when Prometheus scrapes the queue every 5 s (queue-length scaling needs 8.4% and 18.9% more). It loses when the wait target is no longer than the pods' start time, and on these bursty queues the target fraction barely changes the outcome.**

KEDA's queue scalers (RabbitMQ, SQS, Azure Service Bus, Redis lists and others) scale to a number of messages per replica. That number is a proxy for latency, and the right value depends on how long each message takes. This scaler reads three things from Prometheus: the arrival rate, the backlog and the mean service time (optionally its variability). It then asks for the smallest pool that:

- keeps the steady-state share of messages waiting longer than the target at most `lateFraction` (Erlang C, with the Allen-Cunneen correction for service-time variability), and
- starts the messages already waiting before the target runs out, after counting the time a new pod needs to start.

It reports that pool size to KEDA as a metric with a per-replica target of 1, so the HPA scales the Deployment to it (within the HPA's 10% tolerance).

```yaml
triggers:
  - type: external
    metadata:
      scalerAddress: keda-scaler-wait-slo.keda.svc:6000
      prometheusAddress: http://prometheus.monitoring.svc:9090
      arrivalRateQuery: sum(rate(queue_enqueued_total[1m]))
      backlogQuery: sum(queue_backlog)
      serviceTimeQuery: sum(rate(queue_service_seconds_sum[2m])) / sum(rate(queue_done_total[2m]))
      waitTargetSeconds: "30"
      lateFraction: "0.01"
      podStartSeconds: "15"
```

Write-up on Medium: [8% Fewer Replica-Hours: Scaling Queue Workers to a Wait Target](https://medium.com/@harshitnagila555/8-fewer-replica-hours-scaling-queue-workers-to-a-wait-target-d460f2bc885e)

## Results

Workload: the queue-triggered functions of the [Azure Functions 2019 trace](data/README.md), days 1-3, that need between 2 and 100 busy workers in their busiest minute: 596 functions, split by SHA-256 into a design set (290) and a held-out set (306, 225 million messages). Each message arrives at its traced minute and takes a service time drawn from its function's traced execution times. Every method then runs through the same simulated Kubernetes HPA loop: 15 s sync, 10% tolerance, the default scale-up limit (+4 pods or +100% per 15 s) and a 300 s scale-down window. Pods start 15 s after creation. A message is **late** if it waits longer than the target before a worker picks it up; **cost** is replica-hours, from pod creation to exit. Held-out set, run once after the design was frozen ([full report](reports/benchmark.md)):

| main scenario: 30 s target, at most 1% late asked | late | replica-hours |
|---|---:|---:|
| **this scaler** | **1.56%** | **98,531** |
| KEDA queue-length scaling, same cost (interpolated across 1-50 messages per replica) | 2.53% | 98,531 |
| KEDA queue-length scaling, same lateness | 1.56% | 106,856 (+8.4%) |
| HPA CPU target, same lateness (best case: busy worker = 100% CPU) | 1.56% | 150,784 (+53%) |
| plain Erlang C, the approach of published KEDA scaler tutorials | 5.29% | 82,490 |
| fixed pool as large as the busiest minute needs (sized in hindsight) | 0.000% | 516,744 |

The baselines read their inputs the way they would in a cluster. KEDA's queue scalers ask the broker directly, so their view is live. This scaler reads Prometheus, so in the main scenario it sees the queue one HPA sync (15 s) late, the average age of a 30 s scrape. Across all eight scenarios, with this scaler at 1% asked:

| scenario | this scaler: late, replica-hours | KEDA queue-length scaling |
|---|---|---|
| main | 1.56%, 98,531 | needs **+8.4%** cost for the same lateness |
| Prometheus scrapes the queue every 5 s (modelled as no staleness) | **0.77%**, 93,426 | needs **+18.9%**; 3.27% late at the same cost |
| HPA scale-up limit removed (a KEDA `scaleUp` policy) | 1.03%, 99,812 | needs **+52%** |
| 120 s wait target | 0.001%, 80,709 | 0.74% late at the same cost |
| each execution's time varies more (lognormal factor, sigma 1) | 1.55%, 101,377 | needs +4.2%; at 0.1% asked it is 1.5% cheaper than this scaler |
| **10 s wait target** | 2.10%, 144,567 | **loses**: queue-length at 1 message per replica is 1.83% late at 112,522 |
| **pods take 60 s to start** | 2.32%, 200,377 | **loses**: queue-length at 1 message per replica is 2.02% late at 167,784 |
| each minute's messages all in its first second | 3.22%, 134,245 | 11.9% or more at any setting; a CPU target of 0.7 gets 2.94% at 151,501 |

Negative results:

- **The target fraction barely does anything on these queues.** Asking for 10% late or 0.1% late gives 1.57% or 1.55%, and only the cost changes. Lateness here comes from bursts the control loop cannot see coming. In the design set:
  - 5.8% of messages arrive right after a minute with no messages at all;
  - 6.2% arrive in minutes more than twice as busy as any of the previous five;
  - the 99th percentile of minute-over-minute growth is 30×.

  A design-set diagnostic shows the steady-state math is not the limit: with live inputs, no scale-up limit and instant pods, this scaler was 0.02% late. The queueing math sizes the pool once the load is visible; it cannot plan for load that is not.
- **It cannot go below about 1.5% late in the main scenario.** Queue-length scaling at 1 message per replica reaches 0.71% for 112,522 replica-hours (+14%).
- **When the wait target is no longer than the pod start time, it loses** (the 10 s target and 60 s pod start rows). The backlog term then asks for one new pod per waiting message, which costs a lot and arrives too late to help.
- **After a change in load it over-provisions.** After scaling up from zero, or while the service-time estimate lags a slowdown, a backlog builds and the backlog term reacts to it. The HPA's 300 s scale-down window then holds the peak. In the real-cluster test below, the pool held 14 workers where 3 were enough, and 21 where 11-12 were.
- **Per function, it misses the target often.** At 1% asked, 54.6% of the held-out functions had at most 1% of their messages late; the median function had 0.86% late.

### Tested in a real cluster

CI runs [`e2e/run.sh`](e2e/run.sh) on kind with KEDA 2.21.0 Helm, Redis as the queue, Prometheus scraping every 5 s and this scaler. The target is at most 1% of messages waiting longer than 2 s, with Poisson arrivals and exponential service times ([CI runs and their numbers](reports/e2e-ci.md)):

| phase | arrivals | mean service | replicas | late |
|---|---:|---:|---:|---:|
| messages start | 4/s | 0.5 s | KEDA scales up from 0 within 6 s | |
| A | 4/s | 0.5 s | the scaler settles at 3; the Deployment still holds 14 | 0 of 490 |
| B: service slows | 4/s | 2 s | 11 (the scaler asks for 11-12) | 0 of 491 |
| producer stops | 0 | | back to 0 within 86 s | |

The settled answers match queueing theory for 2 and 8 busy workers, and no message was late. The pool over-provisions after a change, though:
- **After scaling up from zero:** no service time is known yet, so one worker runs while a backlog builds. The backlog term then asks for up to 14 workers, and the HPA's 300 s scale-down window holds that peak.
- **After a slowdown:** an earlier run held 21 workers in phase B for the same reason.
- **With that window cut to 30 s:** the pool oscillated instead, and up to 9.7% of phase-B messages were late.

The first e2e run found that KEDA 2.21 asks for the metric before scaling up from zero, and treats an error as a failing trigger. The scaler had returned an error while no service time was known, which left the pool at zero for good. Now it asks for one worker to measure the service time.

## How the benchmark was built

The [protocol](reports/design/PROTOCOL.md) was committed before the first run. Its amendment was committed before the final design run, with the reason; both are in the git history.

1. Design run 1 ([kept](reports/design/run1-linear-curve/benchmark.md), not used) had a simulator bug. Linear interpolation of the trace's execution-time percentiles made the simulated mean service time a median 1.33× the trace's own average, up to 15×. It now uses log-linear interpolation, rescaled to the reported average.
2. With the fix, no version of the rule responded to the asked fraction, so the declared criterion (calibration of the late fraction) could not choose between versions. [Diagnostics on the design set](reports/design/run2-diagnostics/) traced the floor:
   - HPA tolerance: no effect;
   - input staleness, the scale-up limit and pod start: each a large share of it.
3. The amended criterion was the lateness at the cost of queue-length scaling at 3 messages per replica. Under it, the version that starts the backlog within the target *minus the pod start time* (1.46% late) beat the one that uses the whole target (1.85%; [design run 3](reports/design/run3/benchmark.md)). On the design set, queue-length scaling itself was 0.93% late at that cost, better than both. That held-out result came out the other way: this scaler wins in the main scenario there.
4. The rule was frozen and the held-out set was run once.

```bash
go run ./cmd/bench -set held-out -out reports   # about 25 minutes on 16 cores
```

The `bench` workflow reruns the main scenario on changes to the simulator or data and checks the output byte for byte against the committed report.

## Configuration

| metadata | required | meaning |
|---|---|---|
| `prometheusAddress` | yes | Prometheus base URL |
| `arrivalRateQuery` | yes | messages arriving per second, one series |
| `backlogQuery` | yes | messages waiting, one series |
| `serviceTimeQuery` | yes | mean seconds a worker spends on a message, one series |
| `serviceTimeSCVQuery` | no | squared coefficient of variation of the service time (variance / mean²); without it, `serviceTimeSCV` (default 1, exponential) |
| `waitTargetSeconds` | yes | the wait target |
| `lateFraction` | no | share of messages allowed to wait longer, default 0.01 |
| `podStartSeconds` | no | seconds from pod creation to taking messages, default 0 |
| `messagesPerReplica` | no | messages one replica works on at once, default 1 |
| `maxReplicas` | no | upper bound on the answer, default 100 |

If nothing finished in the service-time query's window, the scaler reuses the last value for that ScaledObject. If no value has ever been seen and messages are waiting, it asks for one replica.

## Install

The code is public for reading; for permission to use it, open an issue.

```bash
go build .                            # or: the release workflow's binaries and image, on a version tag
kubectl apply -f deploy/scaler.yaml   # Deployment and Service in namespace keda
```

Then add a ScaledObject like [`e2e/manifests/scaledobject.yaml`](e2e/manifests/scaledobject.yaml). On a version tag, the release workflow publishes Linux amd64/arm64 binaries, their SHA-256 sums, a multi-arch image on GHCR and SLSA build provenance for both. `deploy/scaler.yaml` points at that image.

## Limits

- **The benchmark is a simulation driven by a real trace.** Arrival counts and execution times come from the trace; the queue, the workers and the HPA are simulated. Arrivals are spread uniformly within each minute, a pessimistic `bursty` scenario aside. The simulator reproduces M/M/c (unit test), not every detail of a real controller.
- **The trace's execution-time percentiles are of 30-second averages.** Single executions vary more; the `execution-noise` scenario adds that back.
- **Workers take one message at a time in the benchmark.** The scaler supports `messagesPerReplica`, but the benchmark does not test it.
- **Arrivals are assumed Poisson within the arrival-rate window.** Burstier arrivals make it under-size; see the results above.
- **It does not forecast.** Load that grows faster than the HPA loop can react reaches the existing pool first.
- **Prometheus staleness costs it.** Scrape the queue metrics often (in the benchmark, a 5 s scrape gave half the lateness of a 30 s one).
- **Tested with KEDA 2.21.0 and its external scaler protocol.** It does not implement `StreamIsActive`, so use trigger type `external`, not `external-push`.

## Prior art

- **KEDA's queue scalers** scale to messages per replica (queue length, sometimes counting in-flight messages). That is the baseline above.
- **Erlang C staffing** (call centres; square-root staffing, Halfin and Whitt 1981) and the **Allen-Cunneen approximation** for general service times.
- **An OTUS tutorial on Habr (29 September 2025)** with Go code for an Erlang C KEDA external scaler: no backlog term, exponential service times. Its approach is the `erlang-c` baseline.
- **Knative's autoscaler** scales on concurrency per pod; **predictive scalers** (KEDA's PredictKube, cloud predictive scaling) forecast load, which this scaler does not.

## License

All rights reserved; see [LICENSE](LICENSE). `externalscaler/` is KEDA's protocol and generated code from v2.21.0 and keeps its Apache 2.0 licence ([`externalscaler/LICENSE`](externalscaler/LICENSE)). The workload extract is derived from the Azure Functions 2019 trace (Shahrad et al., USENIX ATC 2020), licensed by Microsoft under CC-BY.
