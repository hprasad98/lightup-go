package client

import (
	"context"
	"fmt"
)

// HealthzClient reads the server's health information.
// Create one with NewHealthzClient.
type HealthzClient struct {
	*BaseClient
}

// NewHealthzClient returns a HealthzClient that sends its requests through base.
func NewHealthzClient(base *BaseClient) *HealthzClient {
	return &HealthzClient{
		BaseClient: base,
	}
}

// GetHealthzInfo returns the health information the server reports, as the
// decoded JSON object.
// It sends GET /api/v0/healthz/. This path always uses API version v0, whatever
// version the client is configured with.
func (c *HealthzClient) GetHealthzInfo(ctx context.Context) (map[string]interface{}, error) {
	var healthInfo map[string]interface{}
	path := "/healthz/"

	err := c.doV0Request(ctx, "GET", path, nil, &healthInfo, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get health info: %w", err)
	}

	return healthInfo, nil
}
