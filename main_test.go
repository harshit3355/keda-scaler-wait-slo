package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pb "github.com/harshit3355/keda-scaler-wait-slo/externalscaler"
	"github.com/harshit3355/keda-scaler-wait-slo/internal/sizing"
)

// fakeProm answers instant queries from a map; a missing query is an empty vector.
func fakeProm(t *testing.T, values map[string]string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		switch v, ok := values[q]; {
		case q == "many":
			fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1,"1"]},{"metric":{},"value":[1,"2"]}]}}`)
		case ok:
			fmt.Fprintf(w, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1,%q]}]}}`, v)
		default:
			fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[]}}`)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func ref(addr string, extra ...string) *pb.ScaledObjectRef {
	m := map[string]string{
		"prometheusAddress": addr, "arrivalRateQuery": "rate", "backlogQuery": "backlog",
		"serviceTimeQuery": "svc", "waitTargetSeconds": "30", "lateFraction": "0.01",
	}
	for i := 0; i+1 < len(extra); i += 2 {
		m[extra[i]] = extra[i+1]
	}
	return &pb.ScaledObjectRef{Name: "worker", Namespace: "default", ScalerMetadata: m}
}

func metric(t *testing.T, s *server, r *pb.ScaledObjectRef) int64 {
	t.Helper()
	resp, err := s.GetMetrics(context.Background(), &pb.GetMetricsRequest{ScaledObjectRef: r, MetricName: metricName})
	if err != nil {
		t.Fatal(err)
	}
	return resp.MetricValues[0].MetricValue
}

func TestGetMetricsSizesForTheTarget(t *testing.T) {
	values := map[string]string{"rate": "12", "backlog": "40", "svc": "2.5", "scv": "3"}
	p := fakeProm(t, values)
	s := &server{http: http.DefaultClient, last: map[string]float64{}}
	tg := sizing.Target{Wait: 30, LateFraction: 0.01, Max: 100}

	want := sizing.Workers(sizing.Inputs{ArrivalRate: 12, ServiceMean: 2.5, ServiceSCV: 1, Backlog: 40}, tg)
	if got := metric(t, s, ref(p.URL)); got != int64(want) {
		t.Errorf("default SCV: got %d replicas, want %d", got, want)
	}
	want = sizing.Workers(sizing.Inputs{ArrivalRate: 12, ServiceMean: 2.5, ServiceSCV: 3, Backlog: 40}, tg)
	if got := metric(t, s, ref(p.URL, "serviceTimeSCVQuery", "scv")); got != int64(want) {
		t.Errorf("SCV from Prometheus: got %d replicas, want %d", got, want)
	}
	// Slow pod start: the backlog must start within the time left.
	slow := tg
	slow.PodStart = 20
	wantSlow := sizing.Workers(sizing.Inputs{ArrivalRate: 12, ServiceMean: 2.5, ServiceSCV: 3, Backlog: 40}, slow)
	if got := metric(t, s, ref(p.URL, "serviceTimeSCVQuery", "scv", "podStartSeconds", "20")); got != int64(wantSlow) || wantSlow <= want {
		t.Errorf("podStartSeconds 20: got %d replicas, want %d (more than %d)", got, wantSlow, want)
	}
	// Two messages per replica: half the pods, rounded up.
	if got := metric(t, s, ref(p.URL, "serviceTimeSCVQuery", "scv", "messagesPerReplica", "2")); got != int64((want+1)/2) {
		t.Errorf("messagesPerReplica 2: got %d, want %d", got, (want+1)/2)
	}

	// Nothing finished in the window: the last service time is reused.
	delete(values, "svc")
	if got := metric(t, s, ref(p.URL, "serviceTimeSCVQuery", "scv")); got != int64(want) {
		t.Errorf("no service data: got %d, want the earlier %d", got, want)
	}
	// A different ScaledObject has no earlier value, as after scaling up from
	// zero: one worker, to measure the service time.
	other := ref(p.URL)
	other.Name = "other"
	if got := metric(t, s, other); got != 1 {
		t.Errorf("no service time ever seen, messages waiting: got %d replicas, want 1", got)
	}
}

func TestIsActive(t *testing.T) {
	p := fakeProm(t, map[string]string{"rate": "0", "backlog": "3"})
	s := &server{http: http.DefaultClient, last: map[string]float64{}}
	resp, err := s.IsActive(context.Background(), ref(p.URL))
	if err != nil || !resp.Result {
		t.Errorf("backlog 3: active=%v err=%v, want active", resp.GetResult(), err)
	}
	p2 := fakeProm(t, map[string]string{"rate": "0", "backlog": "0"})
	if resp, _ := s.IsActive(context.Background(), ref(p2.URL)); resp.Result {
		t.Error("idle queue reported active")
	}
}

func TestRejectsBadMetadata(t *testing.T) {
	p := fakeProm(t, nil)
	for _, extra := range [][]string{
		{"waitTargetSeconds", ""},
		{"lateFraction", "1.5"},
		{"messagesPerReplica", "0.5"},
		{"backlogQuery", "many"},
	} {
		s := &server{http: http.DefaultClient, last: map[string]float64{"default/worker/mean": 1}}
		_, err := s.GetMetrics(context.Background(), &pb.GetMetricsRequest{ScaledObjectRef: ref(p.URL, extra...)})
		if err == nil {
			t.Errorf("%v: want an error", extra)
		} else if extra[1] == "many" && !strings.Contains(err.Error(), "sum()") {
			t.Errorf("multiple series: unhelpful error %v", err)
		}
	}
}
