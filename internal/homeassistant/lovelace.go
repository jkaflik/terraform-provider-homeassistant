package homeassistant

import (
	"context"
	"fmt"
)

func (c *Client) ListDashboards(ctx context.Context) ([]Dashboard, error) {
	var dashboards []Dashboard
	if err := c.Call(ctx, "lovelace/dashboards/list", nil, &dashboards); err != nil {
		return nil, err
	}
	return dashboards, nil
}

func (c *Client) CreateDashboard(ctx context.Context, input CreateDashboardInput) (*Dashboard, error) {
	payload := map[string]any{
		"url_path":        input.URLPath,
		"mode":            "storage",
		"title":           input.Title,
		"show_in_sidebar": input.ShowInSidebar,
		"require_admin":   input.RequireAdmin,
	}
	if input.Icon != "" {
		payload["icon"] = input.Icon
	}

	var dashboard Dashboard
	if err := c.Call(ctx, "lovelace/dashboards/create", payload, &dashboard); err != nil {
		return nil, err
	}
	return &dashboard, nil
}

func (c *Client) UpdateDashboard(ctx context.Context, dashboardID string, input UpdateDashboardInput) (*Dashboard, error) {
	payload := map[string]any{
		"dashboard_id":    dashboardID,
		"title":           input.Title,
		"show_in_sidebar": input.ShowInSidebar,
		"require_admin":   input.RequireAdmin,
	}
	if input.Icon != "" {
		payload["icon"] = input.Icon
	}

	var dashboard Dashboard
	if err := c.Call(ctx, "lovelace/dashboards/update", payload, &dashboard); err != nil {
		return nil, err
	}
	return &dashboard, nil
}

func (c *Client) DeleteDashboard(ctx context.Context, dashboardID string) error {
	return c.Call(ctx, "lovelace/dashboards/delete", map[string]any{
		"dashboard_id": dashboardID,
	}, nil)
}

func (c *Client) FetchLovelaceConfig(ctx context.Context, urlPath string) (map[string]any, error) {
	var config map[string]any
	if err := c.Call(ctx, "lovelace/config", map[string]any{
		"url_path": urlPath,
		"force":    true,
	}, &config); err != nil {
		return nil, err
	}
	return config, nil
}

func (c *Client) SaveLovelaceConfig(ctx context.Context, urlPath string, config map[string]any) error {
	if len(config) == 0 {
		return fmt.Errorf("lovelace config is empty")
	}
	return c.Call(ctx, "lovelace/config/save", map[string]any{
		"url_path": urlPath,
		"config":   config,
	}, nil)
}

func (c *Client) DeleteLovelaceConfig(ctx context.Context, urlPath string) error {
	return c.Call(ctx, "lovelace/config/delete", map[string]any{
		"url_path": urlPath,
	}, nil)
}
