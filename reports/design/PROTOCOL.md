# Benchmark protocol

Written before any benchmark run.

1. **Workload.** Queue-triggered functions of the Azure Functions 2019 trace, days 1-3, that appear on all three days, average at least one invocation a minute, and need between 2 and 100 busy workers in their busiest minute (count / 60 × mean execution time). Extracted by `cmd/dataset`.
2. **Split.** Functions are split by the first byte of the SHA-256 of `owner/app/function`: even bytes are the design set, odd bytes the held-out set. The split is fixed before any run.
3. **Design set only.** Four versions of the rule are compared on the design set: Erlang C (`erlang-c`), Erlang C with the Allen-Cunneen variability correction (`variability-only`), Erlang C with the backlog-drain term (`backlog-only`), and both (`wait-slo`).
4. **Selection criterion, fixed now.** In the main scenario, the version with the lowest calibration error wins: the mean, over the asked late fractions 10%, 5%, 2%, 1%, 0.5%, 0.2% and 0.1%, of |log10(achieved / asked)|. Ties within 0.02 go to the cheaper version at 1% asked.
5. **Freeze.** The chosen version, the knob grids and the scenarios are committed before the held-out set is run.
6. **Held-out.** One run on the held-out set, all scenarios. Any rerun is reported with its reason and both results are kept.
7. **Baselines.** KEDA's queue-length scaling (messages per replica, counting in-flight messages), an HPA CPU-utilization target, plain Erlang C, and a fixed pool sized from each function's busiest minute in hindsight. Every method runs through the same simulated HPA loop.
9. **Amendment, 2026-11-23, before design run 3 and before any held-out run.** What the design set showed:
   - Design run 1 simulated service times by linear interpolation of the trace's percentiles, whose mean is a median 1.33x the trace's own average (up to 15x). Fixed: log-linear interpolation rescaled to the reported average. Run 1 is kept in `run1-linear-curve/` and is not used.
   - With the fix (design run 2, main scenario), no version of the rule responds to the asked fraction: wait-slo is 1.91% late at 10% asked and 1.85% at 0.1%. Diagnostics on the design set traced the floor to the control loop's reaction time: 6.2% of messages arrive in minutes more than twice as busy as any of the previous five, 5.8% right after a minute with none. Removing the HPA tolerance changed nothing; removing input staleness, the scale-up rate limit or the pod start time each cut lateness, and removing all three brought wait-slo to 0.02%.
   - So criterion 4 (calibration) cannot tell the versions apart. It is replaced, for the final choice, by: **the version with the lowest late fraction at the cost of queue-length at 3 messages per replica in the main scenario** (interpolated along its own settings).
   - One new version is compared: `drain-after-start`, which starts the backlog within the wait target minus the pod start time instead of within the whole target, against `wait-slo`. The other versions are already beaten in run 2 (Erlang C, 5.99% at 1% asked) and are not rerun.
   - Two scenarios are added, applied to every method alike: `fresh-inputs` (Prometheus scraped every 5 s, modelled as no staleness; the main scenario's one-sync staleness matches a 30 s scrape) and `fast-scale-up` (no HPA scale-up rate limit, as a KEDA `scaleUp` policy can configure).
10. **Comparison.** Baselines are compared at matched cost and matched lateness, interpolating along each baseline's own settings (log late fraction against replica-hours), never against a single default setting.
