# Benchmark protocol

Written before any benchmark run.

1. **Workload.** Queue-triggered functions of the Azure Functions 2019 trace, days 1-3, that appear on all three days, average at least one invocation a minute, and need between 2 and 100 busy workers in their busiest minute (count / 60 × mean execution time). Extracted by `cmd/dataset`.
2. **Split.** Functions are split by the first byte of the SHA-256 of `owner/app/function`: even bytes are the design set, odd bytes the held-out set. The split is fixed before any run.
3. **Design set only.** Four versions of the rule are compared on the design set: Erlang C (`erlang-c`), Erlang C with the Allen-Cunneen variability correction (`variability-only`), Erlang C with the backlog-drain term (`backlog-only`), and both (`wait-slo`).
4. **Selection criterion, fixed now.** In the main scenario, the version with the lowest calibration error wins: the mean, over the asked late fractions 10%, 5%, 2%, 1%, 0.5%, 0.2% and 0.1%, of |log10(achieved / asked)|. Ties within 0.02 go to the cheaper version at 1% asked.
5. **Freeze.** The chosen version, the knob grids and the scenarios are committed before the held-out set is run.
6. **Held-out.** One run on the held-out set, all scenarios. Any rerun is reported with its reason and both results are kept.
7. **Baselines.** KEDA's queue-length scaling (messages per replica, counting in-flight messages), an HPA CPU-utilization target, plain Erlang C, and a fixed pool sized from each function's busiest minute in hindsight. Every method runs through the same simulated HPA loop.
8. **Comparison.** Baselines are compared at matched cost and matched lateness, interpolating along each baseline's own settings (log late fraction against replica-hours), never against a single default setting.
