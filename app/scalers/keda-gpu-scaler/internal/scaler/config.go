package scaler

import (
	"errors"
	"fmt"
	neturl "net/url"
	"sort"
	"strings"
)

type Metric struct {
	Name   string
	Query  string
	Weight float64
}

type Config struct {
	promURL             string
	policy              string
	activationThreshold float64
	timeoutSec          float64
	cooldownSeconds     int64
	hysteresisPercent   float64
	targetSize          int64
	metrics             []Metric
}

func parseConfig(md map[string]string) (Config, error) {
	// Parsing promUrl
	promURL := strings.TrimSpace(md["prometheusUrl"])
	if promURL == "" {
		promURL = strings.TrimSpace(md["promURL"])
	}
	if promURL == "" {
		return Config{}, errors.New("missing metadata: prometheusUrl")
	}
	// Validate scheme
	u, err := neturl.Parse(promURL)
	if err != nil || u.Scheme == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return Config{}, errors.New("invalid metadata: prometheusUrl must start with http:// or https://")
	}
	// Parsing timeout
	timeoutSec := parseFloatDefault(md["timeout"], 5)
	if timeoutSec == 0 {
		timeoutSec = 5
	}
	// Parsing policy
	policy := strings.TrimSpace(md["policy"])
	if policy != "or" && policy != "and" && policy != "weighted" {
		policy = "or"
	}
	// Parsing activationThreshold
	activationThreshold := parseFloatDefault(md["activationThreshold"], 0)
	// Parsing cooldownSeconds
	cooldownSeconds := parseInt64Default(md["cooldownSeconds"], 0)
	// Parsing hysteresisPercent
	hysteresisPercent := parseFloatDefault(md["hysteresisPercent"], 0)
	targetSize := parseInt64Default(md["targetSize"], 1)

	cfg := Config{promURL: promURL, timeoutSec: timeoutSec, policy: policy, activationThreshold: activationThreshold, cooldownSeconds: cooldownSeconds, hysteresisPercent: hysteresisPercent, targetSize: targetSize, metrics: nil}

	// Parsing all metrics
	allMetrics := make(map[string]*Metric)

	for key, val := range md {
		if !strings.HasPrefix(key, "metric.") {
			continue
		}
		sliced := strings.SplitN(key, ".", 3)
		if len(sliced) != 3 {
			return Config{}, fmt.Errorf("invalid metada : %s", key)
		}

		name := sliced[1]
		field := sliced[2]

		m, ok := allMetrics[name]
		if !ok {
			m = &Metric{Name: name, Weight: 1}
			allMetrics[name] = m
		}

		switch field {
		case "query":
			query := strings.TrimSpace(val)
			if query == "" {
				return Config{}, fmt.Errorf("invalid metadata : %s", key)
			}
			m.Query = query
		case "weight":
			weight := parseFloatDefault(val, 0.5)
			if weight < 0 {
				weight = 0
			}
			m.Weight = weight
		default:
			continue
		}

	}
	// Sort by names for easier debugging
	var names []string
	for name := range allMetrics {
		names = append(names, name)
	}
	sort.Strings(names)

	// Convert to slice
	var metricList []Metric
	for _, name := range names {
		metric := allMetrics[name]
		if metric.Query == "" {
			return Config{}, fmt.Errorf("metric %s missing query", name)
		}
		metricList = append(metricList, *metric)
	}

	cfg.metrics = metricList

	return cfg, nil
}
