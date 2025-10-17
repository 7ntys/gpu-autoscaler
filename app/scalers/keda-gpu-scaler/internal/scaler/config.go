package scaler

import (
	"errors"
	neturl "net/url"
	"strings"
)

type Config struct {
	promURL             string
	query               string
	demandQuery         string
	policy              string
	weightGpu           float64
	weightDemand        float64
	activationThreshold float64
	timeoutSec          float64
	cooldownSeconds     int64
	hysteresisPercent   float64
	metricName          string
	targetSize          int64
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
	// Parsing query
	query := strings.TrimSpace(md["query"])
	if query == "" {
		return Config{}, errors.New("missing metadata: query")
	}
	// Parsing timeout
	timeoutSec := parseFloatDefault(md["timeout"], 5)
	if timeoutSec == 0 {
		timeoutSec = 5
	}
	// Parsing demand
	demandQuery := strings.TrimSpace(md["demandQuery"])
	if demandQuery == "" {
		// Case single metric
	}
	// Parsing policy
	policy := strings.TrimSpace(md["policy"])
	if policy != "or" && policy != "and" && policy != "weighted" {
		policy = "or"
	}
	// Parsing weightGpu
	weightGpu := parseFloatDefault(md["weightGpu"], 0.5)
	// Parsing weightDemand
	weightDemand := parseFloatDefault(md["weightDemand"], 0.5)
	if weightGpu+weightDemand <= 0 {
		weightGpu = 0.5
		weightDemand = 0.5
	}
	// Parsing activationThreshold
	activationThreshold := parseFloatDefault(md["activationThreshold"], 0)
	// Parsing cooldownSeconds
	cooldownSeconds := parseInt64Default(md["cooldownSeconds"], 0)
	// Parsing hysteresisPercent
	hysteresisPercent := parseFloatDefault(md["hysteresisPercent"], 0)
	// Parsing metricName
	metricName := strings.TrimSpace(md["metricName"])
	if metricName == "" {
		metricName = "gpu_external_metric"
	}
	targetSize := parseInt64Default(md["targetSize"], 1)

	return Config{promURL: promURL, query: query, timeoutSec: timeoutSec, demandQuery: demandQuery, policy: policy, weightGpu: weightGpu, weightDemand: weightDemand,
		activationThreshold: activationThreshold,
		cooldownSeconds:     cooldownSeconds, hysteresisPercent: hysteresisPercent,
		metricName: metricName, targetSize: targetSize}, nil
}
