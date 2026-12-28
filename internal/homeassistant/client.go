package homeassistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	defaultRequestTimeout = 30 * time.Second
	websocketReadLimit    = 16 << 20
)

type Client struct {
	endpoint string
	token    string
}

func NewClient(endpoint, token string) *Client {
	return &Client{
		endpoint: strings.TrimRight(endpoint, "/"),
		token:    token,
	}
}

func (c *Client) Call(ctx context.Context, msgType string, payload map[string]any, out any) error {
	conn, err := c.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()

	req := map[string]any{
		"id":   1,
		"type": msgType,
	}
	for key, value := range payload {
		req[key] = value
	}

	if err := writeJSON(ctx, conn, req); err != nil {
		return fmt.Errorf("send %s request: %w", msgType, err)
	}

	for {
		var resp wsResponse
		if err := readJSON(ctx, conn, &resp); err != nil {
			return fmt.Errorf("read %s response: %w", msgType, err)
		}

		if resp.ID != 1 || resp.Type != "result" {
			continue
		}

		if !resp.Success {
			if resp.Error.Code == "not_found" {
				return ErrNotFound
			}
			return fmt.Errorf("home assistant websocket %s failed: %s", msgType, resp.Error.Message)
		}

		if out == nil || len(resp.Result) == 0 || string(resp.Result) == "null" {
			return nil
		}

		if err := json.Unmarshal(resp.Result, out); err != nil {
			return fmt.Errorf("decode %s result: %w", msgType, err)
		}

		return nil
	}
}

func (c *Client) connect(ctx context.Context) (*websocket.Conn, error) {
	if c.endpoint == "" {
		return nil, errors.New("home assistant endpoint is empty")
	}
	if c.token == "" {
		return nil, errors.New("home assistant token is empty")
	}

	wsURL, err := websocketURL(c.endpoint)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"User-Agent": []string{"terraform-provider-homeassistant"}},
	})
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", wsURL, err)
	}
	conn.SetReadLimit(websocketReadLimit)

	if err := c.authenticate(ctx, conn); err != nil {
		conn.Close(websocket.StatusPolicyViolation, "auth failed")
		return nil, err
	}

	return conn, nil
}

func (c *Client) authenticate(ctx context.Context, conn *websocket.Conn) error {
	var authRequired wsMessage
	if err := readJSON(ctx, conn, &authRequired); err != nil {
		return fmt.Errorf("read auth_required: %w", err)
	}
	if authRequired.Type != "auth_required" {
		return fmt.Errorf("unexpected first websocket message type %q", authRequired.Type)
	}

	if err := writeJSON(ctx, conn, map[string]any{
		"type":         "auth",
		"access_token": c.token,
	}); err != nil {
		return fmt.Errorf("send auth: %w", err)
	}

	var authResult wsMessage
	if err := readJSON(ctx, conn, &authResult); err != nil {
		return fmt.Errorf("read auth result: %w", err)
	}

	switch authResult.Type {
	case "auth_ok":
		return nil
	case "auth_invalid":
		if authResult.Message != "" {
			return fmt.Errorf("home assistant authentication failed: %s", authResult.Message)
		}
		return errors.New("home assistant authentication failed")
	default:
		return fmt.Errorf("unexpected auth websocket message type %q", authResult.Type)
	}
}

func websocketURL(endpoint string) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse home assistant endpoint: %w", err)
	}

	switch parsed.Scheme {
	case "http":
		parsed.Scheme = "ws"
	case "https":
		parsed.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("unsupported home assistant endpoint scheme %q", parsed.Scheme)
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/api/websocket"
	parsed.RawQuery = ""
	parsed.Fragment = ""

	return parsed.String(), nil
}

func readJSON(ctx context.Context, conn *websocket.Conn, target any) error {
	_, data, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

var writeMu sync.Mutex

func writeJSON(ctx context.Context, conn *websocket.Conn, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	writeMu.Lock()
	defer writeMu.Unlock()

	return conn.Write(ctx, websocket.MessageText, data)
}

type wsMessage struct {
	Type    string `json:"type"`
	Message string `json:"message,omitempty"`
}

type wsResponse struct {
	ID      int             `json:"id"`
	Type    string          `json:"type"`
	Success bool            `json:"success"`
	Result  json.RawMessage `json:"result"`
	Error   struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}
