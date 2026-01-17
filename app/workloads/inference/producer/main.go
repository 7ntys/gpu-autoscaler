package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
)

// Config holds producer configuration
type Config struct {
	KafkaBrokers string
	Topic        string
	RPS          int
	Duration     time.Duration
	Pattern      string // constant, ramp-up, burst, sine
	Workers      int
}

// InferenceRequest is the message sent to Kafka
type InferenceRequest struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Data      []float32 `json:"data"`
}

var (
	messagesSent atomic.Int64
	errorsCount  atomic.Int64
)

func main() {
	cfg := parseFlags()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("starting load producer",
		"brokers", cfg.KafkaBrokers,
		"topic", cfg.Topic,
		"rps", cfg.RPS,
		"duration", cfg.Duration,
		"pattern", cfg.Pattern,
	)

	// Create producer
	producer, err := createProducer(cfg.KafkaBrokers)
	if err != nil {
		logger.Error("failed to create producer", "error", err)
		os.Exit(1)
	}
	defer producer.Close()

	// Setup context
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Duration)
	defer cancel()

	// Signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info("shutdown signal received")
		cancel()
	}()

	// Run load generation
	runLoadGeneration(ctx, producer, cfg, logger)

	logger.Info("load generation complete",
		"messages_sent", messagesSent.Load(),
		"errors", errorsCount.Load(),
	)
}

func parseFlags() Config {
	cfg := Config{}
	flag.StringVar(&cfg.KafkaBrokers, "brokers", getEnv("KAFKA_BROKERS", "localhost:9092"), "Kafka broker addresses")
	flag.StringVar(&cfg.Topic, "topic", getEnv("TOPIC", "inference-requests"), "Target topic")
	flag.IntVar(&cfg.RPS, "rps", 100, "Requests per second")
	flag.DurationVar(&cfg.Duration, "duration", 60*time.Second, "Test duration")
	flag.StringVar(&cfg.Pattern, "pattern", "constant", "Load pattern: constant, ramp-up, burst, sine")
	flag.IntVar(&cfg.Workers, "workers", 4, "Number of producer workers")
	flag.Parse()
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func createProducer(brokers string) (sarama.AsyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = false
	config.Producer.Return.Errors = true
	config.Producer.RequiredAcks = sarama.WaitForLocal
	config.Producer.Compression = sarama.CompressionSnappy
	config.Producer.Flush.Frequency = 10 * time.Millisecond
	config.Producer.Flush.Messages = 100
	return sarama.NewAsyncProducer(strings.Split(brokers, ","), config)
}

func runLoadGeneration(ctx context.Context, producer sarama.AsyncProducer, cfg Config, logger *slog.Logger) {
	start := time.Now()
	ticker := time.NewTicker(100 * time.Millisecond) // 10 ticks per second
	defer ticker.Stop()

	// Error handler
	go func() {
		for err := range producer.Errors() {
			errorsCount.Add(1)
			logger.Error("producer error", "error", err.Err)
		}
	}()

	// Progress reporter
	go func() {
		progressTicker := time.NewTicker(5 * time.Second)
		defer progressTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-progressTicker.C:
				elapsed := time.Since(start)
				sent := messagesSent.Load()
				actualRPS := float64(sent) / elapsed.Seconds()
				logger.Info("progress", "elapsed", elapsed.Round(time.Second), "sent", sent, "actual_rps", fmt.Sprintf("%.1f", actualRPS))
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			elapsed := time.Since(start)
			rate := calculateRate(cfg.RPS, cfg.Pattern, elapsed, cfg.Duration)
			sendBatch(producer, cfg.Topic, rate)
		}
	}
}

func calculateRate(baseRPS int, pattern string, elapsed, total time.Duration) int {
	rate := baseRPS / 10 // per 100ms tick

	switch pattern {
	case "ramp-up":
		progress := float64(elapsed) / float64(total)
		return int(float64(rate) * progress)

	case "sine":
		progress := float64(elapsed) / float64(total)
		factor := 0.6 + 0.4*math.Sin(progress*2*math.Pi*3)
		return int(float64(rate) * factor)

	case "burst":
		second := int(elapsed.Seconds()) % 10
		if second < 2 {
			return rate * 3
		}
		return rate / 2

	default: // constant
		return rate
	}
}

func sendBatch(producer sarama.AsyncProducer, topic string, count int) {
	for i := 0; i < count; i++ {
		msg := createMessage()
		producer.Input() <- &sarama.ProducerMessage{
			Topic: topic,
			Key:   sarama.StringEncoder(msg.ID),
			Value: sarama.ByteEncoder(mustJSON(msg)),
		}
		messagesSent.Add(1)
	}
}

func createMessage() InferenceRequest {
	// Generate random image data (3 * 64 * 64 = 12288 floats) to stay under 1MB Limit
	// In production, you'd load real images
	imageSize := 3 * 64 * 64
	data := make([]float32, imageSize)
	for i := range data {
		data[i] = rand.Float32()
	}

	return InferenceRequest{
		ID:        uuid.New().String(),
		Timestamp: time.Now(),
		Data:      data,
	}
}

func mustJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
