// Command app is the e2e workload, on a Redis list.
//
//	app producer -redis redis:6379   Poisson arrivals at e2e:rate per second, exponential
//	                                 service times with mean e2e:service seconds (both Redis
//	                                 keys, read continuously); serves the queue's metrics on :8080
//	app worker -redis redis:6379 -wait 2
//	                                 takes one message at a time and sleeps its service time;
//	                                 counts messages that waited longer than -wait seconds
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// conn is a minimal RESP client: one command at a time.
type conn struct {
	c net.Conn
	r *bufio.Reader
}

func dial(addr string) *conn {
	for {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			return &conn{c, bufio.NewReader(c)}
		}
		log.Printf("redis: %v", err)
		time.Sleep(time.Second)
	}
}

func (c *conn) do(args ...string) any {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := io.WriteString(c.c, b.String()); err != nil {
		log.Fatalf("redis %s: %v", args[0], err)
	}
	v, err := c.read()
	if err != nil {
		log.Fatalf("redis %s: %v", args[0], err)
	}
	return v
}

func (c *conn) read() (any, error) {
	line, err := c.r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSuffix(line, "\r\n")
	if line == "" {
		return nil, errors.New("empty reply")
	}
	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return nil, errors.New(line[1:])
	case ':':
		return strconv.ParseInt(line[1:], 10, 64)
	case '$', '*':
		n, err := strconv.Atoi(line[1:])
		if err != nil || n < 0 {
			return nil, err
		}
		if line[0] == '$' {
			buf := make([]byte, n+2)
			if _, err := io.ReadFull(c.r, buf); err != nil {
				return nil, err
			}
			return string(buf[:n]), nil
		}
		out := make([]any, n)
		for i := range out {
			if out[i], err = c.read(); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("bad reply %q", line)
}

func num(v any) float64 {
	s, _ := v.(string)
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func producer(addr string) {
	c := dial(addr)
	m := dial(addr)
	var mu sync.Mutex
	http.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		vals, _ := m.do("MGET", "e2e:enqueued", "e2e:done", "e2e:svc_sum", "e2e:svc_sq", "e2e:late").([]any)
		backlog, _ := m.do("LLEN", "e2e:jobs").(int64)
		mu.Unlock()
		if len(vals) != 5 {
			http.Error(w, "redis", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintf(w, "# TYPE queue_enqueued_total counter\nqueue_enqueued_total %g\n", num(vals[0]))
		fmt.Fprintf(w, "# TYPE queue_done_total counter\nqueue_done_total %g\n", num(vals[1]))
		fmt.Fprintf(w, "# TYPE queue_service_seconds_sum counter\nqueue_service_seconds_sum %g\n", num(vals[2]))
		fmt.Fprintf(w, "# TYPE queue_service_seconds_squares_sum counter\nqueue_service_seconds_squares_sum %g\n", num(vals[3]))
		fmt.Fprintf(w, "# TYPE queue_late_total counter\nqueue_late_total %g\n", num(vals[4]))
		fmt.Fprintf(w, "# TYPE queue_backlog gauge\nqueue_backlog %d\n", backlog)
	})
	go func() { log.Fatal(http.ListenAndServe(":8080", nil)) }()
	for {
		rate := num(c.do("GET", "e2e:rate"))
		mean := num(c.do("GET", "e2e:service"))
		if rate <= 0 || mean <= 0 {
			time.Sleep(time.Second)
			continue
		}
		// Poisson: exponential gaps; settings are re-read at least every second.
		gap := rand.ExpFloat64() / rate
		time.Sleep(time.Duration(min(gap, 1) * float64(time.Second)))
		if gap > 1 {
			continue
		}
		ms := rand.ExpFloat64() * mean * 1000
		c.do("LPUSH", "e2e:jobs", fmt.Sprintf("%d:%.0f", time.Now().UnixNano(), ms))
		c.do("INCR", "e2e:enqueued")
	}
}

func worker(addr string, wait float64) {
	c := dial(addr)
	var stop atomic.Bool
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	go func() { <-sig; stop.Store(true) }()
	for !stop.Load() {
		reply, _ := c.do("BRPOP", "e2e:jobs", "1").([]any)
		if len(reply) != 2 {
			continue
		}
		enq, ms, _ := strings.Cut(reply[1].(string), ":")
		ns, _ := strconv.ParseInt(enq, 10, 64)
		svc, _ := strconv.ParseFloat(ms, 64)
		waited := time.Since(time.Unix(0, ns)).Seconds()
		time.Sleep(time.Duration(svc * float64(time.Millisecond)))
		s := svc / 1000
		c.do("INCR", "e2e:done")
		c.do("INCRBYFLOAT", "e2e:svc_sum", strconv.FormatFloat(s, 'f', 6, 64))
		c.do("INCRBYFLOAT", "e2e:svc_sq", strconv.FormatFloat(s*s, 'f', 6, 64))
		if waited > wait {
			c.do("INCR", "e2e:late")
		}
	}
	log.Print("stopping after the current message")
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: app producer|worker [flags]")
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	addr := fs.String("redis", "redis:6379", "Redis address")
	wait := fs.Float64("wait", 2, "worker: a message is late if it waited longer than this, seconds")
	fs.Parse(os.Args[2:])
	switch os.Args[1] {
	case "producer":
		producer(*addr)
	case "worker":
		worker(*addr, *wait)
	default:
		log.Fatalf("unknown mode %q", os.Args[1])
	}
}
