package homeassistant

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) FetchScriptConfig(ctx context.Context, scriptID string) (map[string]any, error) {
	var config map[string]any
	if err := c.CallREST(ctx, http.MethodGet, scriptConfigPath(scriptID), nil, &config); err != nil {
		return nil, err
	}
	return config, nil
}

func (c *Client) SaveScriptConfig(ctx context.Context, scriptID string, config map[string]any) error {
	if len(config) == 0 {
		return fmt.Errorf("script config is empty")
	}
	return c.CallREST(ctx, http.MethodPost, scriptConfigPath(scriptID), config, nil)
}

func (c *Client) DeleteScriptConfig(ctx context.Context, scriptID string) error {
	return c.CallREST(ctx, http.MethodDelete, scriptConfigPath(scriptID), nil, nil)
}

func scriptConfigPath(scriptID string) string {
	return "/api/config/script/config/" + url.PathEscape(scriptID)
}
