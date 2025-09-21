package prom

import (
	"context"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
)

type Querier interface {
	QueryScalar(ctx context.Context) (float64, error)
}

type Client struct {
	api   v1.API
	query string
}

func NewClient(promUrl, query string) (*Client, error) {
	// TODO
	return &Client{api: nil, query: query}, nil
}

func (c *Client) QueryScalar(ctx context.Context) (float64, error) {
	// TODO :
	return 0, nil
}
