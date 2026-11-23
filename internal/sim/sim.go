// Package sim replays a function's trace through a queue, a pool of
// single-message workers and the Kubernetes HPA control loop that KEDA drives,
// so scaling methods can be compared on identical arrivals and service times.
package sim

import (
	"encoding/binary"
	"encoding/hex"
	"math"
	"math/rand/v2"

	"github.com/harshit3355/keda-scaler-wait-slo/internal/trace"
)

// Config is the cluster and scenario. Defaults are Kubernetes' HPA defaults.
type Config struct {
	Sync       float64 // HPA sync period, s (15)
	Tolerance  float64 // HPA tolerance (0.1)
	DownWindow float64 // scale-down stabilization window, s (300)
	PodStart   float64 // pod creation to ready, s
	Min, Max   int     // replica bounds
	Wait       float64 // a message is late if it waited longer than this, s
	Bursty     bool    // a minute's messages all arrive in its first second
	Noise      float64 // sigma of a mean-1 lognormal factor on each service time
	NoUpLimit  bool    // no HPA scale-up rate limit
	// FreshInputs: Prometheus-based methods see the queue as it is now. By
	// default they see it one HPA sync (15 s) late, the mean age of a sample
	// scraped every 30 s.
	FreshInputs bool

	Service func(u float64) float64                // tests: service-time quantile function instead of the trace's
	OnSync  func(t float64, replicas, waiting int) // tests
}

// Result totals one run.
type Result struct {
	Messages, Late int64
	ReplicaSeconds float64
}

// Window is a sum of sync periods.
type Window struct {
	Arrivals, Done float64
	Sum, SumSq     float64 // service times of messages that finished
	Busy, Ready    float64 // pod-seconds, excluding terminating pods
}

func (w *Window) add(b Window) {
	w.Arrivals += b.Arrivals
	w.Done += b.Done
	w.Sum += b.Sum
	w.SumSq += b.SumSq
	w.Busy += b.Busy
	w.Ready += b.Ready
}

// Obs is what a scaling method sees at an HPA sync.
type Obs struct {
	Now               float64
	Replicas          int // spec replicas
	Ready, Unready    int // pods, excluding terminating ones
	Waiting, InFlight int
	PrevWaiting       int  // queue length one sync earlier, as a Prometheus scrape would show it
	Fresh             bool // Config.FreshInputs
	sync, tol         float64
	hist              []Window
}

// Window sums the trailing seconds of measurements, ending stale syncs ago.
func (o *Obs) Window(seconds float64, stale int) Window {
	var w Window
	n := int(math.Round(seconds / o.sync))
	for i := len(o.hist) - 1 - stale; i >= 0 && i >= len(o.hist)-stale-n; i-- {
		w.add(o.hist[i])
	}
	return w
}

// AverageValue is the HPA rule for an external metric with an AverageValue
// target, the type KEDA creates for its scalers.
func (o *Obs) AverageValue(v, target float64) int {
	if math.Abs(1-v/(target*float64(o.Replicas))) <= o.tol {
		return o.Replicas
	}
	return ceil(v / target)
}

// Utilization is the HPA rule for a resource utilization target. When scaling
// up, pods that are not ready yet count as idle.
func (o *Obs) Utilization(u, target float64) int {
	ratio := u / target
	if math.Abs(1-ratio) <= o.tol {
		return o.Replicas
	}
	if ratio > 1 && o.Unready > 0 {
		pods := float64(o.Ready + o.Unready)
		r := u * float64(o.Ready) / (target * pods)
		if r <= 1+o.tol {
			return o.Replicas
		}
		return ceil(r * pods)
	}
	return ceil(ratio * float64(o.Ready))
}

// Method turns observations into the HPA's desired replicas, before
// stabilization, rate limits and bounds.
type Method interface {
	Desired(o *Obs) int
}

type job struct{ end, svc float64 }

