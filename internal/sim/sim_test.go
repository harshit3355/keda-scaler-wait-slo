package sim

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/harshit3355/keda-scaler-wait-slo/internal/sizing"
	"github.com/harshit3355/keda-scaler-wait-slo/internal/trace"
)

func defaults() Config {
	return Config{Sync: 15, Tolerance: 0.1, DownWindow: 300, PodStart: 15, Min: 1, Max: 200, Wait: 30}
}

// poisson builds a function whose per-minute counts are Poisson, so arrivals
// are a Poisson process.
func poisson(perSecond float64, days int) trace.Function {
	r := rand.New(rand.NewPCG(7, 7))
	fn := trace.Function{ID: "00000000000000000000000000000000"}
	for d := 0; d < days; d++ {
		day := trace.Day{Day: d + 1, Counts: make([]int32, 1440)}
		for m := range day.Counts {
			// Poisson by counting exponential gaps within a minute.
			n, t := int32(0), r.ExpFloat64()/perSecond
			for t < 60 {
				n++
				t += r.ExpFloat64() / perSecond
			}
			day.Counts[m] = n
		}
		fn.Days = append(fn.Days, day)
	}
	return fn
}

type fixed struct{ n int }

func (f *fixed) Desired(*Obs) int { return f.n }

// The simulator reproduces M/M/c theory with a fixed pool.
func TestMatchesErlangC(t *testing.T) {
	cfg := defaults()
	cfg.Min, cfg.Max, cfg.Wait = 10, 10, 0.5
	cfg.Service = func(u float64) float64 { return -math.Log(1 - u) } // exponential, mean 1 s
	res := Run(poisson(8, 2), &fixed{10}, cfg)
	got := float64(res.Late) / float64(res.Messages)
	want := sizing.LateProb(10, 8, 1, 1, 0.5)
	t.Logf("P(wait > 0.5 s) = %.4f over %d messages, Erlang C says %.4f", got, res.Messages, want)
	if math.Abs(got-want) > 0.01 {
		t.Error("simulator disagrees with Erlang C")
	}
	if math.Abs(res.ReplicaSeconds/(10*2*86400)-1) > 1e-9 {
		t.Errorf("replica-seconds = %g, want %d", res.ReplicaSeconds, 10*2*86400)
	}
}

// Simulated service times average to the trace's reported mean, whatever the
// skew of its percentiles.
func TestServiceMeanIsTheTracesAverage(t *testing.T) {
	d := trace.Day{AvgMs: 250, Pct: [7]float64{0, 2, 40, 100, 300, 5000, 60000}}
	scale := d.AvgMs / curveMean(&d)
	r := rand.New(rand.NewPCG(1, 1))
	sum, n := 0.0, 2_000_000
	for range n {
		sum += quantile(&d, r.Float64()) * scale
	}
	if got := sum / float64(n); math.Abs(got/d.AvgMs-1) > 0.02 {
		t.Errorf("mean service %.1f ms, want %.0f", got, d.AvgMs)
	}
	if scale > 1 {
		t.Errorf("this right-skewed curve should be scaled down, got factor %.2f", scale)
	}
}

type script struct{ f func(now float64) int }

func (s *script) Desired(o *Obs) int { return s.f(o.Now) }

// Scale-up is limited to max(+4, +100%) per sync; scale-down waits for the
// stabilization window.
func TestHPABehaviour(t *testing.T) {
	cfg := defaults()
	var seen []int
	cfg.OnSync = func(t float64, replicas, _ int) {
		if t <= 600 {
			seen = append(seen, replicas)
		}
	}
	m := &script{func(now float64) int {
		if now < 60 {
			return 20
		}
		return 1
	}}
	fn := trace.Function{ID: "00000000000000000000000000000000", Days: []trace.Day{{Counts: make([]int32, 1440)}}}
	Run(fn, m, cfg)
	// Syncs at 15, 30, 45: 1 -> 5 -> 10 -> 20. Last recommendation of 20 at
	// t=45, so the pool stays at 20 until the sync after t=345.
	want := map[int]int{0: 5, 1: 10, 2: 20, 21: 20, 22: 1}
	for i, n := range want {
		if seen[i] != n {
			t.Errorf("sync %d (t=%ds): %d replicas, want %d (all: %v)", i, (i+1)*15, seen[i], n, seen)
		}
	}
}
