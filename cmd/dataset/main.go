// Command dataset extracts the benchmark's workload from the Azure Functions
// 2019 trace (https://github.com/Azure/AzurePublicDataset, CC-BY 4.0):
// queue-triggered functions that run all day, need at least two busy workers
// in their busiest minute and at most 100, with their per-minute invocation
// counts and daily execution-time percentiles.
//
//	dataset -trace <unpacked trace dir> -days 3 -out data/queue-functions.csv.gz
package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/harshit3355/keda-scaler-wait-slo/internal/trace"
)

type key struct{ owner, app, fn string }

type dur struct {
	avg float64
	pct [7]string
}

var reasonOrder = []string{
	"not in every day's invocation and duration files",
	"fewer than one invocation a minute",
	"busiest minute needs fewer than 2 workers",
	"busiest minute needs more than 100 workers",
}

func main() {
	dir := flag.String("trace", "", "directory with the unpacked trace CSVs")
	days := flag.Int("days", 3, "use days 1..N")
	out := flag.String("out", "data/queue-functions.csv.gz", "output file")
	flag.Parse()

	inv := map[key][][]string{} // per day: 1440 counts
	durs := map[key][]dur{}
	for d := 1; d <= *days; d++ {
		each(filepath.Join(*dir, fmt.Sprintf("invocations_per_function_md.anon.d%02d.csv", d)), func(rec []string) {
			if rec[3] != "queue" {
				return
			}
			k := key{rec[0], rec[1], rec[2]}
			if len(inv[k]) == d-1 {
				inv[k] = append(inv[k], append([]string(nil), rec[4:4+1440]...))
			}
		})
		each(filepath.Join(*dir, fmt.Sprintf("function_durations_percentiles.anon.d%02d.csv", d)), func(rec []string) {
			k := key{rec[0], rec[1], rec[2]}
			if _, ok := inv[k]; !ok || len(durs[k]) != d-1 {
				return
			}
			avg, err := strconv.ParseFloat(rec[3], 64)
			if err != nil {
				log.Fatal(err)
			}
			var p [7]string
			copy(p[:], rec[7:14])
			durs[k] = append(durs[k], dur{avg, p})
		})
	}

	type row struct {
		id   string
		recs [][]string
	}
	var rows []row
	reasons := map[string]int{}
	for k, counts := range inv {
		ds := durs[k]
		if len(counts) < *days || len(ds) < *days {
			reasons[reasonOrder[0]]++
			continue
		}
		total, peak := 0, 0.0
		for d, cs := range counts {
			for _, s := range cs {
				n, err := strconv.Atoi(s)
				if err != nil {
					log.Fatal(err)
				}
				total += n
				peak = max(peak, float64(n)/60*ds[d].avg/1000)
			}
		}
		switch {
		case total < 1440**days:
			reasons[reasonOrder[1]]++
			continue
		case peak < 2:
			reasons[reasonOrder[2]]++
			continue
		case peak > 100:
			reasons[reasonOrder[3]]++
			continue
		}
		h := sha256.Sum256([]byte(k.owner + "/" + k.app + "/" + k.fn))
		r := row{id: hex.EncodeToString(h[:])}
		for d := range counts {
			rec := append([]string{r.id, strconv.Itoa(d + 1), strconv.FormatFloat(ds[d].avg, 'f', -1, 64)}, ds[d].pct[:]...)
			r.recs = append(r.recs, append(rec, counts[d]...))
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].id < rows[j].id })

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	gz, _ := gzip.NewWriterLevel(f, gzip.BestCompression)
	w := csv.NewWriter(gz)
	w.Write(trace.Header())
	for _, r := range rows {
		w.WriteAll(r.recs)
	}
	if err := w.Error(); err != nil {
		log.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("queue-triggered functions in days 1-%d: %d\n", *days, len(inv))
	for _, r := range reasonOrder {
		fmt.Printf("  dropped, %s: %d\n", r, reasons[r])
	}
	fmt.Printf("kept: %d -> %s\n", len(rows), *out)
}

func each(path string, fn func([]string)) {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.ReuseRecord = true
	r.FieldsPerRecord = -1
	if _, err := r.Read(); err != nil {
		log.Fatal(err)
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		fn(rec)
	}
}
