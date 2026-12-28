package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTriggerImportIsLossless(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		config map[string]any
		typ    string
	}{
		"state": {
			config: map[string]any{"trigger": "state", "entity_id": "light.a", "to": "on", "for": map[string]any{"minutes": 5.0}},
			typ:    "state",
		},
		"legacy platform key": {
			config: map[string]any{"platform": "state", "entity_id": []any{"light.a", "light.b"}},
			typ:    "state",
		},
		"numeric time pattern": {
			config: map[string]any{"trigger": "time_pattern", "minutes": 5.0},
			typ:    "time_pattern",
		},
		"device with entity": {
			config: map[string]any{"trigger": "device", "device_id": "abc", "domain": "light", "type": "turned_on", "entity_id": "light.a"},
			typ:    "device",
		},
		"time with offset": {
			config: map[string]any{"trigger": "time", "at": map[string]any{"entity_id": "input_datetime.a", "offset": "-00:30:00"}},
			typ:    "raw",
		},
		"list of target states": {
			config: map[string]any{"trigger": "state", "entity_id": "light.a", "to": []any{"on", "off"}},
			typ:    "raw",
		},
		"null target state": {
			config: map[string]any{"trigger": "state", "entity_id": "light.a", "to": nil},
			typ:    "raw",
		},
		"templated duration": {
			config: map[string]any{"trigger": "state", "entity_id": "light.a", "for": map[string]any{"minutes": "{{ 5 }}"}},
			typ:    "raw",
		},
		"list of triggers": {
			config: map[string]any{"triggers": []any{map[string]any{"trigger": "homeassistant", "event": "start"}}},
			typ:    "raw",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			model := automationTriggerModelFromConfig(test.config)
			if got := model.Type.ValueString(); got != test.typ {
				t.Errorf("type = %q, want %q", got, test.typ)
			}
			assertRendersTo(t, model, test.config, renderAutomationTrigger)
		})
	}
}

func TestConditionImportIsLossless(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		config map[string]any
		typ    string
	}{
		"state list": {
			config: map[string]any{"condition": "state", "entity_id": "light.a", "state": []any{"on", "off"}},
			typ:    "state",
		},
		"entity list": {
			config: map[string]any{"condition": "state", "entity_id": []any{"light.a", "light.b"}, "state": "on"},
			typ:    "raw",
		},
		"device with entity": {
			config: map[string]any{"condition": "device", "device_id": "abc", "domain": "light", "type": "is_on", "entity_id": "light.a"},
			typ:    "device",
		},
		"shorthand or": {
			config: map[string]any{"or": []any{map[string]any{"condition": "trigger", "id": "a"}}},
			typ:    "raw",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			model := automationConditionModelFromConfig(test.config)
			if got := model.Type.ValueString(); got != test.typ {
				t.Errorf("type = %q, want %q", got, test.typ)
			}
			assertRendersTo(t, model, test.config, renderAutomationCondition)
		})
	}
}

func TestActionImportIsLossless(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		config map[string]any
		typ    string
	}{
		"legacy service key": {
			config: map[string]any{"service": "light.turn_on", "target": map[string]any{"entity_id": "light.a"}},
			typ:    "call_service",
		},
		"response variable": {
			config: map[string]any{"action": "weather.get_forecasts", "response_variable": "forecast"},
			typ:    "call_service",
		},
		"single if condition": {
			config: map[string]any{
				"if":   []any{map[string]any{"condition": "trigger", "id": "a"}},
				"then": []any{map[string]any{"action": "light.turn_on"}},
			},
			typ: "if",
		},
		"floor target": {
			config: map[string]any{"action": "light.turn_on", "target": map[string]any{"floor_id": "ground"}},
			typ:    "raw",
		},
		"delay object": {
			config: map[string]any{"delay": map[string]any{"seconds": "{{ range(0, 60) | random }}"}},
			typ:    "raw",
		},
		"timeout object": {
			config: map[string]any{"wait_template": "{{ true }}", "timeout": map[string]any{"minutes": 5.0}},
			typ:    "raw",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			model := automationActionModelFromConfig(test.config)
			if got := model.Type.ValueString(); got != test.typ {
				t.Errorf("type = %q, want %q", got, test.typ)
			}
			assertRendersTo(t, model, test.config, renderAutomationAction)
		})
	}
}

func TestReadKeepsEquivalentBlocks(t *testing.T) {
	t.Parallel()

	prior := automationActionModel{
		Type:    types.StringValue("raw"),
		RawYAML: types.StringValue("action: light.turn_on\ntarget:\n  entity_id: light.a\n"),
	}
	remote := automationActionModelFromConfig(map[string]any{
		"action": "light.turn_on",
		"target": map[string]any{"entity_id": []any{"light.a"}},
	})
	preserveAutomationActionStrings(prior, &remote)
	if remote.Type.ValueString() != "raw" || remote.RawYAML != prior.RawYAML {
		t.Fatalf("equivalent action was replaced: %#v", remote)
	}

	remote = automationActionModelFromConfig(map[string]any{
		"action": "light.turn_on",
		"target": map[string]any{"entity_id": []any{"light.b"}},
	})
	preserveAutomationActionStrings(prior, &remote)
	if remote.Type.ValueString() != "call_service" {
		t.Fatalf("changed action was hidden: %#v", remote)
	}
}

func assertRendersTo[T any](t *testing.T, model T, want map[string]any, render func(T) (map[string]any, error)) {
	t.Helper()
	got, err := render(model)
	if err != nil {
		t.Fatalf("render error = %v", err)
	}
	if !sameBlock(got, want) {
		t.Fatalf("rendered %#v, want %#v", got, want)
	}
}
