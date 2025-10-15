package scaler

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "log/slog"
    "net"
    neturl "net/url"
    "strconv"
    "strings"

    prominternal "github.com/7ntys/gpu-autoscaler/app/scalers/keda-gpu-scaler/internal/prom"
    "github.com/kedacore/keda/v2/pkg/scalers/externalscaler"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// ExternalScalerServer implements KEDA's ExternalScaler gRPC service.
type ExternalScalerServer struct {
	externalscaler.UnimplementedExternalScalerServer
	logger *slog.Logger
}

// NewServer constructs a new ExternalScalerServer.
func NewServer(logger *slog.Logger) *ExternalScalerServer {
	return &ExternalScalerServer{logger: logger}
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
    ph, to, qh := redactMeta(ref.ScalerMetadata)
    s.logger.Info("IsActive metadata", "prom_host", ph, "timeout_sec", to, "query_hash", qh)
    querier, err := buildQuerierFromMetadata(ref.ScalerMetadata)
    if err != nil {
        return nil, status.Error(codes.InvalidArgument, err.Error())
    }

    value, err := querier.QueryScalar(ctx)
    if err != nil {
        if errors.Is(err, prominternal.ErrNoData) {
            s.logger.Warn("No data found", "no_data", true)
            return &externalscaler.IsActiveResponse{Result: false}, nil
        }
        return nil, status.Error(codes.Internal, err.Error())
    }

	threshold := parseFloatDefault(ref.ScalerMetadata["activationThreshold"], 0)
	return &externalscaler.IsActiveResponse{Result: value > threshold}, nil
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

// GetMetrics queries Prometheus and returns the current metric value for the requested metric.
//
// Supported metadata keys:
// - prometheusUrl (required)
// - query (required)
func (s *ExternalScalerServer) GetMetrics(ctx context.Context, req *externalscaler.GetMetricsRequest) (*externalscaler.GetMetricsResponse, error) {
    if req == nil || req.ScaledObjectRef == nil || req.ScaledObjectRef.ScalerMetadata == nil {
        return nil, status.Error(codes.InvalidArgument, "missing request or metadata")
    }
    ph, to, qh := redactMeta(req.ScaledObjectRef.ScalerMetadata)
    metricName := req.MetricName
    if metricName == "" {
        metricName = req.ScaledObjectRef.ScalerMetadata["metricName"]
        if metricName == "" {
            metricName = "gpu_external_metric"
        }
    }
    s.logger.Info("GetMetrics metadata", "prom_host", ph, "timeout_sec", to, "metric", metricName, "query_hash", qh)

	querier, err := buildQuerierFromMetadata(req.ScaledObjectRef.ScalerMetadata)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

    value, err := querier.QueryScalar(ctx)
    if err != nil {
        if errors.Is(err, prominternal.ErrNoData) {
            s.logger.Warn("No data found", "no_data", true)
            // Map no-data to a valid response with value 0 to keep KEDA stable.
            return &externalscaler.GetMetricsResponse{
                MetricValues: []*externalscaler.MetricValue{
                    {MetricName: metricName, MetricValue: 0},
                },
            }, nil
        }
        return nil, status.Error(codes.Internal, err.Error())
    }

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

	// Stop gracefully on context cancellation.
	go func() {
		<-ctx.Done()
		grpcServer.GracefulStop()
		_ = l.Close()
	}()

	return grpcServer.Serve(l)
}

// buildQuerierFromMetadata constructs a Prometheus querier from scaler metadata.
func buildQuerierFromMetadata(md map[string]string) (prominternal.Querier, error) {
    promURL := strings.TrimSpace(md["prometheusUrl"])
    if promURL == "" {
        promURL = strings.TrimSpace(md["promURL"])
    }
    if promURL == "" {
        return nil, errors.New("missing metadata: prometheusUrl")
    }
    // Validate scheme
    u, err := neturl.Parse(promURL)
    if err != nil || u.Scheme == "" || (u.Scheme != "http" && u.Scheme != "https") {
        return nil, errors.New("invalid metadata: prometheusUrl must start with http:// or https://")
    }
    query := strings.TrimSpace(md["query"])
    if query == "" {
        return nil, errors.New("missing metadata: query")
    }
    timeout := parseFloatDefault(md["timeout"], 5)
    if timeout == 0 {
        timeout = 5
    }
    return prominternal.NewClient(promURL, query, timeout)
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
