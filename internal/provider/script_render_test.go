package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRenderScriptConfig(t *testing.T) {
	t.Parallel()

	model := scriptModel{
		ScriptID:      types.StringValue("kitchen_bright"),
		Alias:         types.StringValue("Kitchen bright"),
		Description:   types.StringValue("Turn kitchen lights bright"),
		Icon:          types.StringValue("mdi:script-text-play"),
		Mode:          types.StringValue("restart"),
		VariablesYAML: types.StringValue("brightness: 90\n"),
		Sequence: []automationActionModel{
			{
				Type:     types.StringValue("call_service"),
				Action:   types.StringValue("light.turn_on"),
				DataYAML: types.StringValue("brightness_pct: \"{{ brightness }}\"\n"),
				Target: []automationTargetModel{
					{EntityIDs: stringList("light.kitchen")},
				},
			},
		},
	}

	config, err := renderScriptConfig(model)
	if err != nil {
		t.Fatalf("renderScriptConfig() error = %v", err)
	}
	if _, ok := config["id"]; ok {
		t.Fatalf("script config unexpectedly includes id: %#v", config["id"])
	}
	if config["alias"] != "Kitchen bright" || config["mode"] != "restart" || config["icon"] != "mdi:script-text-play" {
		t.Fatalf("metadata = %#v", config)
	}
	variables := config["variables"].(map[string]any)
	if variables["brightness"] != 90 {
		t.Fatalf("variables = %#v", variables)
	}
	sequence := config["sequence"].([]any)
	action := sequence[0].(map[string]any)
	if action["action"] != "light.turn_on" {
		t.Fatalf("action = %#v", action)
	}
	data := action["data"].(map[string]any)
	if data["brightness_pct"] != "{{ brightness }}" {
		t.Fatalf("brightness_pct = %#v", data["brightness_pct"])
	}
}

func TestScriptModelFromConfig(t *testing.T) {
	t.Parallel()

	model, err := scriptModelFromConfig("kitchen_bright", map[string]any{
		"alias": "Kitchen bright",
		"mode":  "restart",
		"fields": map[string]any{
			"brightness": map[string]any{"selector": map[string]any{"number": map[string]any{}}},
		},
		"sequence": []any{
			map[string]any{
				"action": "light.turn_on",
				"target": map[string]any{"entity_id": "light.kitchen"},
			},
		},
	})
	if err != nil {
		t.Fatalf("scriptModelFromConfig() error = %v", err)
	}
	if model.ScriptID.ValueString() != "kitchen_bright" {
		t.Fatalf("script_id = %q", model.ScriptID.ValueString())
	}
	if model.Mode.ValueString() != "restart" {
		t.Fatalf("mode = %q", model.Mode.ValueString())
	}
	if len(model.Sequence) != 1 || model.Sequence[0].Type.ValueString() != "call_service" {
		t.Fatalf("sequence = %#v", model.Sequence)
	}
	if !stringIsSet(model.FieldsYAML) {
		t.Fatalf("fields_yaml was not set")
	}
}
