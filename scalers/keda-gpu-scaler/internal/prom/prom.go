package prom

import (
    "context"
    "errors"
    "time"

	promapi "github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	model "github.com/prometheus/common/model"
)

type Querier interface {
    QueryScalar(ctx context.Context) (float64, error)
}

type Client struct {
	api   v1.API
	query string
	timeout time.Duration
}

// ErrNoData is returned when Prometheus responds successfully but there is no
// sample/value for the given query at the requested time.
var ErrNoData = errors.New("prom: no_data")

func NewClient(promURL, query string, timeout float64) (*Client, error) {

	cfg := promapi.Config{
		Address: promURL,
	}

	client, err := promapi.NewClient(cfg)

	if err != nil {
		return nil, err
	}

	api := v1.NewAPI(client)

	return &Client{api: api, query: query, timeout: time.Duration(timeout) * time.Second}, nil
}

func (c *Client) QueryScalar(ctx context.Context) (float64, error) {
	// Setup de contexte avec timeout (5s)
	ctx2, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if c.api == nil {
		return 0, errors.New("no API in client")
	}

	val, warnings, err := c.api.Query(ctx2, c.query, time.Now())

	if err != nil {
		return 0, err
	}

    if len(warnings) > 0 {
        // Intentionally ignore warnings in the client; callers may log them.
    }

	switch v := val.(type) {
    case model.Vector:
        if len(v) == 0 {
            return 0, ErrNoData
        } else {
            return float64(v[0].Value), nil
        }
    case *model.Scalar:
        return float64(v.Value), nil
    default:
        return 0, ErrNoData
    }
}
