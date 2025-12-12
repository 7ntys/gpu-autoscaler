package scenario

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/config"
	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/load"
	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/metrics"
)

// Event represents a notable event during benchmark execution.
type Event struct {
	Timestamp time.Time
	Type      string
	Message   string
}

// Result holds the complete results of a scenario run.
type Result struct {
	Name       string
	StartTime  time.Time
	EndTime    time.Time
	Config     *config.Config
	LoadStats  load.Stats
	MetricData map[string]*metrics.TimeSeries
	Events     []Event
}

// Runner orchestrates benchmark scenario execution.
type Runner struct {
	cfg       *config.Config
	generator *load.Generator
	collector *metrics.Collector
	logger    *slog.Logger
	events    []Event
}

// NewRunner creates a new scenario runner.
func NewRunner(cfg *config.Config, logger *slog.Logger) (*Runner, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// create load generator
	gen := load.NewGenerator(load.Config{
		URL:     cfg.Target.URL,
		Method:  cfg.Target.Method,
		Payload: cfg.Target.Payload,
		Headers: cfg.Target.Headers,
		Workers: cfg.Load.Workers,
		RPS:     cfg.Load.RPS,
		Pattern: load.Pattern(cfg.Load.Pattern),
	})

	// create metrics collector (if Prometheus URL provided)
	var col *metrics.Collector
	var err error
	if cfg.Prometheus.URL != "" {
		col, err = metrics.NewCollector(metrics.Config{
			PrometheusURL: cfg.Prometheus.URL,
			Queries:       cfg.Prometheus.Queries,
			Interval:      5 * time.Second,
			Timeout:       cfg.Prometheus.Timeout,
		})
		if err != nil {
			logger.Warn("failed to create metrics collector", "error", err)
		}
	}

	return &Runner{
		cfg:       cfg,
		generator: gen,
		collector: col,
		logger:    logger,
		events:    make([]Event, 0),
	}, nil
}

// Run executes the benchmark scenario.
func (r *Runner) Run(ctx context.Context) (*Result, error) {
	result := &Result{
		Name:      r.cfg.Name,
		StartTime: time.Now(),
		Config:    r.cfg,
	}

	r.logEvent("scenario_start", fmt.Sprintf("Starting benchmark: %s", r.cfg.Name))

	// start metrics collection
	if r.collector != nil {
		r.logger.Info("starting metrics collection")
		r.collector.Start(ctx)
		defer r.collector.Stop()
	}

	// warmup phase
	if r.cfg.Load.Warmup > 0 {
		r.logEvent("warmup_start", fmt.Sprintf("Warmup phase: %s", r.cfg.Load.Warmup))
		r.logger.Info("starting warmup", "duration", r.cfg.Load.Warmup)
		if err := r.generator.Run(ctx, r.cfg.Load.Warmup); err != nil {
			return nil, fmt.Errorf("warmup failed: %w", err)
		}
		r.logEvent("warmup_end", "Warmup complete")
	}

	// main load phase
	r.logEvent("load_start", fmt.Sprintf("Load phase: %s at %d RPS", r.cfg.Load.Duration, r.cfg.Load.RPS))
	r.logger.Info("starting main load phase",
		"duration", r.cfg.Load.Duration,
		"workers", r.cfg.Load.Workers,
		"rps", r.cfg.Load.RPS,
		"pattern", r.cfg.Load.Pattern,
	)

	// progress ticker
	progressCtx, progressCancel := context.WithCancel(ctx)
	go r.reportProgress(progressCtx, r.cfg.Load.Duration)

	if err := r.generator.Run(ctx, r.cfg.Load.Duration); err != nil && ctx.Err() == nil {
		progressCancel()
		return nil, fmt.Errorf("load phase failed: %w", err)
	}
	progressCancel()

	r.logEvent("load_end", "Load phase complete")

	// cooldown phase
	if r.cfg.Load.Cooldown > 0 {
		r.logEvent("cooldown_start", fmt.Sprintf("Cooldown phase: %s", r.cfg.Load.Cooldown))
		r.logger.Info("starting cooldown", "duration", r.cfg.Load.Cooldown)
		select {
		case <-ctx.Done():
		case <-time.After(r.cfg.Load.Cooldown):
		}
		r.logEvent("cooldown_end", "Cooldown complete")
	}

	// collect final results
	result.EndTime = time.Now()
	result.LoadStats = r.generator.ComputeStats()
	result.Events = r.events

	if r.collector != nil {
		result.MetricData = r.collector.GetSeries()
	}

	r.logEvent("scenario_end", fmt.Sprintf("Benchmark complete: %d requests, %.2f RPS",
		result.LoadStats.TotalRequests, result.LoadStats.ActualRPS))

	r.logger.Info("benchmark complete",
		"total_requests", result.LoadStats.TotalRequests,
		"success", result.LoadStats.SuccessCount,
		"errors", result.LoadStats.ErrorCount,
		"actual_rps", result.LoadStats.ActualRPS,
		"latency_p95", result.LoadStats.LatencyP95,
	)

	return result, nil
}

// reportProgress logs progress periodically.
func (r *Runner) reportProgress(ctx context.Context, total time.Duration) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			elapsed := time.Since(start)
			pct := float64(elapsed) / float64(total) * 100
			reqs := r.generator.RequestCount()
			r.logger.Info("progress", "elapsed", elapsed.Round(time.Second), "percent", fmt.Sprintf("%.0f%%", pct), "requests", reqs)
		}
	}
}

// logEvent records a timestamped event.
func (r *Runner) logEvent(typ, msg string) {
	r.events = append(r.events, Event{
		Timestamp: time.Now(),
		Type:      typ,
		Message:   msg,
	})
}
