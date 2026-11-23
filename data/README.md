# Workload data

`queue-functions.csv.gz` is an extract of the [Azure Functions 2019 trace](https://github.com/Azure/AzurePublicDataset/blob/master/AzureFunctionsDataset2019.md) (Shahrad et al., "Serverless in the Wild", USENIX ATC 2020), published by Microsoft under a [CC-BY attribution license](https://github.com/Azure/AzurePublicDataset/blob/master/LICENSE). The extract keeps the source's anonymised identifiers only as a SHA-256 of them.

Rows: one per function and day. Columns: `function` (hex SHA-256 of `HashOwner/HashApp/HashFunction`), `day` (1-3), `avg_ms` and the percentiles `p0 p1 p25 p50 p75 p99 p100` of the execution time in milliseconds (the trace's `percentile_Average_*`), then `m1`...`m1440`, the invocations in each minute.

Kept: queue-triggered functions of days 1-3 that average at least one invocation a minute and need between 2 and 100 busy workers in their busiest minute.

| step | functions |
|---|---:|
| queue-triggered on day 1 | 6,924 |
| not in every day's invocation and duration files | -1,193 |
| fewer than one invocation a minute | -4,345 |
| busiest minute needs fewer than 2 workers | -681 |
| busiest minute needs more than 100 workers | -109 |
| **kept** | **596** |

To rebuild it:

```bash
curl -LO https://github.com/Azure/AzurePublicDataset/releases/download/dataset-functions-2019/azurefunctions_dataset2019_azurefunctions-dataset2019.tar.xz
echo "aff8b3ca7240a41a109e4ee598e0a96e45fcb92e7b8395ac19cb3748cd260d89  azurefunctions_dataset2019_azurefunctions-dataset2019.tar.xz" | sha256sum -c
mkdir trace && tar -xJf azurefunctions_dataset2019_azurefunctions-dataset2019.tar.xz -C trace
go run ./cmd/dataset -trace trace -days 3 -out data/queue-functions.csv.gz
(cd data && sha256sum -c SHA256SUMS)
```

The percentiles are of the trace's 30-second averages, not of single executions, so single executions vary more than the extract shows; the `execution-noise` scenario of the benchmark adds that variability back.
