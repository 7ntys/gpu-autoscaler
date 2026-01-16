package scaler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"math"
	"net"
	neturl "net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	prominternal "github.com/7ntys/gpu-autoscaler/app/scalers/keda-gpu-scaler/internal/prom"
	"github.com/kedacore/keda/v2/pkg/scalers/externalscaler"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

type state struct {
	active     bool
	value      float64
	transition time.Time
}

// ExternalScalerServer implements KEDA's ExternalScaler gRPC service.
type ExternalScalerServer struct {
	externalscaler.UnimplementedExternalScalerServer
	logger *slog.Logger
	mutex  sync.Mutex
	states map[string]*state
}

// NewServer constructs a new ExternalScalerServer.
func NewServer(logger *slog.Logger) *ExternalScalerServer {

	states := make(map[string]*state)

	return &ExternalScalerServer{logger: logger, states: states}
}

// IsActive determines if the scaler should be active based on the configured query.
//
// Supported metadata keys on ScaledObjectRef.scalerMetadata:
// - prometheusUrl (required): Prometheus base URL, e.g. http://prometheus:9090
// - query (required): PromQL query that returns a scalar value
// - activationThreshold (optional): float threshold above which the scaler is active (default: 0)
func (s *ExternalScalerServer) IsActive(ctx context.Context, ref *externalscaler.ScaledObjectRef) (*externalscaler.IsActiveResponse, error) {
	if ref == nil || ref.ScalerMetadata == nil {
		return nil, status.Error(codes.InvalidArgument, "missing scaled object reference or metadata")
	}
	cfg, err := parseConfig(ref.ScalerMetadata)
	if err != nil {
		return nil, err
	}

	data, _, err := queryMetrics(ctx, cfg.promURL, cfg.timeoutSec, cfg.metrics)

	if err != nil {
		return nil, err
	}

	res, err := evaluatePolicy(cfg, data)
	if err != nil {
		return nil, err
	}

	var val float64
	if cfg.policy == "weighted" {
		val = res.Score
	} else {
		val = res.MaxValue
	}

	// Getting key : namespace/name
	namespace := strings.TrimSpace(ref.Namespace)
	name := strings.TrimSpace(ref.Name)
	if namespace == "" {
		namespace = strings.TrimSpace(ref.ScalerMetadata["scaledObjectNamespace"])
	}
	if namespace == "" {
		namespace = strings.TrimSpace(ref.ScalerMetadata["namespace"])
	}
	if name == "" {
		name = strings.TrimSpace(ref.ScalerMetadata["scaledObjectName"])
	}
	if name == "" {
		name = strings.TrimSpace(ref.ScalerMetadata["name"])
	}
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "missing scaled object name")
	}
	if namespace == "" {
		return nil, status.Error(codes.InvalidArgument, "missing scaled object namespace")
	}
	key := namespace + "/" + name

	s.mutex.Lock()
	defer s.mutex.Unlock()
	now := time.Now()

	st, ok := s.states[key]
	if !ok {
		st = &state{active: res.Active, value: val, transition: now}
		s.states[key] = st
		return &externalscaler.IsActiveResponse{Result: st.active}, nil
	}

	// Compute hysteresis
	thrUp := cfg.activationThreshold
	thrDown := cfg.activationThreshold
	if cfg.activationThreshold != 0 && cfg.hysteresisPercent > 0 {
		thrUp = cfg.activationThreshold * (1 + cfg.hysteresisPercent)
		thrDown = cfg.activationThreshold * (1 - cfg.hysteresisPercent)
		if thrDown < 0 {
			thrDown = 0
		}
	}

	nextActive := st.active
	if st.active {
		if approxLTE(val, thrDown) {
			nextActive = false
		}
	} else {
		if approxGTE(val, thrUp) {
			nextActive = true
		}
	}

	cooldown := time.Duration(cfg.cooldownSeconds) * time.Second
	if cooldown < 0 {
		cooldown = 0
	}

	if nextActive != st.active {
		if cooldown == 0 || now.Sub(st.transition) >= cooldown {
			st.active = nextActive
			st.transition = now
		}
	}

	st.value = val

	return &externalscaler.IsActiveResponse{Result: st.active}, nil
}

type PolicyResult struct {
	Active   bool
	Score    float64
	MaxValue float64
}

const tolerance = 1e-9

