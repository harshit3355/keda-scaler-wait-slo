// Package sizing picks how many workers a queue needs so that at most a given
// fraction of messages waits longer than a target before a worker picks it up.
package sizing

import "math"

// Inputs are what the scaler measures.
type Inputs struct {
	ArrivalRate float64 // messages per second
	ServiceMean float64 // seconds per message
	ServiceSCV  float64 // squared coefficient of variation of the service time; 1 for exponential
	Backlog     float64 // messages waiting now
}

// Target is the service level: at most LateFraction of messages wait longer
// than Wait seconds.
type Target struct {
	Wait         float64
	LateFraction float64
	Max          int     // upper bound on the answer
	PodStart     float64 // seconds before a new worker can take messages
}

// ErlangC is the probability that an arrival has to wait in an M/M/c queue
// with offered load a = arrival rate × mean service time.
func ErlangC(c int, a float64) float64 {
	if float64(c) <= a {
		return 1
	}
	b := 1.0 // Erlang B, by the usual recursion
	for k := 1; k <= c; k++ {
		b = a * b / (float64(k) + a*b)
	}
	return float64(c) * b / (float64(c) - a*(1-b))
}

// LateProb approximates P(wait > t) with c workers: the Erlang C probability
// of waiting times an exponential tail whose mean is scaled by
// (1 + scv) / 2 (Allen-Cunneen, Poisson arrivals). scv = 1 is exact M/M/c.
func LateProb(c int, a, mean, scv, t float64) float64 {
	if float64(c) <= a {
		return 1
	}
	return ErlangC(c, a) * math.Exp(-(float64(c)-a)/mean*t*2/(1+scv))
}

// Steady is the smallest c with LateProb(c) <= eps, at most max.
func Steady(a, mean, scv, t, eps float64, max int) int {
	if a <= 0 {
		return 0
	}
	// Walk c upward, carrying Erlang B so each step is O(1).
	b := 1.0
	for c := 1; c <= max; c++ {
		b = a * b / (float64(c) + a*b)
		if float64(c) <= a {
			continue
		}
		pw := float64(c) * b / (float64(c) - a*(1-b))
		if pw*math.Exp(-(float64(c)-a)/mean*t*2/(1+scv)) <= eps {
			return c
		}
	}
	return max
}

// Workers is the number of workers to run now: enough for the steady-state
// tail target, and enough to start the current backlog within the time a new
// worker has left (the wait target minus its start-up time) while keeping up
// with new arrivals. Each waiting message needs at most one extra worker; when
// service is shorter than that time, one worker can start several in time.
func Workers(in Inputs, tg Target) int {
	if in.ServiceMean <= 0 {
		return 0
	}
	a := in.ArrivalRate * in.ServiceMean
	c := Steady(a, in.ServiceMean, in.ServiceSCV, tg.Wait, tg.LateFraction, tg.Max)
	left := max(tg.Wait-tg.PodStart, in.ServiceMean)
	drain := ceil(a + in.Backlog*math.Min(1, in.ServiceMean/left))
	return min(max(c, drain), tg.Max)
}

// ceil ignores float noise just above an integer.
func ceil(x float64) int { return int(math.Ceil(x - 1e-9)) }
