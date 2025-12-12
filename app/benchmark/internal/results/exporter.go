package results

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/scenario"
)

// Exporter exports benchmark results to various formats.
type Exporter struct {
	outputDir string
}

// NewExporter creates a new results exporter.
func NewExporter(outputDir string) *Exporter {
	return &Exporter{outputDir: outputDir}
}

// Export exports results in the specified format.
func (e *Exporter) Export(result *scenario.Result, format string) error {
	if err := os.MkdirAll(e.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	switch format {
	case "json":
		return e.exportJSON(result)
	case "csv":
		return e.exportCSV(result)
	case "markdown", "md":
		return e.exportMarkdown(result)
	case "all":
		if err := e.exportJSON(result); err != nil {
			return err
		}
		if err := e.exportCSV(result); err != nil {
			return err
		}
		return e.exportMarkdown(result)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}

// JSONResult is the JSON-serializable result structure.
type JSONResult struct {
	Name      string    `json:"name"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Duration  string    `json:"duration"`

	Load struct {
		TotalRequests int64   `json:"total_requests"`
		SuccessCount  int64   `json:"success_count"`
		ErrorCount    int64   `json:"error_count"`
		ActualRPS     float64 `json:"actual_rps"`
		LatencyP50ms  float64 `json:"latency_p50_ms"`
		LatencyP95ms  float64 `json:"latency_p95_ms"`
		LatencyP99ms  float64 `json:"latency_p99_ms"`
		LatencyAvgms  float64 `json:"latency_avg_ms"`
		LatencyMinms  float64 `json:"latency_min_ms"`
		LatencyMaxms  float64 `json:"latency_max_ms"`
	} `json:"load"`

	Metrics map[string][]MetricSample `json:"metrics,omitempty"`
	Events  []EventRecord             `json:"events"`
}

// MetricSample is a JSON-serializable metric sample.
type MetricSample struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// EventRecord is a JSON-serializable event.
type EventRecord struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
}

func (e *Exporter) exportJSON(result *scenario.Result) error {
	jr := JSONResult{
		Name:      result.Name,
		StartTime: result.StartTime,
		EndTime:   result.EndTime,
		Duration:  result.EndTime.Sub(result.StartTime).String(),
	}

	jr.Load.TotalRequests = result.LoadStats.TotalRequests
	jr.Load.SuccessCount = result.LoadStats.SuccessCount
	jr.Load.ErrorCount = result.LoadStats.ErrorCount
	jr.Load.ActualRPS = result.LoadStats.ActualRPS
	jr.Load.LatencyP50ms = float64(result.LoadStats.LatencyP50.Milliseconds())
	jr.Load.LatencyP95ms = float64(result.LoadStats.LatencyP95.Milliseconds())
	jr.Load.LatencyP99ms = float64(result.LoadStats.LatencyP99.Milliseconds())
	jr.Load.LatencyAvgms = float64(result.LoadStats.LatencyAvg.Milliseconds())
	jr.Load.LatencyMinms = float64(result.LoadStats.LatencyMin.Milliseconds())
	jr.Load.LatencyMaxms = float64(result.LoadStats.LatencyMax.Milliseconds())

	if result.MetricData != nil {
		jr.Metrics = make(map[string][]MetricSample)
		for name, ts := range result.MetricData {
			samples := make([]MetricSample, len(ts.Samples))
			for i, s := range ts.Samples {
				samples[i] = MetricSample{Timestamp: s.Timestamp, Value: s.Value}
			}
			jr.Metrics[name] = samples
		}
	}

	jr.Events = make([]EventRecord, len(result.Events))
	for i, evt := range result.Events {
		jr.Events[i] = EventRecord{
			Timestamp: evt.Timestamp,
			Type:      evt.Type,
			Message:   evt.Message,
		}
	}

	path := filepath.Join(e.outputDir, "results.json")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(jr)
}

func (e *Exporter) exportCSV(result *scenario.Result) error {
	path := filepath.Join(e.outputDir, "results.csv")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// header
	header := []string{"timestamp", "metric", "value"}
	if err := w.Write(header); err != nil {
		return err
	}

	// write metric samples
	if result.MetricData != nil {
		for name, ts := range result.MetricData {
			for _, s := range ts.Samples {
				record := []string{
					s.Timestamp.Format(time.RFC3339),
					name,
					fmt.Sprintf("%.4f", s.Value),
				}
				if err := w.Write(record); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (e *Exporter) exportMarkdown(result *scenario.Result) error {
	path := filepath.Join(e.outputDir, "summary.md")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	duration := result.EndTime.Sub(result.StartTime)
	successRate := float64(result.LoadStats.SuccessCount) / float64(result.LoadStats.TotalRequests) * 100

	fmt.Fprintf(f, "# Benchmark Results: %s\n\n", result.Name)
	fmt.Fprintf(f, "**Date:** %s\n\n", result.StartTime.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(f, "**Duration:** %s\n\n", duration.Round(time.Second))

	fmt.Fprintf(f, "## Load Statistics\n\n")
	fmt.Fprintf(f, "| Metric | Value |\n")
	fmt.Fprintf(f, "|--------|-------|\n")
	fmt.Fprintf(f, "| Total Requests | %d |\n", result.LoadStats.TotalRequests)
	fmt.Fprintf(f, "| Success Rate | %.2f%% |\n", successRate)
	fmt.Fprintf(f, "| Actual RPS | %.2f |\n", result.LoadStats.ActualRPS)
	fmt.Fprintf(f, "| Latency p50 | %s |\n", result.LoadStats.LatencyP50.Round(time.Millisecond))
	fmt.Fprintf(f, "| Latency p95 | %s |\n", result.LoadStats.LatencyP95.Round(time.Millisecond))
	fmt.Fprintf(f, "| Latency p99 | %s |\n", result.LoadStats.LatencyP99.Round(time.Millisecond))
	fmt.Fprintf(f, "| Latency avg | %s |\n", result.LoadStats.LatencyAvg.Round(time.Millisecond))

	if result.MetricData != nil && len(result.MetricData) > 0 {
		fmt.Fprintf(f, "\n## Collected Metrics\n\n")
		fmt.Fprintf(f, "| Metric | Samples | Last Value |\n")
		fmt.Fprintf(f, "|--------|---------|------------|\n")
		for name, ts := range result.MetricData {
			var lastVal float64
			if len(ts.Samples) > 0 {
				lastVal = ts.Samples[len(ts.Samples)-1].Value
			}
			fmt.Fprintf(f, "| %s | %d | %.2f |\n", name, len(ts.Samples), lastVal)
		}
	}

	if len(result.Events) > 0 {
		fmt.Fprintf(f, "\n## Timeline\n\n")
		for _, evt := range result.Events {
			fmt.Fprintf(f, "- **%s** [%s]: %s\n",
				evt.Timestamp.Format("15:04:05"),
				evt.Type,
				evt.Message)
		}
	}

	return nil
}
