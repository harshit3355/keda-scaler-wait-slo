// Command keda-scaler-wait-slo is a KEDA external scaler that sizes a worker
// Deployment for a wait-time target: at most lateFraction of messages wait
// longer than waitTargetSeconds before a worker picks them up. It reads the
// arrival rate, the backlog and the service time from Prometheus and reports
// the replica count it wants as a metric with a per-replica target of 1.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	pb "github.com/harshit3355/keda-scaler-wait-slo/externalscaler"
	"github.com/harshit3355/keda-scaler-wait-slo/internal/sizing"
)

var version = "dev"

const metricName = "wait-slo-replicas"

// config is one ScaledObject's trigger metadata.
type config struct {
	prometheus                           string
	arrivalQuery, backlogQuery, svcQuery string
	scvQuery                             string
	scv                                  float64
	target                               sizing.Target
	perReplica                           int
}

func parse(m map[string]string) (config, error) {
	c := config{
		prometheus:   m["prometheusAddress"],
		arrivalQuery: m["arrivalRateQuery"],
		backlogQuery: m["backlogQuery"],
		svcQuery:     m["serviceTimeQuery"],
		scvQuery:     m["serviceTimeSCVQuery"],
		scv:          1,
		target:       sizing.Target{LateFraction: 0.01, Max: 100},
		perReplica:   1,
	}
	for _, k := range []string{"prometheusAddress", "arrivalRateQuery", "backlogQuery", "serviceTimeQuery", "waitTargetSeconds"} {
		if m[k] == "" {
			return c, fmt.Errorf("metadata %s is required", k)
		}
	}
	var err error
	num := func(key string, dst *float64, ok func(float64) bool) {
		if s, set := m[key]; set && err == nil {
			v, e := strconv.ParseFloat(s, 64)
			if e != nil || !ok(v) {
				err = fmt.Errorf("metadata %s: invalid value %q", key, s)
				return
			}
			*dst = v
		}
	}
	positive := func(v float64) bool { return v > 0 }
	whole := func(v float64) bool { return v >= 1 && v == math.Trunc(v) }
	var maxR, per float64 = 100, 1
	num("waitTargetSeconds", &c.target.Wait, positive)
	num("lateFraction", &c.target.LateFraction, func(v float64) bool { return v > 0 && v < 1 })
	num("serviceTimeSCV", &c.scv, func(v float64) bool { return v >= 0 })
	num("podStartSeconds", &c.target.PodStart, func(v float64) bool { return v >= 0 })
	num("maxReplicas", &maxR, whole)
	num("messagesPerReplica", &per, whole)
	c.perReplica = int(per)
	c.target.Max = int(maxR) * c.perReplica
	return c, err
}

type server struct {
	pb.UnimplementedExternalScalerServer
	http *http.Client

	mu   sync.Mutex
	last map[string]float64 // last good service mean and SCV per ScaledObject
}