// Run simulates every day of fn. m must be fresh: methods keep state.
func Run(fn trace.Function, m Method, cfg Config) Result {
	seed := seedOf(fn.ID)
	g := gen{days: fn.Days, cfg: &cfg, ra: rand.New(rand.NewPCG(seed, 1)), rs: rand.New(rand.NewPCG(seed, 2)), minute: -1}
	for i := range fn.Days {
		g.scale = append(g.scale, fn.Days[i].AvgMs/curveMean(&fn.Days[i]))
	}
	end := float64(len(fn.Days)) * 86400
	inf := math.Inf(1)

	var (
		res      Result
		qT, qS   []float64 // waiting messages: arrival and service time
		qh       int
		busy     []job // min-heap on end
		idle     = cfg.Min
		starting []float64 // ready times, increasing
		sh       int
		draining int // busy pods that exit when their message is done
		cur      Window
		hist     []Window
		last     float64
		nextSync = cfg.Sync
		recs     []rec
		prevWait int
	)
	start := func(t float64) {
		res.Messages++
		if t-qT[qh] > cfg.Wait {
			res.Late++
		}
		busy = push(busy, job{t + qS[qh], qS[qh]})
		qh++
		if qh > 4096 && qh*2 > len(qT) {
			qT, qS, qh = append(qT[:0], qT[qh:]...), append(qS[:0], qS[qh:]...), 0
		}
	}
	at, as, more := g.next()
	for {
		tc, tr, ta := inf, inf, inf
		if len(busy) > 0 {
			tc = busy[0].end
		}
		if sh < len(starting) {
			tr = starting[sh]
		}
		if more {
			ta = at
		}
		t := min(tc, tr, ta, nextSync, end)
		dt := t - last
		res.ReplicaSeconds += float64(len(starting)-sh+idle+len(busy)) * dt
		cur.Busy += float64(len(busy)-draining) * dt
		cur.Ready += float64(idle+len(busy)-draining) * dt
		last = t
		if t == end {
			break
		}
		switch t {
		case tc:
			var j job
			busy, j = pop(busy)
			cur.Done++
			cur.Sum += j.svc
			cur.SumSq += j.svc * j.svc
			switch {
			case draining > 0:
				draining--
			case qh < len(qT):
				start(t)
			default:
				idle++
			}
		case tr:
			sh++
			if qh < len(qT) {
				start(t)
			} else {
				idle++
			}
			if sh > 1024 && sh*2 > len(starting) {
				starting, sh = append(starting[:0], starting[sh:]...), 0
			}
		case ta:
			cur.Arrivals++
			qT, qS = append(qT, at), append(qS, as)
			if idle > 0 {
				idle--
				start(t)
			}
			at, as, more = g.next()
		default: // HPA sync
			hist = append(hist, cur)
			cur = Window{}
			if len(hist) > 256 {
				hist = append(hist[:0], hist[len(hist)-128:]...)
			}
			spec := len(starting) - sh + idle + len(busy) - draining
			o := Obs{Now: t, Replicas: spec, Ready: idle + len(busy) - draining, Unready: len(starting) - sh,
				Waiting: len(qT) - qh, InFlight: len(busy) - draining, PrevWaiting: prevWait, Fresh: cfg.FreshInputs,
				sync: cfg.Sync, tol: cfg.Tolerance, hist: hist}
			want := hpa(m.Desired(&o), spec, t, &recs, &cfg)
			for ; want > spec; spec++ {
				starting = append(starting, t+cfg.PodStart)
			}
			for ; want < spec; spec-- {
				switch {
				case sh < len(starting): // newest not-ready pod first
					starting = starting[:len(starting)-1]
				case idle > 0:
					idle--
				default:
					// ponytail: pods are interchangeable, so the next busy pod
					// to finish exits rather than a particular one.
					draining++
				}
			}
			prevWait = o.Waiting
			nextSync += cfg.Sync
			if cfg.OnSync != nil {
				cfg.OnSync(t, spec, o.Waiting)
			}
		}
	}
	// Messages still waiting at the end: late if they already waited too long.
	for i := qh; i < len(qT); i++ {
		if end-qT[i] > cfg.Wait {
			res.Messages++
			res.Late++
		}
	}
	return res
}

type rec struct {
	t float64
	n int
}

// hpa applies the HPA's stabilization (scale up at once, scale down to the
// highest recommendation of the window), its default scale-up limit (the
// larger of +4 pods and +100% per period) and the replica bounds.
func hpa(desired, current int, now float64, recs *[]rec, cfg *Config) int {
	keep := (*recs)[:0]
	down := desired
	for _, r := range *recs {
		if r.t > now-cfg.DownWindow {
			keep = append(keep, r)
			down = max(down, r.n)
		}
	}
	*recs = append(keep, rec{now, desired})
	n := min(max(current, desired), down)
	if n > current && !cfg.NoUpLimit {
		n = min(n, max(current+4, 2*current))
	}
	return min(max(n, cfg.Min), cfg.Max)
}

