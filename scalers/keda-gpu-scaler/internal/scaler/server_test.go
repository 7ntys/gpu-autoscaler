package scaler

import (
    "context"
    "io"
    "log/slog"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/kedacore/keda/v2/pkg/scalers/externalscaler"
)

// mockPrometheusServer crée un serveur HTTP de test qui simule Prometheus
func mockPrometheusServer(t *testing.T, response string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Errorf("Expected path /api/v1/query, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
}

func TestIsActive(t *testing.T) {
    tests := []struct {
        name           string
        metadata       map[string]string
        promResponse   string
        expectedActive bool
        expectedError  bool
    }{
		{
			name: "active when value above threshold",
			metadata: map[string]string{
				"prometheusUrl":       "MOCK_URL",
				"query":               "gpu_utilization",
				"activationThreshold": "50",
			},
            promResponse:   `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"75"]}]}}`,
			expectedActive: true,
			expectedError:  false,
		},
		{
			name: "inactive when value below threshold",
			metadata: map[string]string{
				"prometheusUrl":       "MOCK_URL",
				"query":               "gpu_utilization",
				"activationThreshold": "50",
			},
            promResponse:   `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"25"]}]}}`,
			expectedActive: false,
			expectedError:  false,
		},
		{
			name: "error on missing prometheusUrl",
			metadata: map[string]string{
				"query": "gpu_utilization",
			},
			promResponse:   "",
			expectedActive: false,
			expectedError:  true,
		},
		{
			name: "error on missing query",
			metadata: map[string]string{
				"prometheusUrl": "http://localhost:9090",
			},
			promResponse:   "",
			expectedActive: false,
			expectedError:  true,
        },
        {
            name: "no data treated as inactive",
            metadata: map[string]string{
                "prometheusUrl":       "MOCK_URL",
                "query":               "gpu_utilization",
                "activationThreshold": "1",
            },
            promResponse:   `{"status":"success","data":{"resultType":"vector","result":[]}}`,
            expectedActive: false,
            expectedError:  false,
        },
    }

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mockServer *httptest.Server
			if tt.promResponse != "" {
				mockServer = mockPrometheusServer(t, tt.promResponse)
				defer mockServer.Close()
				tt.metadata["prometheusUrl"] = mockServer.URL
			}
            logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
            server := NewServer(logger)
			ref := &externalscaler.ScaledObjectRef{
				Name:           "test-scaler",
				Namespace:      "default",
				ScalerMetadata: tt.metadata,
			}

			resp, err := server.IsActive(context.Background(), ref)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if resp.Result != tt.expectedActive {
				t.Errorf("Expected active=%v, got %v", tt.expectedActive, resp.Result)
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
				ScalerMetadata: tt.metadata,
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
        promResponse  string
        expectedValue int64
        expectedError bool
    }{
		{
			name: "successful metric retrieval",
			metadata: map[string]string{
				"prometheusUrl": "MOCK_URL",
				"query":         "avg(DCGM_FI_DEV_GPU_UTIL)",
				"metricName":    "gpu_util",
			},
			metricName:    "gpu_util",
            promResponse:  `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"85.5"]}]}}`,
			expectedValue: 85,
			expectedError: false,
		},
		{
			name: "scalar response type",
			metadata: map[string]string{
				"prometheusUrl": "MOCK_URL",
				"query":         "scalar(avg(DCGM_FI_DEV_GPU_UTIL))",
			},
			metricName:    "",
			promResponse:  `{"status":"success","data":{"resultType":"scalar","result":[1234567890,"42"]}}`,
			expectedValue: 42,
			expectedError: false,
        },
        {
            name: "no data returns zero",
            metadata: map[string]string{
                "prometheusUrl": "MOCK_URL",
                "query":         "avg(DCGM_FI_DEV_GPU_UTIL)",
            },
            metricName:    "",
            promResponse:  `{"status":"success","data":{"resultType":"vector","result":[]}}`,
            expectedValue: 0,
            expectedError: false,
        },
    }

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockServer := mockPrometheusServer(t, tt.promResponse)
			defer mockServer.Close()
			tt.metadata["prometheusUrl"] = mockServer.URL

            logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
            server := NewServer(logger)
        req := &externalscaler.GetMetricsRequest{
				ScaledObjectRef: &externalscaler.ScaledObjectRef{
					Name:           "test-scaler",
					Namespace:      "default",
					ScalerMetadata: tt.metadata,
				},
				MetricName: tt.metricName,
			}

			resp, err := server.GetMetrics(context.Background(), req)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if len(resp.MetricValues) != 1 {
				t.Fatalf("Expected 1 metric value, got %d", len(resp.MetricValues))
			}

			if resp.MetricValues[0].MetricValue != tt.expectedValue {
				t.Errorf("Expected value %d, got %d", tt.expectedValue, resp.MetricValues[0].MetricValue)
			}
		})
	}
}
