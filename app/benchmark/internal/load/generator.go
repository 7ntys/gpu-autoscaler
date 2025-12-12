package load

import (
	"bytes"
	"context"
	"io"
	"math"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/montanaflynn/stats"
)

// Pattern defines the load generation pattern.
type Pattern string

const (
	PatternConstant Pattern = "constant"
	PatternRampUp   Pattern = "ramp-up"
	PatternBurst    Pattern = "burst"
	PatternSine     Pattern = "sine"
)

// Result holds the outcome of a single request.
type Result struct {
	Timestamp  time.Time
	Latency    time.Duration
	StatusCode int
	Error      error
}

// Stats holds aggregated statistics for a benchmark run.
type Stats struct {
	TotalRequests int64
	SuccessCount  int64
	ErrorCount    int64
	LatencyP50    time.Duration
	LatencyP95    time.Duration
	LatencyP99    time.Duration
	LatencyAvg    time.Duration
	LatencyMin    time.Duration
	LatencyMax    time.Duration
	ActualRPS     float64
	Duration      time.Duration
}

// Generator generates HTTP load against a target.
type Generator struct {
	client  *http.Client
	url     string
	method  string
	payload []byte
	headers map[string]string
	workers int
	rps     int
	pattern Pattern

	// internal state
	results  []Result
	mu       sync.Mutex
	reqCount atomic.Int64
}

// Config configures the load generator.
type Config struct {
	URL       string
	Method    string
	Payload   string
	Headers   map[string]string
	Workers   int
	RPS       int
	Pattern   Pattern
	BurstSize int
}

// NewGenerator creates a new load generator.
func NewGenerator(cfg Config) *Generator {
	if cfg.Pattern == "" {
		cfg.Pattern = PatternConstant
	}
	if cfg.Workers == 0 {
		cfg.Workers = 10
	}
	if cfg.RPS == 0 {
		cfg.RPS = 100
	}
	if cfg.Method == "" {
		cfg.Method = "GET"
	}

	return &Generator{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConnsPerHost: cfg.Workers * 2,
				MaxConnsPerHost:     cfg.Workers * 2,
			},
		},
		url:     cfg.URL,
		method:  cfg.Method,
		payload: []byte(cfg.Payload),
		headers: cfg.Headers,
		workers: cfg.Workers,
		rps:     cfg.RPS,
		pattern: cfg.Pattern,
		results: make([]Result, 0, 10000),
	}
}

// Run executes the load generation for the specified duration.
func (g *Generator) Run(ctx context.Context, duration time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	var wg sync.WaitGroup
	ticker := time.NewTicker(g.tickInterval())
	defer ticker.Stop()

	startTime := time.Now()

	// worker pool
	workChan := make(chan struct{}, g.workers*2)
	for i := 0; i < g.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range workChan {
				g.doRequest(ctx)
			}
		}()
	}

	// request dispatcher
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-ticker.C:
			// adjust rate based on pattern
			rate := g.currentRate(time.Since(startTime), duration)
			for i := 0; i < rate; i++ {
				select {
				case workChan <- struct{}{}:
				default:
					// channel full, skip
				}
			}
		}
	}

	close(workChan)
	wg.Wait()
	return nil
}

// tickInterval returns the interval between rate adjustments.
func (g *Generator) tickInterval() time.Duration {
	return 100 * time.Millisecond
}

// currentRate returns the number of requests to dispatch based on pattern and elapsed time.
func (g *Generator) currentRate(elapsed, total time.Duration) int {
	baseRate := g.rps / 10 // 10 ticks per second

	switch g.pattern {
	case PatternRampUp:
		progress := float64(elapsed) / float64(total)
		return int(float64(baseRate) * progress)

	case PatternSine:
		// oscillate between 0.2x and 1.0x RPS
		progress := float64(elapsed) / float64(total)
		factor := 0.6 + 0.4*math.Sin(progress*2*math.Pi*3) // 3 cycles
		return int(float64(baseRate) * factor)

	case PatternBurst:
		// every 10 seconds, burst at 2x rate for 2 seconds
		second := int(elapsed.Seconds()) % 10
		if second < 2 {
			return baseRate * 2
		}
		return baseRate / 2

	default: // constant
		return baseRate
	}
}

// doRequest executes a single HTTP request and records the result.
func (g *Generator) doRequest(ctx context.Context) {
	start := time.Now()

	var body io.Reader
	if len(g.payload) > 0 {
		body = bytes.NewReader(g.payload)
	}

	req, err := http.NewRequestWithContext(ctx, g.method, g.url, body)
	if err != nil {
		g.recordResult(Result{
			Timestamp: start,
			Latency:   time.Since(start),
			Error:     err,
		})
		return
	}

	for k, v := range g.headers {
		req.Header.Set(k, v)
	}
	if len(g.payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := g.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		g.recordResult(Result{
			Timestamp: start,
			Latency:   latency,
			Error:     err,
		})
		return
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	g.recordResult(Result{
		Timestamp:  start,
		Latency:    latency,
		StatusCode: resp.StatusCode,
	})
}

// recordResult thread-safely appends a result.
func (g *Generator) recordResult(r Result) {
	g.mu.Lock()
	g.results = append(g.results, r)
	g.mu.Unlock()
	g.reqCount.Add(1)
}

// Results returns all collected results.
func (g *Generator) Results() []Result {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]Result{}, g.results...)
}

// ComputeStats calculates aggregate statistics from results.
func (g *Generator) ComputeStats() Stats {
	results := g.Results()
	if len(results) == 0 {
		return Stats{}
	}

	var (
		successCount int64
		errorCount   int64
		latencies    []float64
		minLat       = time.Duration(math.MaxInt64)
		maxLat       = time.Duration(0)
		firstTime    = results[0].Timestamp
		lastTime     = results[0].Timestamp
	)

	for _, r := range results {
		if r.Error != nil || r.StatusCode >= 400 {
			errorCount++
		} else {
			successCount++
		}

		lat := float64(r.Latency.Nanoseconds())
		latencies = append(latencies, lat)

		if r.Latency < minLat {
			minLat = r.Latency
		}
		if r.Latency > maxLat {
			maxLat = r.Latency
		}
		if r.Timestamp.Before(firstTime) {
			firstTime = r.Timestamp
		}
		if r.Timestamp.After(lastTime) {
			lastTime = r.Timestamp
		}
	}

	duration := lastTime.Sub(firstTime)
	if duration == 0 {
		duration = time.Millisecond
	}

	p50, _ := stats.Percentile(latencies, 50)
	p95, _ := stats.Percentile(latencies, 95)
	p99, _ := stats.Percentile(latencies, 99)
	avg, _ := stats.Mean(latencies)

	return Stats{
		TotalRequests: int64(len(results)),
		SuccessCount:  successCount,
		ErrorCount:    errorCount,
		LatencyP50:    time.Duration(p50),
		LatencyP95:    time.Duration(p95),
		LatencyP99:    time.Duration(p99),
		LatencyAvg:    time.Duration(avg),
		LatencyMin:    minLat,
		LatencyMax:    maxLat,
		ActualRPS:     float64(len(results)) / duration.Seconds(),
		Duration:      duration,
	}
}

// RequestCount returns the current request count.
func (g *Generator) RequestCount() int64 {
	return g.reqCount.Load()
}
