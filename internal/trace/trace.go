// Package trace reads the queue-function extract of the Azure Functions 2019
// trace written by cmd/dataset.
package trace

import (
	"compress/gzip"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
)

// Quantiles are the levels of the trace's duration percentiles.
var Quantiles = [7]float64{0, 0.01, 0.25, 0.50, 0.75, 0.99, 1}

// Day is one function's day: invocations per minute and the percentiles of
// its execution time in milliseconds.
type Day struct {
	Day    int
	AvgMs  float64
	Pct    [7]float64
	Counts []int32 // 1440 minutes
}

// Function is one queue-triggered function.
type Function struct {
	ID   string // hex SHA-256 of owner/app/function hashes
	Days []Day
}

// Set splits functions by the first byte of their SHA-256: even bytes are the
// design set, odd bytes the held-out set.
func (f Function) Set() string {
	b, err := hex.DecodeString(f.ID[:2])
	if err != nil || b[0]%2 == 0 {
		return "design"
	}
	return "held-out"
}

// Header is the extract's column list.
func Header() []string {
	h := []string{"function", "day", "avg_ms", "p0", "p1", "p25", "p50", "p75", "p99", "p100"}
	for m := 1; m <= 1440; m++ {
		h = append(h, "m"+strconv.Itoa(m))
	}
	return h
}

// Load reads the gzipped CSV extract.
func Load(path string) ([]Function, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(gz)
	r.ReuseRecord = true
	if _, err := r.Read(); err != nil {
		return nil, err
	}
	byID := map[string]*Function{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) != 10+1440 {
			return nil, fmt.Errorf("%s: %d columns", path, len(rec))
		}
		d := Day{Counts: make([]int32, 1440)}
		if d.Day, err = strconv.Atoi(rec[1]); err != nil {
			return nil, err
		}
		if d.AvgMs, err = strconv.ParseFloat(rec[2], 64); err != nil {
			return nil, err
		}
		for i := range d.Pct {
			if d.Pct[i], err = strconv.ParseFloat(rec[3+i], 64); err != nil {
				return nil, err
			}
		}
		for i := range d.Counts {
			n, err := strconv.Atoi(rec[10+i])
			if err != nil {
				return nil, err
			}
			d.Counts[i] = int32(n)
		}
		fn := byID[rec[0]]
		if fn == nil {
			fn = &Function{ID: rec[0]}
			byID[rec[0]] = fn
		}
		fn.Days = append(fn.Days, d)
	}
	out := make([]Function, 0, len(byID))
	for _, fn := range byID {
		sort.Slice(fn.Days, func(i, j int) bool { return fn.Days[i].Day < fn.Days[j].Day })
		out = append(out, *fn)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
