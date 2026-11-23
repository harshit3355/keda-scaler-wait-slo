// Command bench replays the queue functions of the Azure Functions 2019 trace
// under each scaling method and knob setting and writes benchmark.json and
// benchmark.md.
//
//	bench -set design -variants -out reports/design
//	bench -set held-out -out reports
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/harshit3355/keda-scaler-wait-slo/internal/sim"
	"github.com/harshit3355/keda-scaler-wait-slo/internal/trace"
)

type scenario struct {
	Name, Note string
	mod        func(*sim.Config)
}

var scenarios = []scenario{
	{"main", "30 s wait target, pods ready 15 s after creation, each minute's messages spread over the minute", func(*sim.Config) {}},
	{"wait-10s", "10 s wait target", func(c *sim.Config) { c.Wait = 10 }},
	{"wait-120s", "120 s wait target", func(c *sim.Config) { c.Wait = 120 }},
	{"pod-start-60s", "pods ready 60 s after creation (slow image pull or start-up)", func(c *sim.Config) { c.PodStart = 60 }},
	{"execution-noise", "each execution time multiplied by a mean-1 lognormal factor (sigma 1): the trace's percentiles are of 30-second averages, so single executions vary more", func(c *sim.Config) { c.Noise = 1 }},
	{"bursty", "each minute's messages all arrive in its first second", func(c *sim.Config) { c.Bursty = true }},
	{"fresh-inputs", "Prometheus scraped every 5 s, modelled as no staleness (the main scenario's one-sync staleness matches a 30 s scrape); KEDA's own queue scalers read the broker live in every scenario", func(c *sim.Config) { c.FreshInputs = true }},
	{"fast-scale-up", "no HPA scale-up rate limit (a KEDA scaleUp policy can set this) for every method", func(c *sim.Config) { c.NoUpLimit = true }},
}

var lateGrid = []float64{0.1, 0.05, 0.02, 0.01, 0.005, 0.002, 0.001}

type method struct {
	Name, Knob string
	Values     []float64
	design     bool // design-set variants only
	new        func(v float64, c *sim.Config, fn trace.Function) sim.Method
}

func slo(variability, backlog bool) func(float64, *sim.Config, trace.Function) sim.Method {
	return func(v float64, c *sim.Config, _ trace.Function) sim.Method {
		return &sim.WaitSLO{Wait: c.Wait, Late: v, Max: c.Max, Variability: variability, Backlog: backlog}
	}
}

// drainAfterStart starts the backlog within the wait target minus the pod
// start time.
func drainAfterStart(v float64, c *sim.Config, _ trace.Function) sim.Method {
	return &sim.WaitSLO{Wait: c.Wait, Late: v, Max: c.Max, Variability: true, Backlog: true, PodStart: c.PodStart}
}

// fixedPool never scales.
type fixedPool int

func (f fixedPool) Desired(*sim.Obs) int { return int(f) }

// peakLoad is the busy workers the function's busiest minute needs, in
// hindsight: count / 60 × mean execution time.
func peakLoad(fn trace.Function) float64 {
	p := 0.0
	for _, d := range fn.Days {
		for _, n := range d.Counts {
			p = max(p, float64(n)/60*d.AvgMs/1000)
		}
	}
	return p
}

var methods = []method{
	{"queue-length", "messages per replica", []float64{1, 2, 3, 5, 10, 20, 50}, false,
		func(v float64, _ *sim.Config, _ trace.Function) sim.Method { return &sim.QueueLength{PerReplica: v} }},
	{"cpu", "target utilization", []float64{0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9}, false,
		func(v float64, _ *sim.Config, _ trace.Function) sim.Method { return &sim.CPU{Target: v} }},
	// A fixed pool sized from the busiest minute, which it can only know in
	// hindsight: a static baseline that is better informed than a real one.
	{"fixed", "pool / busiest-minute load", []float64{0.5, 0.75, 1, 1.25, 1.5, 2, 3}, false,
		func(v float64, c *sim.Config, fn trace.Function) sim.Method {
			n := max(1, int(math.Ceil(v*peakLoad(fn))))
			c.Min, c.Max = n, n
			return fixedPool(n)
		}},
	{"erlang-c", "late fraction asked", lateGrid, false, slo(false, false)},
	// Frozen after design run 3: the drain-after-start version.
	{"wait-slo", "late fraction asked", lateGrid, false, drainAfterStart},
	// Design run 3's other version: start the backlog within the whole target.
	{"drain-within-target", "late fraction asked", lateGrid, true, slo(true, true)},
}

