package load

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGenerator_Run_Constant(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	gen := NewGenerator(Config{
		URL:     srv.URL,
		Method:  "GET",
		Workers: 2,
		RPS:     50,
		Pattern: PatternConstant,
	})

	ctx := context.Background()
	err := gen.Run(ctx, 1*time.Second)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	stats := gen.ComputeStats()
	if stats.TotalRequests == 0 {
		t.Fatal("expected requests > 0")
	}
	if stats.SuccessCount == 0 {
		t.Fatal("expected success count > 0")
	}
	if stats.LatencyP50 == 0 {
		t.Fatal("expected latency p50 > 0")
	}
}

func TestGenerator_Run_RampUp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	gen := NewGenerator(Config{
		URL:     srv.URL,
		Method:  "GET",
		Workers: 2,
		RPS:     100,
		Pattern: PatternRampUp,
	})

	ctx := context.Background()
	err := gen.Run(ctx, 1*time.Second)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	stats := gen.ComputeStats()
	if stats.TotalRequests == 0 {
		t.Fatal("expected requests > 0")
	}
}

func TestGenerator_Run_Burst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	gen := NewGenerator(Config{
		URL:     srv.URL,
		Workers: 2,
		RPS:     50,
		Pattern: PatternBurst,
	})

	ctx := context.Background()
	err := gen.Run(ctx, 1*time.Second)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	stats := gen.ComputeStats()
	if stats.TotalRequests == 0 {
		t.Fatal("expected requests > 0")
	}
}

func TestGenerator_Errors(t *testing.T) {
	// non-existent server
	gen := NewGenerator(Config{
		URL:     "http://localhost:59999/invalid",
		Workers: 1,
		RPS:     10,
		Pattern: PatternConstant,
	})

	ctx := context.Background()
	_ = gen.Run(ctx, 500*time.Millisecond)

	stats := gen.ComputeStats()
	if stats.ErrorCount == 0 {
		t.Fatal("expected error count > 0 for unreachable server")
	}
}
