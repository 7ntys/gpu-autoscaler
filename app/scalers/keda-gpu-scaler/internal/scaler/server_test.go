package scaler

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/kedacore/keda/v2/pkg/scalers/externalscaler"
)

// mockPrometheusServer creates an httptest server that returns canned responses per query.
func mockPrometheusServer(t *testing.T, responses map[string]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Fatalf("expected path /api/v1/query, got %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("failed to parse form: %v", err)
		}
		query := r.FormValue("query")
		resp, ok := responses[query]
		if !ok {
			t.Fatalf("unexpected query received: %s", query)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(resp))
	}))
}

func copyMetadata(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func promVectorResponse(value float64) string {
	num := strconv.FormatFloat(value, 'f', -1, 64)
	return fmt.Sprintf(`{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"%s"]}]}}`, num)
}

func TestIsActive(t *testing.T) {
	tests := []struct {
		name           string
		metadata       map[string]string
		responses      map[string]string
		expectedActive bool
		expectedError  bool
	}{
		{
			name: "active when value above threshold",
			metadata: map[string]string{
				"prometheusUrl":       "http://MOCK",
				"activationThreshold": "50",
				"metric.gpu.query":    "gpu_util",
			},
			responses: map[string]string{
				"gpu_util": `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"75"]}]}}`,
			},
			expectedActive: true,
		},
		{
			name: "inactive when value below threshold",
			metadata: map[string]string{
				"prometheusUrl":       "http://MOCK",
				"activationThreshold": "50",
				"metric.gpu.query":    "gpu_util",
			},
			responses: map[string]string{
				"gpu_util": `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"25"]}]}}`,
			},
			expectedActive: false,
		},
		{
			name: "error on missing prometheusUrl",
			metadata: map[string]string{
				"metric.gpu.query": "gpu_util",
			},
			expectedError: true,
		},
		{
			name: "missing metric query returns inactive without error",
			metadata: map[string]string{
				"prometheusUrl": "http://localhost:9090",
			},
			expectedActive: false,
			expectedError:  false,
		},
		{
			name: "no data treated as inactive",
			metadata: map[string]string{
				"prometheusUrl":       "http://MOCK",
				"activationThreshold": "1",
				"metric.gpu.query":    "gpu_util",
			},
			responses: map[string]string{
				"gpu_util": `{"status":"success","data":{"resultType":"vector","result":[]}}`,
			},
			expectedActive: false,
		},
		{
			name: "weighted policy active",
			metadata: map[string]string{
				"prometheusUrl":        "http://MOCK",
				"policy":               "weighted",
				"activationThreshold":  "50",
				"metric.gpu.query":     "gpu_q",
				"metric.gpu.weight":    "0.7",
				"metric.demand.query":  "demand_q",
				"metric.demand.weight": "0.3",
			},
			responses: map[string]string{
				"gpu_q":    `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"60"]}]}}`,
				"demand_q": `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"40"]}]}}`,
			},
			expectedActive: true,
		},
		{
			name: "weighted policy inactive",
			metadata: map[string]string{
				"prometheusUrl":        "http://MOCK",
				"policy":               "weighted",
				"activationThreshold":  "90",
				"metric.gpu.query":     "gpu_q",
				"metric.gpu.weight":    "0.7",
				"metric.demand.query":  "demand_q",
				"metric.demand.weight": "0.3",
			},
			responses: map[string]string{
				"gpu_q":    `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"60"]}]}}`,
				"demand_q": `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"40"]}]}}`,
			},
			expectedActive: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata := copyMetadata(tt.metadata)
			var srv *httptest.Server
			if tt.responses != nil {
				srv = mockPrometheusServer(t, tt.responses)
				defer srv.Close()
				metadata["prometheusUrl"] = srv.URL
			}

			logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
			server := NewServer(logger)
			ref := &externalscaler.ScaledObjectRef{
				Name:           "test-scaler",
				Namespace:      "default",
				ScalerMetadata: metadata,
			}

			resp, err := server.IsActive(context.Background(), ref)
			if tt.expectedError {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Result != tt.expectedActive {
				t.Fatalf("expected active=%v, got %v", tt.expectedActive, resp.Result)
			}
		})
	}
}

func TestGetMetricSpec(t *testing.T) {
	tests := []struct {
		name               string
		metadata           map[string]string
		expectedMetricName string
		expectedTarget     int64
	}{
		{
			name:               "default values",
			metadata:           map[string]string{},
			expectedMetricName: "gpu_external_metric",
			expectedTarget:     1,
		},
		{
			name: "custom values",
			metadata: map[string]string{
				"metricName": "custom_gpu_metric",
				"targetSize": "10",
			},
			expectedMetricName: "custom_gpu_metric",
			expectedTarget:     10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
			server := NewServer(logger)
			ref := &externalscaler.ScaledObjectRef{
				Name:           "test-scaler",
				Namespace:      "default",
				ScalerMetadata: copyMetadata(tt.metadata),
			}

			resp, err := server.GetMetricSpec(context.Background(), ref)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if len(resp.MetricSpecs) != 1 {
				t.Fatalf("Expected 1 metric spec, got %d", len(resp.MetricSpecs))
			}

			spec := resp.MetricSpecs[0]
			if spec.MetricName != tt.expectedMetricName {
				t.Errorf("Expected metric name %s, got %s", tt.expectedMetricName, spec.MetricName)
			}
			if spec.TargetSize != tt.expectedTarget {
				t.Errorf("Expected target %d, got %d", tt.expectedTarget, spec.TargetSize)
			}
		})
	}
}

