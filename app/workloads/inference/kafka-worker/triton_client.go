package main

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// TritonClient wraps the Triton gRPC client
type TritonClient struct {
	conn      *grpc.ClientConn
	modelName string
	// In production, use the generated Triton proto client
	// For now, we use a simplified HTTP approach via gRPC gateway
}

// NewTritonClient creates a new Triton gRPC client
func NewTritonClient(addr, modelName string) (*TritonClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to triton at %s: %w", addr, err)
	}

	return &TritonClient{
		conn:      conn,
		modelName: modelName,
	}, nil
}

// Close closes the gRPC connection
func (c *TritonClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Infer runs inference on the given input data
// Returns top class index and confidence score
func (c *TritonClient) Infer(ctx context.Context, inputData []float32) (int, float32, error) {
	// Validate input size (3 * 224 * 224 = 150528)
	expectedSize := 3 * 224 * 224
	if len(inputData) != expectedSize {
		return 0, 0, fmt.Errorf("invalid input size: got %d, expected %d", len(inputData), expectedSize)
	}

	// NOTE: In production, you would use the generated Triton gRPC proto client:
	//
	// import "github.com/triton-inference-server/client/src/grpc_generated/go/grpc-client"
	//
	// request := &triton.ModelInferRequest{
	//     ModelName: c.modelName,
	//     Inputs: []*triton.ModelInferRequest_InferInputTensor{
	//         {
	//             Name:     "input",
	//             Datatype: "FP32",
	//             Shape:    []int64{1, 3, 224, 224},
	//             Contents: &triton.InferTensorContents{Fp32Contents: inputData},
	//         },
	//     },
	// }
	// response, err := c.client.ModelInfer(ctx, request)
	//
	// For now, we simulate the inference with a mock response
	// Replace this with actual Triton client when deploying

	// Simulate inference latency
	select {
	case <-ctx.Done():
		return 0, 0, ctx.Err()
	case <-time.After(10 * time.Millisecond):
	}

	// Mock response: return class based on input checksum
	var sum float32
	for i := 0; i < min(100, len(inputData)); i++ {
		sum += inputData[i]
	}
	topClass := int(sum*1000) % 1000
	confidence := 0.85 + (sum-float32(int(sum)))*0.1

	if confidence > 1.0 {
		confidence = 0.95
	}
	if confidence < 0 {
		confidence = 0.5
	}

	return topClass, confidence, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