func approxLTE(a, b float64) bool {
	if a <= b {
		return true
	}
	return math.Abs(a-b) <= tolerance*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func approxGTE(a, b float64) bool {
	if a >= b {
		return true
	}
	return math.Abs(a-b) <= tolerance*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func evaluatePolicy(cfg Config, values map[string]float64) (PolicyResult, error) {
	res := PolicyResult{Active: false, MaxValue: 0, Score: 0}
	thr := cfg.activationThreshold
	anyAbove, allAbove := false, true

	for _, metric := range cfg.metrics {
		val := values[metric.Name]
		res.MaxValue = max(res.MaxValue, val)
		if val > thr {
			anyAbove = true
		} else {
			allAbove = false
		}
		res.Score += metric.Weight * val
	}
	switch cfg.policy {
	case "or":
		res.Active = anyAbove
	case "and":
		res.Active = allAbove
	case "weighted":
		res.Active = res.Score > thr
	default:
		//
	}
	return res, nil
}

// GetMetricSpec returns the metric name and target that KEDA should use.
//
// Supported metadata keys:
// - metricName (optional): Name of the metric KEDA will reference (default: gpu_external_metric)
// - targetSize (optional): Target value for the metric as an integer (default: 1)
func (s *ExternalScalerServer) GetMetricSpec(ctx context.Context, ref *externalscaler.ScaledObjectRef) (*externalscaler.GetMetricSpecResponse, error) {
	if ref == nil {
		return nil, status.Error(codes.InvalidArgument, "missing scaled object reference")
	}
	s.logger.Info("GetMetricSpec metadata")
	metricName := ref.ScalerMetadata["metricName"]
	if metricName == "" {
		metricName = "gpu_external_metric"
	}
	// KEDA expects an int64 target size
	target := parseInt64Default(ref.ScalerMetadata["targetSize"], 1)

	return &externalscaler.GetMetricSpecResponse{
		MetricSpecs: []*externalscaler.MetricSpec{
			{MetricName: metricName, TargetSize: target},
		},
	}, nil
}

// Iterate & query all the metrics needed
func queryMetrics(ctx context.Context, promUrl string, timeoutSec float64, metrics []Metric) (values map[string]float64, noData map[string]bool, err error) {
	values, noData = make(map[string]float64), make(map[string]bool)

	for _, metric := range metrics {
		v, nd, e := queryValue(ctx, promUrl, metric.Query, timeoutSec)
		if e != nil {
			return nil, nil, e
		}
		values[metric.Name] = v
		noData[metric.Name] = nd
	}
	return values, noData, nil
}

// Query prom for a metric
func queryValue(ctx context.Context, promUrl string, query string, timeoutSec float64) (value float64, nd bool, err error) {
	client, err := prominternal.NewClient(promUrl, query, timeoutSec)
	if err != nil {
		return 0, false, err
	}
	v, err := client.QueryScalar(ctx)
	if err != nil {
		if errors.Is(err, prominternal.ErrNoData) {
			return 0, true, nil
		}
		return 0, false, err
	}
	return v, false, nil
}

// GetMetrics queries Prometheus and returns the current metric value for the requested metric.
//
// Supported metadata keys:
// - prometheusUrl (required)
// - query (required)
func (s *ExternalScalerServer) GetMetrics(ctx context.Context, req *externalscaler.GetMetricsRequest) (*externalscaler.GetMetricsResponse, error) {
	if req == nil || req.ScaledObjectRef == nil || req.ScaledObjectRef.ScalerMetadata == nil {
		return nil, status.Error(codes.InvalidArgument, "missing request or metadata")
	}
	cfg, err := parseConfig(req.ScaledObjectRef.ScalerMetadata)
	if err != nil {
		return nil, err
	}

	data, _, err := queryMetrics(ctx, cfg.promURL, cfg.timeoutSec, cfg.metrics)

	if err != nil {
		return nil, err
	}

	metricName := req.MetricName
	if metricName == "" {
		metricName = req.ScaledObjectRef.ScalerMetadata["metricName"]
		if metricName == "" {
			metricName = "gpu_external_metric"
		}
	}
	res, err := evaluatePolicy(cfg, data)

	if err != nil {
		return nil, err
	}

	var value float64
	if cfg.policy == "weighted" {
		value = res.Score
	} else {
		value = res.MaxValue
	}

	value = math.Round(value)

	return &externalscaler.GetMetricsResponse{
		MetricValues: []*externalscaler.MetricValue{
			{MetricName: metricName, MetricValue: int64(value)},
		},
	}, nil

}

// StartServer starts a gRPC server that serves the ExternalScaler service on the given address.
// Example listenAddr: ":8080" or "0.0.0.0:8080".
func StartServer(ctx context.Context, listenAddr string, logger *slog.Logger) error {
	l, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	externalscaler.RegisterExternalScalerServer(grpcServer, NewServer(logger))

	// Register gRPC Health Server
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("externalscaler.ExternalScaler", grpc_health_v1.HealthCheckResponse_SERVING)

	// Stop gracefully on context cancellation.
	go func() {
		<-ctx.Done()
		grpcServer.GracefulStop()
		_ = l.Close()
	}()

	return grpcServer.Serve(l)
}

// redactMeta extracts safe-to-log attributes from metadata.
func redactMeta(md map[string]string) (promHost string, timeoutSec float64, queryHash string) {
	promURL := strings.TrimSpace(md["prometheusUrl"])
	if promURL == "" {
		promURL = strings.TrimSpace(md["promURL"])
	}
	if u, err := neturl.Parse(promURL); err == nil {
		promHost = u.Host
	}
	timeoutSec = parseFloatDefault(md["timeout"], 5)
	q := md["query"]
	if q != "" {
		sum := sha256.Sum256([]byte(q))
		// Use first 12 hex chars to keep logs compact
		queryHash = hex.EncodeToString(sum[:])[:12]
	}
	return
}

func parseFloatDefault(s string, def float64) float64 {
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

func parseInt64Default(s string, def int64) int64 {
	if s == "" {
		return def
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return def
	}
	return v
}
