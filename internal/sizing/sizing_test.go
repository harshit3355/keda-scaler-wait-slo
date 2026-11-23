package sizing

import (
	"math"
	"testing"
)

func TestErlangCKnownValues(t *testing.T) {
	for _, tc := range []struct {
		c    int
		a    float64
		want float64
	}{
		{2, 1, 1.0 / 3}, // M/M/2 at 50% utilisation
		{1, 0.5, 0.5},   // M/M/1: P(wait) = utilisation
		{10, 8, 0.4092}, // standard staffing table
		{3, 3, 1},       // saturated
	} {
		if got := ErlangC(tc.c, tc.a); math.Abs(got-tc.want) > 5e-4 {
			t.Errorf("ErlangC(%d, %g) = %.4f, want %.4f", tc.c, tc.a, got, tc.want)
		}
	}
}

func TestSteadyIsSmallestThatMeetsTarget(t *testing.T) {
	for _, a := range []float64{0.3, 4, 37.5} {
		for _, eps := range []float64{0.1, 0.01, 0.001} {
			c := Steady(a, 2, 1, 5, eps, 1000)
			if LateProb(c, a, 2, 1, 5) > eps {
				t.Errorf("a=%g eps=%g: c=%d misses the target", a, eps, c)
			}
			if c > 1 && float64(c-1) > a && LateProb(c-1, a, 2, 1, 5) <= eps {
				t.Errorf("a=%g eps=%g: c-1=%d already meets it", a, eps, c-1)
			}
		}
	}
	if Steady(50, 1, 1, 1, 1e-6, 20) != 20 {
		t.Error("Steady should stop at max")
	}
}

func TestVariabilityNeedsMoreWorkers(t *testing.T) {
	low := Steady(10, 1, 0, 0.5, 0.01, 100)
	exp := Steady(10, 1, 1, 0.5, 0.01, 100)
	high := Steady(10, 1, 4, 0.5, 0.01, 100)
	if !(low <= exp && exp < high) {
		t.Errorf("want deterministic <= exponential < heavy tail, got %d %d %d", low, exp, high)
	}
}

func TestBacklogDrain(t *testing.T) {
	tg := Target{Wait: 30, LateFraction: 0.01, Max: 100}
	// Long jobs: each waiting message needs its own worker.
	if got := Workers(Inputs{ServiceMean: 60, ServiceSCV: 1, Backlog: 10}, tg); got != 10 {
		t.Errorf("long jobs, 10 waiting: got %d workers, want 10", got)
	}
	// Short jobs: one worker starts ten of them within 30 s.
	if got := Workers(Inputs{ServiceMean: 3, ServiceSCV: 1, Backlog: 10}, tg); got != 1 {
		t.Errorf("short jobs, 10 waiting: got %d workers, want 1", got)
	}
	// Workers take 20 s to start, so 10 s of the 30 s target are left:
	// 10 waiting × 3 s / 10 s = 3 workers.
	slow := tg
	slow.PodStart = 20
	if got := Workers(Inputs{ServiceMean: 3, ServiceSCV: 1, Backlog: 10}, slow); got != 3 {
		t.Errorf("short jobs, 10 waiting, 20 s start: got %d workers, want 3", got)
	}
	// Start-up longer than the target: one worker per waiting message.
	slow.PodStart = 40
	if got := Workers(Inputs{ServiceMean: 3, ServiceSCV: 1, Backlog: 10}, slow); got != 10 {
		t.Errorf("short jobs, 10 waiting, 40 s start: got %d workers, want 10", got)
	}
	// Idle queue: nothing to run.
	if got := Workers(Inputs{ServiceMean: 3, ServiceSCV: 1}, tg); got != 0 {
		t.Errorf("idle: got %d, want 0", got)
	}
	// The backlog never lowers the steady-state answer.
	base := Workers(Inputs{ArrivalRate: 2, ServiceMean: 3, ServiceSCV: 1}, tg)
	if got := Workers(Inputs{ArrivalRate: 2, ServiceMean: 3, ServiceSCV: 1, Backlog: 1}, tg); got < base {
		t.Errorf("backlog lowered the answer: %d < %d", got, base)
	}
}
