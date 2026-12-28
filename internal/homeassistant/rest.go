package homeassistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

var ErrNotFound = errors.New("home assistant resource not found")

func (c *Client) CallREST(ctx context.Context, method, apiPath string, input any, out any) error {
	restURL, err := c.restURL(apiPath)
	if err != nil {
		return err
	}

	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return fmt.Errorf("encode %s %s request: %w", method, apiPath, err)
		}
		body = bytes.NewReader(data)
	}

	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, restURL, body)
	if err != nil {
		return fmt.Errorf("create %s %s request: %w", method, apiPath, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-homeassistant")
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("send %s %s request: %w", method, apiPath, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusNotFound || (resp.StatusCode == http.StatusBadRequest && strings.Contains(string(message), "Resource not found")) {
			return ErrNotFound
		}
		return fmt.Errorf("home assistant REST %s %s failed: %s: %s", method, apiPath, resp.Status, strings.TrimSpace(string(message)))
	}

	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("decode %s %s response: %w", method, apiPath, err)
	}

	return nil
}

func (c *Client) restURL(apiPath string) (string, error) {
	if c.endpoint == "" {
		return "", errors.New("home assistant endpoint is empty")
	}
	if c.token == "" {
		return "", errors.New("home assistant token is empty")
	}

	parsed, err := url.Parse(c.endpoint)
	if err != nil {
		return "", fmt.Errorf("parse home assistant endpoint: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("unsupported home assistant endpoint scheme %q", parsed.Scheme)
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/" + strings.TrimLeft(apiPath, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""

	return parsed.String(), nil
}
