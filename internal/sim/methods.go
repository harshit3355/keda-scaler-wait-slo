package sim

import "github.com/harshit3355/keda-scaler-wait-slo/internal/sizing"

// QueueLength is KEDA's queue scalers: a target number of messages per
// replica, counting messages being processed as well as waiting ones (as
// KEDA's RabbitMQ QueueLength mode and its SQS scaler do by default). It reads
// the broker live.
type QueueLength struct{ PerReplica float64 }

func (q *QueueLength) Desired(o *Obs) int {
	return o.AverageValue(float64(o.Waiting+o.InFlight), q.PerReplica)
}

// CPU is a plain HPA CPU-utilization target, with a busy worker at 100% CPU
// and an idle one at 0% (the best case for CPU scaling: CPU-bound work). The
// utilization is averaged over the last 30 s, like a metrics-server window.
type CPU struct{ Target float64 }

func (c *CPU) Desired(o *Obs) int {
	w := o.Window(30, 0)
	if w.Ready == 0 {
		return o.Replicas
	}
	return o.Utilization(w.Busy/w.Ready, c.Target)
}

// WaitSLO sizes the pool for "at most Late of messages wait longer than Wait".
// With Variability and Backlog off it is plain Erlang C (M/M/c), the baseline
// from published KEDA external-scaler tutorials. Inputs come from Prometheus
// in the real scaler, so they are one sync stale here: arrival rate over the
// last minute, service-time mean and variability over the last five minutes.
type WaitSLO struct {
	Wait, Late           float64
	Max                  int
	Variability, Backlog bool
	PodStart             float64 // start the backlog within Wait - PodStart; 0 = within Wait

	mean, scv float64 // last good estimate, kept while nothing finishes
}

func (w *WaitSLO) Desired(o *Obs) int {
	stale, backlog := 1, o.PrevWaiting
	if o.Fresh {
		stale, backlog = 0, o.Waiting
	}
	if s := o.Window(300, stale); s.Done > 0 {
		w.mean = s.Sum / s.Done
		w.scv = max(0, s.SumSq/s.Done/(w.mean*w.mean)-1)
	}
	if w.mean == 0 {
		return o.Replicas // nothing has finished yet
	}
	in := sizing.Inputs{ArrivalRate: o.Window(60, stale).Arrivals / 60, ServiceMean: w.mean, ServiceSCV: 1}
	if w.Variability {
		in.ServiceSCV = w.scv
	}
	if w.Backlog {
		in.Backlog = float64(backlog)
	}
	c := sizing.Workers(in, sizing.Target{Wait: w.Wait, LateFraction: w.Late, Max: w.Max, PodStart: w.PodStart})
	return o.AverageValue(float64(c), 1)
}
