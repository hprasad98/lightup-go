package client

import (
	"context"
	"fmt"
)

// HealthzClient handles health check operations
type HealthzClient struct {
	*BaseClient
}

// NewHealthzClient creates a new health check client
func NewHealthzClient(base *BaseClient) *HealthzClient {
	return &HealthzClient{
		BaseClient: base,
	}
}

// GetHealthzInfo retrieves health check information
func (c *HealthzClient) GetHealthzInfo(ctx context.Context) (map[string]interface{}, error) {
	var healthInfo map[string]interface{}
	path := "/healthz/"

	err := c.doV0Request(ctx, "GET", path, nil, &healthInfo, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get health info: %w", err)
	}

	return healthInfo, nil
}
