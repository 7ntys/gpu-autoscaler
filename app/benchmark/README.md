# GPU Autoscaler Benchmark Tool

A Go-based benchmarking tool for evaluating GPU autoscaler performance under different scaling strategies.

## Features

- **Load Generation**: Configurable HTTP load with multiple patterns (constant, ramp-up, burst, sine)
- **Metrics Collection**: Real-time Prometheus scraping for GPU utilization, replicas, and custom queries
- **Scenario Orchestration**: Warmup, load, and cooldown phases with event logging
- **Results Export**: JSON, CSV, and Markdown output formats

## Quick Start

```bash
# Build the tool
go build -o benchmark ./cmd

# Run with a scenario file
./benchmark run --config scenarios/default.yaml

# Run with CLI flags
./benchmark run \
  --target http://inference-service:8080/predict \
  --prometheus http://prometheus:9090 \
  --duration 5m \
  --workers 50 \
  --rps 100
```

## CLI Commands

### `benchmark run`

Run a benchmark scenario.

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--config` | `-c` | | Path to YAML scenario file |
| `--target` | `-t` | | Target service URL |
| `--prometheus` | `-p` | | Prometheus endpoint URL |
| `--duration` | `-d` | `60s` | Test duration (e.g., 60s, 5m) |
| `--workers` | `-w` | `10` | Concurrent workers |
| `--rps` | `-r` | `100` | Target requests per second |
| `--output` | `-o` | `./results` | Output directory |
| `--format` | `-f` | `all` | Output format (json, csv, markdown, all) |

### `benchmark list`

List available scenario files in current and `scenarios/` directories.

### `benchmark version`

Print version information.

## Scenario Configuration

Scenarios are defined in YAML files:

```yaml
name: my-benchmark
target:
  url: http://service:8080/predict
  method: POST
  payload: '{"data": [1,2,3]}'

prometheus:
  url: http://prometheus:9090
  timeout: 10s
  queries:
    gpu_util: avg(DCGM_FI_DEV_GPU_UTIL)
    replicas: sum(kube_deployment_status_replicas{deployment="inference"})

load:
  pattern: ramp-up    # constant, ramp-up, burst, sine
  duration: 300s
  warmup: 30s
  cooldown: 30s
  workers: 50
  rps: 100

output:
  format: all
  dir: ./results
```

## Load Patterns

| Pattern | Description |
|---------|-------------|
| `constant` | Steady RPS throughout the test |
| `ramp-up` | Gradually increase from 0 to target RPS |
| `burst` | Periodic bursts at 2x RPS for 2s every 10s |
| `sine` | Oscillate between 0.2x and 1.0x RPS |

## Output Files

After a run, find results in the output directory:

- `results.json` - Full data with all metrics and events
- `results.csv` - Time series data for spreadsheet analysis
- `summary.md` - Human-readable summary table

## Pre-built Scenarios

- `scenarios/default.yaml` - Standard GPU benchmark with ramp-up
- `scenarios/cpu-baseline.yaml` - CPU-only baseline for comparison
- `scenarios/hybrid-burst.yaml` - GPU + Kafka lag with burst pattern

## Development

```bash
# Run tests
go test ./...

# Build for current platform
go build -o benchmark ./cmd

# Build for Linux (for Kubernetes)
GOOS=linux GOARCH=amd64 go build -o benchmark-linux ./cmd
```
