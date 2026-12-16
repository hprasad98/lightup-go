package client

import "context"

// WorkspaceService is the set of WorkspaceClient methods that callers can
// replace with a test double.
type WorkspaceService interface {
	ListWorkspaces(ctx context.Context) ([]Workspace, error)
	GetWorkspace(ctx context.Context, workspaceID string) (*Workspace, error)
	GetWorkspacesByName(ctx context.Context, name string) ([]Workspace, error)
	CreateWorkspace(ctx context.Context, name string) (*Workspace, error)
	UpdateWorkspace(ctx context.Context, workspace *Workspace) (*Workspace, error)
	DeleteWorkspace(ctx context.Context, workspaceID string) error
}

// MetricService is the set of MetricClient methods that callers can replace with
// a test double.
type MetricService interface {
	ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error)
	GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error)
	GetMetricByName(ctx context.Context, workspaceID, name string) ([]map[string]interface{}, error)
	CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error)
	UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error)
	DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error
}

// MonitorService is the set of MonitorClient methods that callers can replace
// with a test double.
type MonitorService interface {
	ListMonitors(ctx context.Context, workspaceID string) ([]Monitor, error)
	GetMonitor(ctx context.Context, workspaceID, monitorID string) (*Monitor, error)
	GetMonitorByName(ctx context.Context, workspaceID, name string) ([]Monitor, error)
	GetMonitorsByMetric(ctx context.Context, workspaceID, metricID string) ([]Monitor, error)
	CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
	UpdateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
	DeleteMonitor(ctx context.Context, workspaceID, monitorID string) error
}

// Ensure clients implement interfaces
var (
	_ WorkspaceService = (*WorkspaceClient)(nil)
	_ MetricService    = (*MetricClient)(nil)
	_ MonitorService   = (*MonitorClient)(nil)
)
