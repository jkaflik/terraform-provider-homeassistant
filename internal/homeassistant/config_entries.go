package homeassistant

import (
	"context"
	"net/http"
	"net/url"
)

type ConfigEntry struct {
	EntryID         string `json:"entry_id"`
	Domain          string `json:"domain"`
	Title           string `json:"title"`
	Source          string `json:"source"`
	State           string `json:"state"`
	SupportsOptions bool   `json:"supports_options"`
	DisabledBy      string `json:"disabled_by"`
}

type FlowStep struct {
	Type        string         `json:"type"`
	FlowID      string         `json:"flow_id"`
	Handler     string         `json:"handler"`
	StepID      string         `json:"step_id"`
	DataSchema  []FlowField    `json:"data_schema"`
	MenuOptions any            `json:"menu_options"`
	Result      *ConfigEntry   `json:"result"`
	Errors      map[string]any `json:"errors"`
}

type FlowField struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Required    bool           `json:"required"`
	Description map[string]any `json:"description"`
	Schema      []FlowField    `json:"schema"`
}

type EntityRegistryEntry struct {
	EntityID      string `json:"entity_id"`
	ConfigEntryID string `json:"config_entry_id"`
	Platform      string `json:"platform"`
}

func (c *Client) CreateConfigFlow(ctx context.Context, handler string) (*FlowStep, error) {
	var step FlowStep
	if err := c.CallREST(ctx, http.MethodPost, "/api/config/config_entries/flow", map[string]any{
		"handler": handler,
	}, &step); err != nil {
		return nil, err
	}
	return &step, nil
}

func (c *Client) SubmitConfigFlow(ctx context.Context, flowID string, input map[string]any) (*FlowStep, error) {
	var step FlowStep
	if err := c.CallREST(ctx, http.MethodPost, configFlowPath(flowID), input, &step); err != nil {
		return nil, err
	}
	return &step, nil
}

func (c *Client) DeleteConfigFlow(ctx context.Context, flowID string) error {
	return c.CallREST(ctx, http.MethodDelete, configFlowPath(flowID), nil, nil)
}

func (c *Client) CreateOptionsFlow(ctx context.Context, entryID string) (*FlowStep, error) {
	var step FlowStep
	if err := c.CallREST(ctx, http.MethodPost, "/api/config/config_entries/options/flow", map[string]any{
		"handler": entryID,
	}, &step); err != nil {
		return nil, err
	}
	return &step, nil
}

func (c *Client) SubmitOptionsFlow(ctx context.Context, flowID string, input map[string]any) (*FlowStep, error) {
	var step FlowStep
	if err := c.CallREST(ctx, http.MethodPost, optionsFlowPath(flowID), input, &step); err != nil {
		return nil, err
	}
	return &step, nil
}

func (c *Client) DeleteOptionsFlow(ctx context.Context, flowID string) error {
	return c.CallREST(ctx, http.MethodDelete, optionsFlowPath(flowID), nil, nil)
}

func (c *Client) FetchConfigEntry(ctx context.Context, entryID string) (*ConfigEntry, error) {
	var result struct {
		ConfigEntry ConfigEntry `json:"config_entry"`
	}
	if err := c.Call(ctx, "config_entries/get_single", map[string]any{
		"entry_id": entryID,
	}, &result); err != nil {
		return nil, err
	}
	if result.ConfigEntry.EntryID == "" {
		return nil, ErrNotFound
	}
	return &result.ConfigEntry, nil
}

func (c *Client) DeleteConfigEntry(ctx context.Context, entryID string) error {
	return c.CallREST(ctx, http.MethodDelete, configEntryPath(entryID), nil, nil)
}

func (c *Client) ListEntityRegistry(ctx context.Context) ([]EntityRegistryEntry, error) {
	var entries []EntityRegistryEntry
	if err := c.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func configFlowPath(flowID string) string {
	return "/api/config/config_entries/flow/" + url.PathEscape(flowID)
}

func optionsFlowPath(flowID string) string {
	return "/api/config/config_entries/options/flow/" + url.PathEscape(flowID)
}

func configEntryPath(entryID string) string {
	return "/api/config/config_entries/entry/" + url.PathEscape(entryID)
}
