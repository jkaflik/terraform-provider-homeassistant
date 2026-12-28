package homeassistant

import "context"

func (c *Client) ListHelpers(ctx context.Context, domain string) ([]map[string]any, error) {
	var helpers []map[string]any
	if err := c.Call(ctx, domain+"/list", nil, &helpers); err != nil {
		return nil, err
	}
	return helpers, nil
}

func (c *Client) CreateHelper(ctx context.Context, domain string, payload map[string]any) (map[string]any, error) {
	var helper map[string]any
	if err := c.Call(ctx, domain+"/create", payload, &helper); err != nil {
		return nil, err
	}
	return helper, nil
}

func (c *Client) UpdateHelper(ctx context.Context, domain, helperID string, payload map[string]any) (map[string]any, error) {
	request := map[string]any{domain + "_id": helperID}
	for key, value := range payload {
		request[key] = value
	}

	var helper map[string]any
	if err := c.Call(ctx, domain+"/update", request, &helper); err != nil {
		return nil, err
	}
	return helper, nil
}

func (c *Client) DeleteHelper(ctx context.Context, domain, helperID string) error {
	return c.Call(ctx, domain+"/delete", map[string]any{
		domain + "_id": helperID,
	}, nil)
}
