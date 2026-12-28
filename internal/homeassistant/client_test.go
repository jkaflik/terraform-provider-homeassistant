package homeassistant

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
)

func TestWebsocketURL(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"http://homeassistant.local:8123":        "ws://homeassistant.local:8123/api/websocket",
		"https://hass.example.com":               "wss://hass.example.com/api/websocket",
		"wss://hass.example.com/base/":           "wss://hass.example.com/base/api/websocket",
		"ws://homeassistant.local:8123/path?q=1": "ws://homeassistant.local:8123/path/api/websocket",
	}

	for input, expected := range tests {
		input, expected := input, expected
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			actual, err := websocketURL(input)
			if err != nil {
				t.Fatalf("websocketURL() error = %v", err)
			}
			if actual != expected {
				t.Fatalf("websocketURL() = %q, want %q", actual, expected)
			}
		})
	}
}

func TestCallREST(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/config/automation/config/kitchen_motion" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("Authorization = %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("Content-Type = %q", r.Header.Get("Content-Type"))
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["alias"] != "Kitchen motion" {
			t.Fatalf("alias = %#v", body["alias"])
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"result": "ok"}); err != nil {
			t.Fatal(err)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, "test-token")
	var out map[string]any
	err := client.CallREST(context.Background(), http.MethodPost, "/api/config/automation/config/kitchen_motion", map[string]any{"alias": "Kitchen motion"}, &out)
	if err != nil {
		t.Fatalf("CallREST() error = %v", err)
	}
	if out["result"] != "ok" {
		t.Fatalf("result = %#v", out["result"])
	}
}

func TestCallReadsLargeWebsocketResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("accept websocket: %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")
		ctx := r.Context()
		if err := writeJSON(ctx, conn, map[string]any{"type": "auth_required"}); err != nil {
			t.Errorf("write auth_required: %v", err)
			return
		}
		var auth map[string]any
		if err := readJSON(ctx, conn, &auth); err != nil {
			t.Errorf("read auth: %v", err)
			return
		}
		if err := writeJSON(ctx, conn, map[string]any{"type": "auth_ok"}); err != nil {
			t.Errorf("write auth_ok: %v", err)
			return
		}
		var request map[string]any
		if err := readJSON(ctx, conn, &request); err != nil {
			t.Errorf("read request: %v", err)
			return
		}
		if err := writeJSON(ctx, conn, map[string]any{
			"id":      1,
			"type":    "result",
			"success": true,
			"result":  map[string]any{"value": strings.Repeat("x", 64<<10)},
		}); err != nil {
			t.Errorf("write result: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, "test-token")
	var result map[string]string
	if err := client.Call(context.Background(), "test/large", nil, &result); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if len(result["value"]) != 64<<10 {
		t.Fatalf("value length = %d", len(result["value"]))
	}
}

func TestCallRESTNotFound(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, "test-token")
	err := client.CallREST(context.Background(), http.MethodGet, "/api/config/automation/config/missing", nil, nil)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("CallREST() error = %v, want ErrNotFound", err)
	}
}

func TestCallRESTBadRequestResourceNotFound(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"Resource not found"}`, http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, "test-token")
	err := client.CallREST(context.Background(), http.MethodDelete, "/api/config/automation/config/missing", nil, nil)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("CallREST() error = %v, want ErrNotFound", err)
	}
}

func TestAutomationConfigPathEscapesID(t *testing.T) {
	t.Parallel()

	actual := automationConfigPath("folder/automation id")
	expected := "/api/config/automation/config/folder%2Fautomation%20id"
	if actual != expected {
		t.Fatalf("automationConfigPath() = %q, want %q", actual, expected)
	}
}

func TestScriptConfigPathEscapesID(t *testing.T) {
	t.Parallel()

	actual := scriptConfigPath("folder/script id")
	expected := "/api/config/script/config/folder%2Fscript%20id"
	if actual != expected {
		t.Fatalf("scriptConfigPath() = %q, want %q", actual, expected)
	}
}

func TestConfigEntryPathsEscapeID(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		configFlowPath("flow/id 1"):   "/api/config/config_entries/flow/flow%2Fid%201",
		optionsFlowPath("flow/id 1"):  "/api/config/config_entries/options/flow/flow%2Fid%201",
		configEntryPath("entry/id 1"): "/api/config/config_entries/entry/entry%2Fid%201",
	}

	for actual, expected := range tests {
		if actual != expected {
			t.Fatalf("path = %q, want %q", actual, expected)
		}
	}
}
