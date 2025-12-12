package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/config"
	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/results"
	"github.com/7ntys/gpu-autoscaler/app/benchmark/internal/scenario"
)

var (
	cfgFile   string
	promURL   string
	targetURL string
	outputDir string
	outputFmt string
	duration  string
	workers   int
	rps       int
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "benchmark",
		Short: "GPU Autoscaler Benchmark Tool",
		Long: `A benchmark tool for evaluating GPU autoscaler performance.

Generates HTTP load, collects Prometheus metrics, and produces structured results
for comparing different scaling strategies (CPU-only, GPU-only, hybrid).`,
	}

	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Run a benchmark scenario",
		RunE:  runBenchmark,
	}

	runCmd.Flags().StringVarP(&cfgFile, "config", "c", "", "Path to scenario YAML config file")
	runCmd.Flags().StringVarP(&promURL, "prometheus", "p", "", "Prometheus endpoint URL")
	runCmd.Flags().StringVarP(&targetURL, "target", "t", "", "Target service URL")
	runCmd.Flags().StringVarP(&outputDir, "output", "o", "./results", "Output directory for results")
	runCmd.Flags().StringVarP(&outputFmt, "format", "f", "all", "Output format: json, csv, markdown, all")
	runCmd.Flags().StringVarP(&duration, "duration", "d", "60s", "Test duration (e.g., 60s, 5m)")
	runCmd.Flags().IntVarP(&workers, "workers", "w", 10, "Number of concurrent workers")
	runCmd.Flags().IntVarP(&rps, "rps", "r", 100, "Target requests per second")

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available scenario files",
		RunE:  listScenarios,
	}

	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("benchmark v0.1.0")
		},
	}

	rootCmd.AddCommand(runCmd, listCmd, versionCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runBenchmark(cmd *cobra.Command, args []string) error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// load or create config
	var cfg *config.Config
	var err error

	if cfgFile != "" {
		cfg, err = config.LoadFromFile(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		logger.Info("loaded config from file", "path", cfgFile)
	} else {
		cfg = config.DefaultConfig()
		logger.Info("using default config")
	}

	// override with CLI flags if provided
	if promURL != "" {
		cfg.Prometheus.URL = promURL
	}
	if targetURL != "" {
		cfg.Target.URL = targetURL
	}
	if outputDir != "" {
		cfg.Output.Dir = outputDir
	}
	if outputFmt != "" {
		cfg.Output.Format = outputFmt
	}
	if cmd.Flags().Changed("workers") {
		cfg.Load.Workers = workers
	}
	if cmd.Flags().Changed("rps") {
		cfg.Load.RPS = rps
	}
	if cmd.Flags().Changed("duration") {
		d, err := parseDuration(duration)
		if err != nil {
			return fmt.Errorf("invalid duration: %w", err)
		}
		cfg.Load.Duration = d
	}

	// validate config
	if cfg.Target.URL == "" {
		return fmt.Errorf("target URL is required (use --target or config file)")
	}

	logger.Info("benchmark configuration",
		"target", cfg.Target.URL,
		"prometheus", cfg.Prometheus.URL,
		"duration", cfg.Load.Duration,
		"workers", cfg.Load.Workers,
		"rps", cfg.Load.RPS,
		"pattern", cfg.Load.Pattern,
	)

	// setup context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info("received shutdown signal, stopping benchmark...")
		cancel()
	}()

	// create and run scenario
	runner, err := scenario.NewRunner(cfg, logger)
	if err != nil {
		return fmt.Errorf("failed to create runner: %w", err)
	}

	result, err := runner.Run(ctx)
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("benchmark failed: %w", err)
	}

	// export results
	exporter := results.NewExporter(cfg.Output.Dir)
	if err := exporter.Export(result, cfg.Output.Format); err != nil {
		return fmt.Errorf("failed to export results: %w", err)
	}

	logger.Info("results exported", "dir", cfg.Output.Dir, "format", cfg.Output.Format)
	return nil
}

func listScenarios(cmd *cobra.Command, args []string) error {
	// list scenario files in current directory and ./scenarios/
	dirs := []string{".", "scenarios", "./scenarios"}

	fmt.Println("Available scenario files:")
	found := false
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && (hasYAMLExt(e.Name())) {
				fmt.Printf("  - %s/%s\n", dir, e.Name())
				found = true
			}
		}
	}

	if !found {
		fmt.Println("  (no scenario files found)")
	}
	return nil
}

func hasYAMLExt(name string) bool {
	return len(name) > 5 && (name[len(name)-5:] == ".yaml" || name[len(name)-4:] == ".yml")
}

func parseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}