// Row is one scenario, method and knob setting over the whole set.
type Row struct {
	Scenario, Method string
	Knob             float64
	Messages, Late   int64
	ReplicaHours     float64
	LateFraction     float64
	MedianFnLate     float64 // median of per-function late fractions
	FnMeeting1pc     float64 // share of functions with at most 1% late
	FnMeetingAsked   float64 // SLO methods: share of functions with at most the asked fraction late
}

func main() {
	data := flag.String("data", "data/queue-functions.csv.gz", "extract written by cmd/dataset")
	set := flag.String("set", "design", "design or held-out")
	variants := flag.Bool("variants", false, "also run the design variants")
	only := flag.String("scenarios", "", "comma-separated scenario names (default all)")
	onlyM := flag.String("methods", "", "comma-separated method names (default all)")
	tol := flag.Float64("tolerance", 0.1, "HPA tolerance")
	podStart := flag.Float64("podstart", -1, "diagnostics: override every scenario's pod start time, s")
	noUp := flag.Bool("nouplimit", false, "diagnostics: no HPA scale-up rate limit")
	fresh := flag.Bool("fresh", false, "diagnostics: Prometheus-based methods read inputs without staleness")
	out := flag.String("out", "reports/design", "output directory")
	flag.Parse()

	all, err := trace.Load(*data)
	if err != nil {
		log.Fatal(err)
	}
	var fns []trace.Function
	var msgs int64
	for _, f := range all {
		if f.Set() == *set {
			fns = append(fns, f)
			for _, d := range f.Days {
				for _, n := range d.Counts {
					msgs += int64(n)
				}
			}
		}
	}
	log.Printf("%s set: %d functions, %d messages", *set, len(fns), msgs)

	base := sim.Config{Sync: 15, Tolerance: *tol, DownWindow: 300, PodStart: 15, Min: 1, Max: 200, Wait: 30}
	type task struct {
		row *Row
		cfg sim.Config
		m   method
		fn  int
	}
	var rows []*Row
	var tasks []task
	for _, sc := range scenarios {
		if *only != "" && !strings.Contains(","+*only+",", ","+sc.Name+",") {
			continue
		}
		cfg := base
		sc.mod(&cfg)
		if *podStart >= 0 {
			cfg.PodStart = *podStart
		}
		cfg.NoUpLimit = cfg.NoUpLimit || *noUp
		cfg.FreshInputs = cfg.FreshInputs || *fresh
		for _, m := range methods {
			if m.design && !*variants || *onlyM != "" && !strings.Contains(","+*onlyM+",", ","+m.Name+",") {
				continue
			}
			for _, v := range m.Values {
				r := &Row{Scenario: sc.Name, Method: m.Name, Knob: v}
				rows = append(rows, r)
				for i := range fns {
					tasks = append(tasks, task{r, cfg, m, i})
				}
			}
		}
	}

	type result struct {
		row *Row
		fn  int
		res sim.Result
	}
	results := make(chan result, 1024)
	work := make(chan task)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range work {
				cfg := t.cfg
				m := t.m.new(t.row.Knob, &cfg, fns[t.fn])
				results <- result{t.row, t.fn, sim.Run(fns[t.fn], m, cfg)}
			}
		}()
	}
	go func() {
		for _, t := range tasks {
			work <- t
		}
		close(work)
		wg.Wait()
		close(results)
	}()
	perFn := map[*Row][]sim.Result{}
	for _, r := range rows {
		perFn[r] = make([]sim.Result, len(fns))
	}
	done := 0
	for r := range results {
		perFn[r.row][r.fn] = r.res
		if done++; done%(len(fns)*10) == 0 {
			log.Printf("%d/%d runs", done, len(tasks))
		}
	}
	// Sum in function order so the output is byte-for-byte reproducible.
	for _, r := range rows {
		f := make([]float64, len(fns))
		for i, res := range perFn[r] {
			r.Messages += res.Messages
			r.Late += res.Late
			r.ReplicaHours += res.ReplicaSeconds / 3600
			f[i] = float64(res.Late) / math.Max(1, float64(res.Messages))
		}
		r.LateFraction = float64(r.Late) / float64(r.Messages)
		sort.Float64s(f)
		r.MedianFnLate = f[len(f)/2]
		r.FnMeeting1pc = share(f, 0.01)
		if strings.Contains(methodOf(r.Method).Knob, "late") {
			r.FnMeetingAsked = share(f, r.Knob)
		}
	}

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	j, _ := json.MarshalIndent(map[string]any{"set": *set, "functions": len(fns), "messages": msgs, "config": base, "rows": rows}, "", " ")
	if err := os.WriteFile(filepath.Join(*out, "benchmark.json"), j, 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "benchmark.md"), []byte(markdown(*set, len(fns), msgs, rows)), 0o644); err != nil {
		log.Fatal(err)
	}
}

