package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/IBM/sarama"
)

// Config holds worker configuration
type Config struct {
	KafkaBrokers  string
	InputTopic    string
	OutputTopic   string
	ConsumerGroup string
	TritonURL     string
	ModelName     string
	Workers       int
}

// InferenceRequest represents an incoming inference request
type InferenceRequest struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Data      []float32 `json:"data"` // Flattened image data [3*224*224]
}

// InferenceResult represents the inference output
type InferenceResult struct {
	ID          string    `json:"id"`
	RequestTime time.Time `json:"request_time"`
	ResultTime  time.Time `json:"result_time"`
	LatencyMs   float64   `json:"latency_ms"`
	TopClass    int       `json:"top_class"`
	Confidence  float32   `json:"confidence"`
	Error       string    `json:"error,omitempty"`
}

func main() {
	cfg := parseFlags()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("starting kafka inference worker",
		"brokers", cfg.KafkaBrokers,
		"input_topic", cfg.InputTopic,
		"output_topic", cfg.OutputTopic,
		"triton", cfg.TritonURL,
		"model", cfg.ModelName,
	)

	// Create Triton client (soft fail for testing)
	tritonClient, err := NewTritonClient(cfg.TritonURL, cfg.ModelName)
	if err != nil {
		logger.Error("failed to create triton client (continuing anyway)", "error", err)
		// os.Exit(1) // Don't exit, allow worker to join group for metrics
	} else {
		defer tritonClient.Close()
	}

	// Create Kafka producer for results
	producer, err := createProducer(cfg.KafkaBrokers)
	if err != nil {
		logger.Error("failed to create kafka producer", "error", err)
		os.Exit(1)
	}
	defer producer.Close()

	// Create consumer group
	consumer, err := createConsumerGroup(cfg)
	if err != nil {
		logger.Error("failed to create consumer group", "error", err)
		os.Exit(1)
	}
	defer consumer.Close()

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Create handler
	handler := &ConsumerHandler{
		logger:   logger,
		triton:   tritonClient,
		producer: producer,
		outTopic: cfg.OutputTopic,
	}

	// Start consuming
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			if err := consumer.Consume(ctx, []string{cfg.InputTopic}, handler); err != nil {
				logger.Error("consumer error", "error", err)
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()

	logger.Info("worker started, waiting for messages...")

	// Wait for signal
	<-sigChan
	logger.Info("shutdown signal received")
	cancel()
	wg.Wait()
	logger.Info("worker stopped")
}

func parseFlags() Config {
	cfg := Config{}
	flag.StringVar(&cfg.KafkaBrokers, "brokers", getEnv("KAFKA_BROKERS", "localhost:9092"), "Kafka broker addresses")
	flag.StringVar(&cfg.InputTopic, "input-topic", getEnv("INPUT_TOPIC", "inference-requests"), "Input topic for requests")
	flag.StringVar(&cfg.OutputTopic, "output-topic", getEnv("OUTPUT_TOPIC", "inference-results"), "Output topic for results")
	flag.StringVar(&cfg.ConsumerGroup, "group", getEnv("CONSUMER_GROUP", "inference-workers"), "Consumer group ID")
	flag.StringVar(&cfg.TritonURL, "triton", getEnv("TRITON_URL", "localhost:8001"), "Triton gRPC endpoint")
	flag.StringVar(&cfg.ModelName, "model", getEnv("MODEL_NAME", "resnet50"), "Model name on Triton")
	flag.IntVar(&cfg.Workers, "workers", 4, "Number of worker goroutines")
	flag.Parse()
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func createProducer(brokers string) (sarama.SyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForLocal
	config.Producer.Compression = sarama.CompressionSnappy
	return sarama.NewSyncProducer(strings.Split(brokers, ","), config)
}

func createConsumerGroup(cfg Config) (sarama.ConsumerGroup, error) {
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	return sarama.NewConsumerGroup(strings.Split(cfg.KafkaBrokers, ","), cfg.ConsumerGroup, config)
}

// ConsumerHandler implements sarama.ConsumerGroupHandler
type ConsumerHandler struct {
	logger   *slog.Logger
	triton   *TritonClient
	producer sarama.SyncProducer
	outTopic string
}

func (h *ConsumerHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *ConsumerHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *ConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		h.processMessage(session, msg)
	}
	return nil
}

func (h *ConsumerHandler) processMessage(session sarama.ConsumerGroupSession, msg *sarama.ConsumerMessage) {
	start := time.Now()

	// Parse request
	var req InferenceRequest
	if err := json.Unmarshal(msg.Value, &req); err != nil {
		h.logger.Error("failed to parse request", "error", err, "offset", msg.Offset)
		session.MarkMessage(msg, "")
		return
	}

	// Run inference
	result := InferenceResult{
		ID:          req.ID,
		RequestTime: req.Timestamp,
	}

	var topClass int
	var confidence float32
	var err error

	if h.triton == nil {
		err = fmt.Errorf("triton client not initialized")
	} else {
		topClass, confidence, err = h.triton.Infer(context.Background(), req.Data)
	}
	result.ResultTime = time.Now()
	result.LatencyMs = float64(time.Since(start).Milliseconds())

	if err != nil {
		result.Error = err.Error()
		h.logger.Error("inference failed", "id", req.ID, "error", err)
	} else {
		result.TopClass = topClass
		result.Confidence = confidence
		h.logger.Info("inference complete", "id", req.ID, "class", topClass, "confidence", confidence, "latency_ms", result.LatencyMs)
	}

	// Send result to output topic
	resultBytes, _ := json.Marshal(result)
	_, _, err = h.producer.SendMessage(&sarama.ProducerMessage{
		Topic: h.outTopic,
		Key:   sarama.StringEncoder(req.ID),
		Value: sarama.ByteEncoder(resultBytes),
	})
	if err != nil {
		h.logger.Error("failed to send result", "error", err)
	}

	session.MarkMessage(msg, "")
}