func TestGetMetrics(t *testing.T) {
	tests := []struct {
		name          string
		metadata      map[string]string
		metricName    string
		responses     map[string]string
		expectedValue int64
		expectedError bool
	}{
		{
			name: "successful metric retrieval",
			metadata: map[string]string{
				"prometheusUrl":    "http://MOCK",
				"metric.gpu.query": "avg(DCGM_FI_DEV_GPU_UTIL)",
				"metricName":       "gpu_util",
			},
			metricName: "gpu_util",
			responses: map[string]string{
				"avg(DCGM_FI_DEV_GPU_UTIL)": `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"85.5"]}]}}`,
			},
			expectedValue: 85,
		},
		{
			name: "scalar response type",
			metadata: map[string]string{
				"prometheusUrl":    "http://MOCK",
				"metric.gpu.query": "scalar(avg(DCGM_FI_DEV_GPU_UTIL))",
			},
			responses: map[string]string{
				"scalar(avg(DCGM_FI_DEV_GPU_UTIL))": `{"status":"success","data":{"resultType":"scalar","result":[1234567890,"42"]}}`,
			},
			expectedValue: 42,
		},
		{
			name: "no data returns zero",
			metadata: map[string]string{
				"prometheusUrl":    "http://MOCK",
				"metric.gpu.query": "avg(DCGM_FI_DEV_GPU_UTIL)",
			},
			responses: map[string]string{
				"avg(DCGM_FI_DEV_GPU_UTIL)": `{"status":"success","data":{"resultType":"vector","result":[]}}`,
			},
			expectedValue: 0,
		},
		{
			name: "weighted metric value",
			metadata: map[string]string{
				"prometheusUrl":        "http://MOCK",
				"policy":               "weighted",
				"metric.gpu.query":     "gpu_q",
				"metric.gpu.weight":    "0.7",
				"metric.demand.query":  "demand_q",
				"metric.demand.weight": "0.3",
			},
			responses: map[string]string{
				"gpu_q":    `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"60"]}]}}`,
				"demand_q": `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[0,"40"]}]}}`,
			},
			expectedValue: 54,
		},
		{
			name: "missing metric definition returns zero without error",
			metadata: map[string]string{
				"prometheusUrl": "http://MOCK",
			},
			expectedValue: 0,
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata := copyMetadata(tt.metadata)
			var srv *httptest.Server
			if tt.responses != nil {
				srv = mockPrometheusServer(t, tt.responses)
				defer srv.Close()
				metadata["prometheusUrl"] = srv.URL
			}

			logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
			server := NewServer(logger)
			req := &externalscaler.GetMetricsRequest{
				ScaledObjectRef: &externalscaler.ScaledObjectRef{
					Name:           "test-scaler",
					Namespace:      "default",
					ScalerMetadata: metadata,
				},
				MetricName: tt.metricName,
			}

			resp, err := server.GetMetrics(context.Background(), req)
			if tt.expectedError {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(resp.MetricValues) != 1 {
				t.Fatalf("expected 1 metric value, got %d", len(resp.MetricValues))
			}

			got := resp.MetricValues[0].MetricValue
			if got != tt.expectedValue {
				t.Fatalf("expected value %d, got %d", tt.expectedValue, got)
			}
		})
	}
}

func TestIsActiveHysteresis(t *testing.T) {
	responses := map[string]string{
		"gpu_util": promVectorResponse(60),
	}
	srv := mockPrometheusServer(t, responses)
	defer srv.Close()

	metadata := map[string]string{
		"prometheusUrl":       srv.URL,
		"activationThreshold": "50",
		"hysteresisPercent":   "0.1",
		"metric.gpu.query":    "gpu_util",
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
	server := NewServer(logger)
	ref := &externalscaler.ScaledObjectRef{
		Name:           "test-scaler",
		Namespace:      "default",
		ScalerMetadata: copyMetadata(metadata),
	}

	call := func(expected bool, msg string) {
		resp, err := server.IsActive(context.Background(), ref)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Result != expected {
			t.Fatalf("%s: expected active=%v, got %v", msg, expected, resp.Result)
		}
	}

	call(true, "initial activation")

	responses["gpu_util"] = promVectorResponse(50)
	call(true, "remain active above hysteresis down")

	responses["gpu_util"] = promVectorResponse(44)
	call(false, "drop below hysteresis down")

	responses["gpu_util"] = promVectorResponse(54)
	call(false, "remain inactive below hysteresis up")

	responses["gpu_util"] = promVectorResponse(55)
	call(true, "reactivate after exceeding hysteresis up")
}

func TestIsActiveCooldown(t *testing.T) {
	responses := map[string]string{
		"gpu_util": promVectorResponse(60),
	}
	srv := mockPrometheusServer(t, responses)
	defer srv.Close()

	metadata := map[string]string{
		"prometheusUrl":       srv.URL,
		"activationThreshold": "50",
		"cooldownSeconds":     "1",
		"metric.gpu.query":    "gpu_util",
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
	server := NewServer(logger)
	ref := &externalscaler.ScaledObjectRef{
		Name:           "cooldown-scaler",
		Namespace:      "default",
		ScalerMetadata: copyMetadata(metadata),
	}

	resp, err := server.IsActive(context.Background(), ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Result {
		t.Fatalf("expected initial call to be active")
	}

	responses["gpu_util"] = promVectorResponse(0)
	resp, err = server.IsActive(context.Background(), ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Result {
		t.Fatalf("expected cooldown to keep scaler active")
	}

	time.Sleep(1100 * time.Millisecond)

	resp, err = server.IsActive(context.Background(), ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Result {
		t.Fatalf("expected scaler to deactivate after cooldown")
	}
}