func share(sorted []float64, limit float64) float64 {
	return float64(sort.SearchFloat64s(sorted, limit+1e-12)) / float64(len(sorted))
}

func methodOf(name string) method {
	for _, m := range methods {
		if m.Name == name {
			return m
		}
	}
	panic(name)
}

// curve is one method's rows in one scenario.
func curve(rows []*Row, sc, m string) []*Row {
	var c []*Row
	for _, r := range rows {
		if r.Scenario == sc && r.Method == m {
			c = append(c, r)
		}
	}
	return c
}

func logLate(r *Row) float64 { return math.Log10(math.Max(r.LateFraction, 1e-7)) }

// lateAt interpolates log(late fraction) linearly in cost along a curve; ok
// is false outside the curve's cost range.
func lateAt(c []*Row, cost float64) (float64, bool) {
	s := append([]*Row(nil), c...)
	sort.Slice(s, func(i, j int) bool { return s[i].ReplicaHours < s[j].ReplicaHours })
	for i := 1; i < len(s); i++ {
		a, b := s[i-1], s[i]
		if a.ReplicaHours <= cost && cost <= b.ReplicaHours {
			f := (cost - a.ReplicaHours) / math.Max(b.ReplicaHours-a.ReplicaHours, 1e-9)
			return math.Pow(10, logLate(a)+f*(logLate(b)-logLate(a))), true
		}
	}
	return 0, false
}

// costAt interpolates cost linearly in log(late fraction).
func costAt(c []*Row, late float64) (float64, bool) {
	s := append([]*Row(nil), c...)
	sort.Slice(s, func(i, j int) bool { return s[i].LateFraction < s[j].LateFraction })
	x := math.Log10(math.Max(late, 1e-7))
	for i := 1; i < len(s); i++ {
		a, b := s[i-1], s[i]
		if logLate(a) <= x && x <= logLate(b) {
			f := (x - logLate(a)) / math.Max(logLate(b)-logLate(a), 1e-12)
			return a.ReplicaHours + f*(b.ReplicaHours-a.ReplicaHours), true
		}
	}
	return 0, false
}

func pct(x float64) string {
	switch {
	case x == 0:
		return "0%"
	case x < 0.001:
		return fmt.Sprintf("%.3f%%", 100*x)
	case x < 0.1:
		return fmt.Sprintf("%.2f%%", 100*x)
	}
	return fmt.Sprintf("%.1f%%", 100*x)
}

