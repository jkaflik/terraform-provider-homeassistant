package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRenderAutomationConfig(t *testing.T) {
	t.Parallel()

	model := automationModel{
		AutomationID: types.StringValue("kitchen_motion"),
		Alias:        types.StringValue("Kitchen motion"),
		Mode:         types.StringValue("restart"),
		Triggers: []automationTriggerModel{
			{
				Type:      types.StringValue("state"),
				ID:        types.StringValue("motion"),
				EntityIDs: stringList("binary_sensor.kitchen_motion"),
				To:        types.StringValue("on"),
				ForDuration: []automationDurationModel{
					{Minutes: types.Int64Value(1)},
				},
			},
		},
		Conditions: []automationConditionModel{
			{
				Type:   types.StringValue("sun"),
				After:  types.StringValue("sunset"),
				Before: types.StringValue("sunrise"),
			},
		},
		Actions: []automationActionModel{
			{
				Type:     types.StringValue("call_service"),
				Action:   types.StringValue("light.turn_on"),
				DataYAML: types.StringValue("brightness_pct: 80\n"),
				Target: []automationTargetModel{
					{EntityIDs: stringList("light.kitchen")},
				},
			},
		},
	}

	config, err := renderAutomationConfig(model)
	if err != nil {
		t.Fatalf("renderAutomationConfig() error = %v", err)
	}
	if config["id"] != "kitchen_motion" {
		t.Fatalf("id = %#v", config["id"])
	}
	if config["mode"] != "restart" {
		t.Fatalf("mode = %#v", config["mode"])
	}

	triggers := config["triggers"].([]any)
	trigger := triggers[0].(map[string]any)
	if trigger["trigger"] != "state" || trigger["to"] != "on" {
		t.Fatalf("trigger = %#v", trigger)
	}
	forDuration := trigger["for"].(map[string]any)
	if forDuration["minutes"] != int64(1) {
		t.Fatalf("for minutes = %#v", forDuration["minutes"])
	}

	actions := config["actions"].([]any)
	action := actions[0].(map[string]any)
	if action["action"] != "light.turn_on" {
		t.Fatalf("action = %#v", action["action"])
	}
	data := action["data"].(map[string]any)
	if data["brightness_pct"] != 80 {
		t.Fatalf("brightness_pct = %#v", data["brightness_pct"])
	}
	target := action["target"].(map[string]any)
	entityIDs := target["entity_id"].([]string)
	if len(entityIDs) != 1 || entityIDs[0] != "light.kitchen" {
		t.Fatalf("target entity_id = %#v", entityIDs)
	}
}

func TestRenderAutomationConfigRejectsConflictingRawID(t *testing.T) {
	t.Parallel()

	_, err := renderAutomationConfig(automationModel{
		AutomationID: types.StringValue("expected"),
		RawYAML:      types.StringValue("id: other\n"),
	})
	if err == nil {
		t.Fatalf("renderAutomationConfig() error = nil, want conflict")
	}
}

func TestAutomationModelFromConfig(t *testing.T) {
	t.Parallel()

	model, err := automationModelFromConfig("kitchen_motion", map[string]any{
		"id":    "kitchen_motion",
		"alias": "Kitchen motion",
		"triggers": []any{
			map[string]any{
				"trigger":   "numeric_state",
				"entity_id": []any{"sensor.kitchen_temperature"},
				"above":     20.0,
			},
		},
		"conditions": []any{
			map[string]any{
				"condition": "state",
				"entity_id": "person.jan",
				"state":     "home",
			},
		},
		"actions": []any{
			map[string]any{
				"action": "light.turn_on",
				"target": map[string]any{"entity_id": "light.kitchen"},
				"data":   map[string]any{"brightness_pct": 80},
			},
		},
	})
	if err != nil {
		t.Fatalf("automationModelFromConfig() error = %v", err)
	}
	if model.Alias.ValueString() != "Kitchen motion" {
		t.Fatalf("alias = %q", model.Alias.ValueString())
	}
	if model.Triggers[0].Type.ValueString() != "numeric_state" {
		t.Fatalf("trigger type = %q", model.Triggers[0].Type.ValueString())
	}
	if model.Triggers[0].Above.ValueFloat64() != 20 {
		t.Fatalf("above = %v", model.Triggers[0].Above.ValueFloat64())
	}
	if model.Actions[0].Type.ValueString() != "call_service" {
		t.Fatalf("action type = %q", model.Actions[0].Type.ValueString())
	}
	if model.Actions[0].Action.ValueString() != "light.turn_on" {
		t.Fatalf("action = %q", model.Actions[0].Action.ValueString())
	}

	rendered, err := renderAutomationConfig(model)
	if err != nil {
		t.Fatalf("render imported model error = %v", err)
	}
	if rendered["id"] != "kitchen_motion" {
		t.Fatalf("rendered id = %#v", rendered["id"])
	}
}