// query runs an instant query that must return one sample. No samples gives
// NaN, which callers treat as "no data yet".
func (s *server) query(ctx context.Context, addr, q string) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr+"/api/v1/query?query="+url.QueryEscape(q), nil)
	if err != nil {
		return 0, err
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var r struct {
		Status string `json:"status"`
		Error  string `json:"error"`
		Data   struct {
			ResultType string          `json:"resultType"`
			Result     json.RawMessage `json:"result"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return 0, fmt.Errorf("query %q: %w", q, err)
	}
	if r.Status != "success" {
		return 0, fmt.Errorf("query %q: %s", q, r.Error)
	}
	var sample [2]any
	switch r.Data.ResultType {
	case "scalar":
		err = json.Unmarshal(r.Data.Result, &sample)
	case "vector":
		var v []struct {
			Value [2]any `json:"value"`
		}
		if err = json.Unmarshal(r.Data.Result, &v); err == nil {
			switch len(v) {
			case 0:
				return math.NaN(), nil
			case 1:
				sample = v[0].Value
			default:
				return 0, fmt.Errorf("query %q returned %d series; wrap it in sum()", q, len(v))
			}
		}
	default:
		err = fmt.Errorf("unsupported result type %q", r.Data.ResultType)
	}
	if err != nil {
		return 0, fmt.Errorf("query %q: %w", q, err)
	}
	str, _ := sample[1].(string)
	return strconv.ParseFloat(str, 64)
}

// replicas is the replica count the ScaledObject's target asks for.
func (s *server) replicas(ctx context.Context, ref *pb.ScaledObjectRef) (int, sizing.Inputs, error) {
	c, err := parse(ref.ScalerMetadata)
	if err != nil {
		return 0, sizing.Inputs{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var in sizing.Inputs
	if in.ArrivalRate, err = s.query(ctx, c.prometheus, c.arrivalQuery); err != nil {
		return 0, in, err
	}
	if in.Backlog, err = s.query(ctx, c.prometheus, c.backlogQuery); err != nil {
		return 0, in, err
	}
	if in.ServiceMean, err = s.query(ctx, c.prometheus, c.svcQuery); err != nil {
		return 0, in, err
	}
	in.ServiceSCV = c.scv
	if c.scvQuery != "" {
		if in.ServiceSCV, err = s.query(ctx, c.prometheus, c.scvQuery); err != nil {
			return 0, in, err
		}
	}
	in.ArrivalRate, in.Backlog = zeroIfNaN(in.ArrivalRate), zeroIfNaN(in.Backlog)

	// Nothing finished in the query window: keep the last estimate, as the
	// workers are the same.
	key := ref.Namespace + "/" + ref.Name
	s.mu.Lock()
	if !math.IsNaN(in.ServiceMean) && in.ServiceMean > 0 {
		s.last[key+"/mean"] = in.ServiceMean
	} else {
		in.ServiceMean = s.last[key+"/mean"]
	}
	if !math.IsNaN(in.ServiceSCV) && in.ServiceSCV >= 0 {
		s.last[key+"/scv"] = in.ServiceSCV
	} else if v, ok := s.last[key+"/scv"]; ok {
		in.ServiceSCV = v
	} else {
		in.ServiceSCV = 1
	}
	s.mu.Unlock()
	if in.ServiceMean == 0 {
		if in.ArrivalRate == 0 && in.Backlog == 0 {
			return 0, in, nil
		}
		// No message has finished yet, for example right after scaling up
		// from zero: run one worker to measure the service time. (An error
		// here would leave KEDA's trigger failing and the pool at zero.)
		return 1, in, nil
	}
	w := sizing.Workers(in, c.target)
	return (w + c.perReplica - 1) / c.perReplica, in, nil
}

func zeroIfNaN(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}

func (s *server) IsActive(ctx context.Context, ref *pb.ScaledObjectRef) (*pb.IsActiveResponse, error) {
	c, err := parse(ref.ScalerMetadata)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rate, err := s.query(ctx, c.prometheus, c.arrivalQuery)
	if err != nil {
		return nil, err
	}
	backlog, err := s.query(ctx, c.prometheus, c.backlogQuery)
	if err != nil {
		return nil, err
	}
	return &pb.IsActiveResponse{Result: zeroIfNaN(rate) > 0 || zeroIfNaN(backlog) > 0}, nil
}

func (s *server) GetMetricSpec(_ context.Context, ref *pb.ScaledObjectRef) (*pb.GetMetricSpecResponse, error) {
	if _, err := parse(ref.ScalerMetadata); err != nil {
		return nil, err
	}
	return &pb.GetMetricSpecResponse{MetricSpecs: []*pb.MetricSpec{{MetricName: metricName, TargetSize: 1, TargetSizeFloat: 1}}}, nil
}

func (s *server) GetMetrics(ctx context.Context, req *pb.GetMetricsRequest) (*pb.GetMetricsResponse, error) {
	n, in, err := s.replicas(ctx, req.ScaledObjectRef)
	ref := req.ScaledObjectRef
	if err != nil {
		log.Printf("%s/%s: %v", ref.Namespace, ref.Name, err)
		return nil, err
	}
	log.Printf("%s/%s: arrivals %.3g/s, backlog %.0f, service %.3gs (scv %.2g) -> %d replicas",
		ref.Namespace, ref.Name, in.ArrivalRate, in.Backlog, in.ServiceMean, in.ServiceSCV, n)
	return &pb.GetMetricsResponse{MetricValues: []*pb.MetricValue{{MetricName: metricName, MetricValue: int64(n), MetricValueFloat: float64(n)}}}, nil
}

func main() {
	addr := flag.String("listen", ":6000", "gRPC listen address")
	flag.Parse()
	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	g := grpc.NewServer()
	pb.RegisterExternalScalerServer(g, &server{http: &http.Client{}, last: map[string]float64{}})
	healthpb.RegisterHealthServer(g, health.NewServer())
	log.Printf("keda-scaler-wait-slo %s listening on %s", version, *addr)
	log.Fatal(g.Serve(lis))
}
