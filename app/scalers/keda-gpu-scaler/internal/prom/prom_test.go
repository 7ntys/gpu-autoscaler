package prom

import (
    "context"
    "errors"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

// helper to create a mock Prometheus /api/v1/query endpoint
func mockPromAPI(t *testing.T, statusCode int, body string, delay time.Duration) *httptest.Server {
    t.Helper()
    return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/api/v1/query" {
            t.Errorf("expected path /api/v1/query, got %s", r.URL.Path)
        }
        if delay > 0 {
            time.Sleep(delay)
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(statusCode)
        _, _ = w.Write([]byte(body))
    }))
}

func TestQueryScalar_Vector(t *testing.T) {
    // success vector with single sample
    srv := mockPromAPI(t, 200, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"85.5"]}]}}`, 0)
    defer srv.Close()

    c, err := NewClient(srv.URL, "avg(DCGM_FI_DEV_GPU_UTIL)", 2)
    if err != nil {
        t.Fatalf("NewClient error: %v", err)
    }

    got, err := c.QueryScalar(context.Background())
    if err != nil {
        t.Fatalf("QueryScalar error: %v", err)
    }
    if got != 85.5 {
        t.Fatalf("expected 85.5, got %v", got)
    }
}

func TestQueryScalar_Scalar(t *testing.T) {
    srv := mockPromAPI(t, 200, `{"status":"success","data":{"resultType":"scalar","result":[1234567890,"42"]}}`, 0)
    defer srv.Close()

    c, err := NewClient(srv.URL, "scalar(avg(DCGM_FI_DEV_GPU_UTIL))", 2)
    if err != nil {
        t.Fatalf("NewClient error: %v", err)
    }

    got, err := c.QueryScalar(context.Background())
    if err != nil {
        t.Fatalf("QueryScalar error: %v", err)
    }
    if got != 42 {
        t.Fatalf("expected 42, got %v", got)
    }
}

func TestQueryScalar_NoData(t *testing.T) {
    srv := mockPromAPI(t, 200, `{"status":"success","data":{"resultType":"vector","result":[]}}`, 0)
    defer srv.Close()

    c, err := NewClient(srv.URL, "avg(DCGM_FI_DEV_GPU_UTIL)", 2)
    if err != nil {
        t.Fatalf("NewClient error: %v", err)
    }

    _, err = c.QueryScalar(context.Background())
    if !errors.Is(err, ErrNoData) {
        t.Fatalf("expected ErrNoData, got %v", err)
    }
}

func TestQueryScalar_HTTPError(t *testing.T) {
    srv := mockPromAPI(t, 500, `internal error`, 0)
    defer srv.Close()

    c, err := NewClient(srv.URL, "avg(DCGM_FI_DEV_GPU_UTIL)", 2)
    if err != nil {
        t.Fatalf("NewClient error: %v", err)
    }

    _, err = c.QueryScalar(context.Background())
    if err == nil {
        t.Fatalf("expected error, got nil")
    }
    if errors.Is(err, ErrNoData) {
        t.Fatalf("expected non-ErrNoData error, got %v", err)
    }
}

func TestQueryScalar_Timeout(t *testing.T) {
    // delay longer than client timeout
    srv := mockPromAPI(t, 200, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"1"]}]}}`, 1500*time.Millisecond)
    defer srv.Close()

    c, err := NewClient(srv.URL, "avg(DCGM_FI_DEV_GPU_UTIL)", 1) // 1s timeout
    if err != nil {
        t.Fatalf("NewClient error: %v", err)
    }

    _, err = c.QueryScalar(context.Background())
    if err == nil {
        t.Fatalf("expected timeout error, got nil")
    }
}

