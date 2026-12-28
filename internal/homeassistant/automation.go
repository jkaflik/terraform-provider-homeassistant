package homeassistant

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) FetchAutomationConfig(ctx context.Context, automationID string) (map[string]any, error) {
	var config map[string]any
	if err := c.CallREST(ctx, http.MethodGet, automationConfigPath(automationID), nil, &config); err != nil {
		return nil, err
	}
	return config, nil
}

func (c *Client) SaveAutomationConfig(ctx context.Context, automationID string, config map[string]any) error {
	if len(config) == 0 {
		return fmt.Errorf("automation config is empty")
	}
	return c.CallREST(ctx, http.MethodPost, automationConfigPath(automationID), config, nil)
}

func (c *Client) DeleteAutomationConfig(ctx context.Context, automationID string) error {
	return c.CallREST(ctx, http.MethodDelete, automationConfigPath(automationID), nil, nil)
}

func automationConfigPath(automationID string) string {
	return "/api/config/automation/config/" + url.PathEscape(automationID)
}