// gen yields the trace's messages in time order: each minute's count spread
// uniformly over the minute (or its first second when bursty), each service
// time drawn from that day's execution-time percentiles.
type gen struct {
	days   []trace.Day
	scale  []float64 // per day: makes the mean service time the trace's average
	cfg    *Config
	ra, rs *rand.Rand
	day    int
	minute int
	times  []float64
	i      int
}

func (g *gen) next() (float64, float64, bool) {
	for g.i >= len(g.times) {
		g.minute++
		if g.minute == 1440 {
			g.minute = 0
			g.day++
		}
		if g.day == len(g.days) {
			return 0, 0, false
		}
		n := int(g.days[g.day].Counts[g.minute])
		base := float64(g.day)*86400 + float64(g.minute)*60
		width := 60.0
		if g.cfg.Bursty {
			width = 1
		}
		// Sorted uniforms from exponential spacings.
		g.times, g.i = g.times[:0], 0
		sum := 0.0
		for k := 0; k <= n; k++ {
			sum += g.ra.ExpFloat64()
			g.times = append(g.times, sum)
		}
		for k := 0; k < n; k++ {
			g.times[k] = base + width*g.times[k]/sum
		}
		g.times = g.times[:n]
	}
	t := g.times[g.i]
	g.i++
	var s float64
	if g.cfg.Service != nil {
		s = g.cfg.Service(g.rs.Float64())
	} else {
		s = max(quantile(&g.days[g.day], g.rs.Float64())*g.scale[g.day]/1000, 0.001)
	}
	if g.cfg.Noise > 0 {
		s *= math.Exp(g.cfg.Noise*g.rs.NormFloat64() - g.cfg.Noise*g.cfg.Noise/2)
	}
	return t, s, true
}

// quantile interpolates the day's percentiles log-linearly, in milliseconds
// (percentiles below 1 ms count as 1 ms). The trace's percentiles are of
// right-skewed 30-second averages; linear interpolation put the mean a median
// 1.33x above the trace's own average, log-linear 1.16x, so Run rescales each
// day to the reported average as well.
func quantile(d *trace.Day, u float64) float64 {
	q := trace.Quantiles
	i := 0
	for i < len(q)-2 && u > q[i+1] {
		i++
	}
	a, b := max(d.Pct[i], 1), max(d.Pct[i+1], 1)
	return a * math.Pow(b/a, (u-q[i])/(q[i+1]-q[i]))
}

// curveMean is the mean of quantile over u in [0, 1].
func curveMean(d *trace.Day) float64 {
	q := trace.Quantiles
	m := 0.0
	for i := 0; i < len(q)-1; i++ {
		a, b := max(d.Pct[i], 1), max(d.Pct[i+1], 1)
		seg := a
		if b/a > 1+1e-9 {
			seg = (b - a) / math.Log(b/a)
		}
		m += (q[i+1] - q[i]) * seg
	}
	return m
}

func seedOf(id string) uint64 {
	b, err := hex.DecodeString(id[:16])
	if err != nil {
		return 1
	}
	return binary.LittleEndian.Uint64(b)
}

func ceil(x float64) int { return int(math.Ceil(x - 1e-9)) }

func push(h []job, j job) []job {
	h = append(h, j)
	for i := len(h) - 1; i > 0; {
		p := (i - 1) / 2
		if h[p].end <= h[i].end {
			break
		}
		h[p], h[i] = h[i], h[p]
		i = p
	}
	return h
}

func pop(h []job) ([]job, job) {
	top := h[0]
	n := len(h) - 1
	h[0] = h[n]
	h = h[:n]
	for i := 0; ; {
		l, r, s := 2*i+1, 2*i+2, i
		if l < n && h[l].end < h[s].end {
			s = l
		}
		if r < n && h[r].end < h[s].end {
			s = r
		}
		if s == i {
			break
		}
		h[i], h[s] = h[s], h[i]
		i = s
	}
	return h, top
}
