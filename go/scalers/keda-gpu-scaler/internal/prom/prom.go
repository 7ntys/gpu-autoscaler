package prom

import (
	"context"

	promapi "github.com/prometheus/client_golang/api/"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
)

type Querier interface {
	QueryScalar(ctx context.Context) (float64, error)
}

type Client struct {
	api   v1.API
	query string
}

func NewClient(promURL, query string) (*Client, error) {
	// TODO

	cfg := promapi.Config{
		Address: promURL,
	}

	client, err := promapi.NewClient(cfg)

	if err != nil {
		return nil, err
	}

	api := v1.NewAPI(client)

	return &Client{api: api, query: query}, nil
}

func (c *Client) QueryScalar(ctx context.Context) (float64, error) {
	// TODO :
	return 0, nil
}
