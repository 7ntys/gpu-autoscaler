package metrics

import (
	"context"
	"errors"
	"sync"
	"time"

	promapi "github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

// ErrNoData is returned when Prometheus returns an empty result.
var ErrNoData = errors.New("metrics: no data")

// Sample represents a single metric sample.
type Sample struct {
	Timestamp time.Time
	Name      string
	Value     float64
}

// TimeSeries holds samples for a named metric over time.
type TimeSeries struct {
	Name    string
	Samples []Sample
}

// Collector collects metrics from Prometheus.
type Collector struct {
	api      v1.API
	queries  map[string]string
	interval time.Duration
	timeout  time.Duration

	mu       sync.Mutex
	series   map[string]*TimeSeries
	running  bool
	stopChan chan struct{}
}

// Config configures the metrics collector.
type Config struct {
	PrometheusURL string
	Queries       map[string]string // metric name -> PromQL query
	Interval      time.Duration     // sampling interval
	Timeout       time.Duration     // query timeout
}

// NewCollector creates a new Prometheus metrics collector.
func NewCollector(cfg Config) (*Collector, error) {
	client, err := promapi.NewClient(promapi.Config{
		Address: cfg.PrometheusURL,
	})
	if err != nil {
		return nil, err
	}

	if cfg.Interval == 0 {
		cfg.Interval = 5 * time.Second
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}

	series := make(map[string]*TimeSeries)
	for name := range cfg.Queries {
		series[name] = &TimeSeries{Name: name, Samples: make([]Sample, 0)}
	}

	return &Collector{
		api:      v1.NewAPI(client),
		queries:  cfg.Queries,
		interval: cfg.Interval,
		timeout:  cfg.Timeout,
		series:   series,
		stopChan: make(chan struct{}),
	}, nil
}

// Start begins collecting metrics in the background.
func (c *Collector) Start(ctx context.Context) {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.stopChan = make(chan struct{})
	c.mu.Unlock()

	go c.collectLoop(ctx)
}

// Stop stops the background collection.
func (c *Collector) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	c.running = false
	close(c.stopChan)
	c.mu.Unlock()
}

// collectLoop runs the collection loop.
func (c *Collector) collectLoop(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	// collect immediately on start
	c.collectOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stopChan:
			return
		case <-ticker.C:
			c.collectOnce(ctx)
		}
	}
}

// collectOnce queries all metrics once.
func (c *Collector) collectOnce(ctx context.Context) {
	now := time.Now()

	for name, query := range c.queries {
		value, err := c.queryScalar(ctx, query)
		if err != nil {
			// skip on error but don't stop collecting
			continue
		}

		c.mu.Lock()
		if ts, ok := c.series[name]; ok {
			ts.Samples = append(ts.Samples, Sample{
				Timestamp: now,
				Name:      name,
				Value:     value,
			})
		}
		c.mu.Unlock()
	}
}

// queryScalar executes a PromQL query and returns the scalar value.
func (c *Collector) queryScalar(ctx context.Context, query string) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	result, _, err := c.api.Query(ctx, query, time.Now())
	if err != nil {
		return 0, err
	}

	switch v := result.(type) {
	case model.Vector:
		if len(v) == 0 {
			return 0, ErrNoData
		}
		return float64(v[0].Value), nil
	case *model.Scalar:
		return float64(v.Value), nil
	default:
		return 0, ErrNoData
	}
}

// GetSeries returns collected time series data for all metrics.
func (c *Collector) GetSeries() map[string]*TimeSeries {
	c.mu.Lock()
	defer c.mu.Unlock()

	result := make(map[string]*TimeSeries)
	for name, ts := range c.series {
		samples := make([]Sample, len(ts.Samples))
		copy(samples, ts.Samples)
		result[name] = &TimeSeries{
			Name:    name,
			Samples: samples,
		}
	}
	return result
}

// GetLatestValues returns the most recent value for each metric.
func (c *Collector) GetLatestValues() map[string]float64 {
	c.mu.Lock()
	defer c.mu.Unlock()

	values := make(map[string]float64)
	for name, ts := range c.series {
		if len(ts.Samples) > 0 {
			values[name] = ts.Samples[len(ts.Samples)-1].Value
		}
	}
	return values
}

// QueryOnce executes a single query and returns the result.
func (c *Collector) QueryOnce(ctx context.Context, query string) (float64, error) {
	return c.queryScalar(ctx, query)
}