// calibrationError is the mean |log10(achieved / asked)| over a curve.
func calibrationError(c []*Row) float64 {
	s := 0.0
	for _, r := range c {
		s += math.Abs(logLate(r) - math.Log10(r.Knob))
	}
	return s / float64(len(c))
}

func markdown(set string, nfn int, msgs int64, rows []*Row) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Benchmark: %s set\n\n%d queue-triggered functions of the Azure Functions 2019 trace, days 1-3, %d messages. "+
		"A message is late if it waited longer than the wait target before a worker picked it up. Cost is replica-hours, pods billed from creation to exit.\n\n", set, nfn, msgs)
	var scs, ms []string
	seen := map[string]bool{}
	for _, r := range rows {
		if !seen["s"+r.Scenario] {
			seen["s"+r.Scenario] = true
			scs = append(scs, r.Scenario)
		}
		if !seen["m"+r.Method] {
			seen["m"+r.Method] = true
			ms = append(ms, r.Method)
		}
	}
	for _, sc := range scs {
		for _, s := range scenarios {
			if s.Name == sc {
				fmt.Fprintf(&b, "## Scenario %s\n\n%s.\n\n", sc, s.Note)
			}
		}
		b.WriteString("### Same cost, same lateness\n\nFor each setting of wait-slo: the late fraction each baseline reaches at the same cost, and the cost it needs for the same late fraction (interpolated along its own settings; \"-\" means outside the range its settings reach).\n\n")
		b.WriteString("| wait-slo asked | got | replica-hours |")
		for _, m := range ms {
			if m != "wait-slo" {
				fmt.Fprintf(&b, " %s: late at same cost | %s: cost for same late |", m, m)
			}
		}
		b.WriteString("\n|---:|---:|---:|")
		for _, m := range ms {
			if m != "wait-slo" {
				b.WriteString("---:|---:|")
			}
		}
		b.WriteString("\n")
		for _, r := range curve(rows, sc, "wait-slo") {
			fmt.Fprintf(&b, "| %s | %s | %.0f |", pct(r.Knob), pct(r.LateFraction), r.ReplicaHours)
			for _, m := range ms {
				if m == "wait-slo" {
					continue
				}
				c := curve(rows, sc, m)
				if l, ok := lateAt(c, r.ReplicaHours); ok {
					fmt.Fprintf(&b, " %s |", pct(l))
				} else {
					b.WriteString(" - |")
				}
				if h, ok := costAt(c, r.LateFraction); ok {
					fmt.Fprintf(&b, " %.0f (%+.1f%%) |", h, 100*(h/r.ReplicaHours-1))
				} else {
					b.WriteString(" - |")
				}
			}
			b.WriteString("\n")
		}
		b.WriteString("\n### Every setting\n\n| method | knob | late | replica-hours | median function late | functions with at most 1% late | functions within the asked fraction |\n|---|---:|---:|---:|---:|---:|---:|\n")
		for _, m := range ms {
			for _, r := range curve(rows, sc, m) {
				asked := "-"
				if strings.Contains(methodOf(m).Knob, "late") {
					asked = pct(r.FnMeetingAsked)
				}
				fmt.Fprintf(&b, "| %s | %s %g | %s | %.0f | %s | %s | %s |\n", m, methodOf(m).Knob, r.Knob, pct(r.LateFraction), r.ReplicaHours, pct(r.MedianFnLate), pct(r.FnMeeting1pc), asked)
			}
		}
		b.WriteString("\nCalibration error, mean |log10(got / asked)| over the asked fractions:")
		for _, m := range ms {
			if strings.Contains(methodOf(m).Knob, "late") {
				fmt.Fprintf(&b, " %s %.2f;", m, calibrationError(curve(rows, sc, m)))
			}
		}
		b.WriteString("\n\n")
	}
	return b.String()
}
