package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

func TestRenderTemplateEntityOptionsSensor(t *testing.T) {
	t.Parallel()

	model := templateEntityModel{
		TemplateType:      types.StringValue("sensor"),
		Name:              types.StringValue("Average temperature"),
		State:             types.StringValue("{{ states('sensor.a') | float }}"),
		Availability:      types.StringValue("{{ has_value('sensor.a') }}"),
		DeviceClass:       types.StringValue("temperature"),
		StateClass:        types.StringValue("measurement"),
		UnitOfMeasurement: types.StringValue("C"),
		RawOptionsYAML: types.StringValue(`
state: wrong
unit_of_measurement: wrong
`),
	}

	options, err := renderTemplateEntityOptions(model, true)
	if err != nil {
		t.Fatalf("renderTemplateEntityOptions() error = %v", err)
	}
	if options["name"] != "Average temperature" {
		t.Fatalf("name = %#v", options["name"])
	}
	if options["state"] != "{{ states('sensor.a') | float }}" {
		t.Fatalf("state = %#v", options["state"])
	}
	if options["unit_of_measurement"] != "C" {
		t.Fatalf("unit_of_measurement = %#v", options["unit_of_measurement"])
	}
	advanced := options["advanced_options"].(map[string]any)
	if advanced["availability"] != "{{ has_value('sensor.a') }}" {
		t.Fatalf("availability = %#v", advanced["availability"])
	}
}

func TestRenderTemplateEntityOptionsSwitchAction(t *testing.T) {
	t.Parallel()

	model := templateEntityModel{
		TemplateType: types.StringValue("switch"),
		Name:         types.StringValue("Virtual switch"),
		State:        types.StringValue("{{ is_state('input_boolean.virtual', 'on') }}"),
		TurnOnYAML: types.StringValue(`
action: input_boolean.turn_on
target:
  entity_id: input_boolean.virtual
`),
		TurnOffYAML: types.StringValue(`
- action: input_boolean.turn_off
  target:
    entity_id: input_boolean.virtual
`),
	}

	options, err := renderTemplateEntityOptions(model, true)
	if err != nil {
		t.Fatalf("renderTemplateEntityOptions() error = %v", err)
	}
	if options["value_template"] != "{{ is_state('input_boolean.virtual', 'on') }}" {
		t.Fatalf("value_template = %#v", options["value_template"])
	}
	turnOn := options["turn_on"].(map[string]any)
	if turnOn["action"] != "input_boolean.turn_on" {
		t.Fatalf("turn_on action = %#v", turnOn["action"])
	}
	turnOff := options["turn_off"].([]any)
	if len(turnOff) != 1 {
		t.Fatalf("turn_off = %#v", turnOff)
	}
}

func TestRenderTemplateEntityOptionsFanModes(t *testing.T) {
	t.Parallel()

	model := templateEntityModel{
		TemplateType: types.StringValue("fan"),
		Name:         types.StringValue("Air handling unit"),
		State:        types.StringValue("{{ is_state('switch.fan', 'on') }}"),
		Percentage:   types.StringValue("{{ states('sensor.fan_speed') }}"),
		PresetMode:   types.StringValue("{{ 'auto' if is_state('switch.auto', 'on') else 'manual' }}"),
		PresetModes:  stringList("auto", "manual", "boost"),
		Oscillating:  types.StringValue("{{ is_state('switch.bypass', 'on') }}"),
		Direction:    types.StringValue("{{ 'reverse' if is_state('switch.winter', 'on') else 'forward' }}"),
		Optimistic:   types.BoolValue(true),
		SetPresetModeYAML: types.StringValue(`
action: script.set_fan_preset
data:
  preset_mode: "{{ preset_mode }}"
`),
		SetOscillatingYAML: types.StringValue(`
action: switch.turn_{{ 'on' if oscillating else 'off' }}
target:
  entity_id: switch.bypass
`),
		SetDirectionYAML: types.StringValue(`
action: script.set_fan_direction
data:
  direction: "{{ direction }}"
`),
	}

	options, err := renderTemplateEntityOptions(model, true)
	if err != nil {
		t.Fatalf("renderTemplateEntityOptions() error = %v", err)
	}
	if options["preset_mode"] != "{{ 'auto' if is_state('switch.auto', 'on') else 'manual' }}" {
		t.Fatalf("preset_mode = %#v", options["preset_mode"])
	}
	presetModes := options["preset_modes"].([]string)
	if len(presetModes) != 3 || presetModes[2] != "boost" {
		t.Fatalf("preset_modes = %#v", presetModes)
	}
	if options["oscillating"] != "{{ is_state('switch.bypass', 'on') }}" {
		t.Fatalf("oscillating = %#v", options["oscillating"])
	}
	if options["direction"] != "{{ 'reverse' if is_state('switch.winter', 'on') else 'forward' }}" {
		t.Fatalf("direction = %#v", options["direction"])
	}
	if options["optimistic"] != true {
		t.Fatalf("optimistic = %#v", options["optimistic"])
	}
	setPresetMode := options["set_preset_mode"].(map[string]any)
	if setPresetMode["action"] != "script.set_fan_preset" {
		t.Fatalf("set_preset_mode action = %#v", setPresetMode["action"])
	}
	setOscillating := options["set_oscillating"].(map[string]any)
	if setOscillating["action"] != "switch.turn_{{ 'on' if oscillating else 'off' }}" {
		t.Fatalf("set_oscillating action = %#v", setOscillating["action"])
	}
	setDirection := options["set_direction"].(map[string]any)
	if setDirection["action"] != "script.set_fan_direction" {
		t.Fatalf("set_direction action = %#v", setDirection["action"])
	}
}

func TestTemplateOptionsFromFlowStep(t *testing.T) {
	t.Parallel()

	step := &homeassistant.FlowStep{DataSchema: []homeassistant.FlowField{
		{
			Name:        "state",
			Description: map[string]any{"suggested_value": "{{ 1 }}"},
		},
		{
			Name: "advanced_options",
			Schema: []homeassistant.FlowField{
				{
					Name:        "availability",
					Description: map[string]any{"suggested_value": "{{ true }}"},
				},
			},
		},
	}}

	options, fieldNames := templateOptionsFromFlowStep(step)
	if options["state"] != "{{ 1 }}" {
		t.Fatalf("state option = %#v", options["state"])
	}
	advanced := options["advanced_options"].(map[string]any)
	if advanced["availability"] != "{{ true }}" {
		t.Fatalf("advanced availability = %#v", advanced["availability"])
	}
	if !fieldNames["advanced_options.availability"] {
		t.Fatalf("missing nested field name")
	}
}

func TestApplyTemplateOptionsToModel(t *testing.T) {
	t.Parallel()

	model := templateEntityModel{
		State:        types.StringValue("old"),
		Availability: types.StringValue("old"),
	}
	entry := homeassistant.ConfigEntry{EntryID: "entry-1", Domain: "template", Title: "Average temperature"}
	step := &homeassistant.FlowStep{
		StepID: "sensor",
		DataSchema: []homeassistant.FlowField{
			{Name: "state", Description: map[string]any{"suggested_value": "{{ 1 }}"}},
			{Name: "advanced_options", Schema: []homeassistant.FlowField{
				{Name: "availability", Description: map[string]any{"suggested_value": "{{ true }}"}},
			}},
		},
	}

	if err := applyTemplateOptionsToModel(&model, entry, step); err != nil {
		t.Fatalf("applyTemplateOptionsToModel() error = %v", err)
	}
	if model.ID.ValueString() != "entry-1" {
		t.Fatalf("id = %q", model.ID.ValueString())
	}
	if model.Name.ValueString() != "Average temperature" {
		t.Fatalf("name = %q", model.Name.ValueString())
	}
	if model.TemplateType.ValueString() != "sensor" {
		t.Fatalf("template_type = %q", model.TemplateType.ValueString())
	}
	if model.State.ValueString() != "{{ 1 }}" {
		t.Fatalf("state = %q", model.State.ValueString())
	}
	if model.Availability.ValueString() != "{{ true }}" {
		t.Fatalf("availability = %q", model.Availability.ValueString())
	}
}

func TestApplyTemplateOptionsToModelFanModes(t *testing.T) {
	t.Parallel()

	model := templateEntityModel{}
	entry := homeassistant.ConfigEntry{EntryID: "entry-1", Domain: "template", Title: "Air handling unit"}
	step := &homeassistant.FlowStep{
		StepID: "fan",
		DataSchema: []homeassistant.FlowField{
			{Name: "preset_mode", Description: map[string]any{"suggested_value": "{{ 'auto' }}"}},
			{Name: "preset_modes", Description: map[string]any{"suggested_value": []any{"auto", "manual", "boost"}}},
			{Name: "oscillating", Description: map[string]any{"suggested_value": "{{ false }}"}},
			{Name: "direction", Description: map[string]any{"suggested_value": "{{ 'forward' }}"}},
			{Name: "optimistic", Description: map[string]any{"suggested_value": true}},
			{Name: "set_preset_mode", Description: map[string]any{"suggested_value": map[string]any{"action": "script.set_fan_preset"}}},
			{Name: "set_oscillating", Description: map[string]any{"suggested_value": map[string]any{"action": "script.set_fan_oscillating"}}},
			{Name: "set_direction", Description: map[string]any{"suggested_value": map[string]any{"action": "script.set_fan_direction"}}},
		},
	}

	if err := applyTemplateOptionsToModel(&model, entry, step); err != nil {
		t.Fatalf("applyTemplateOptionsToModel() error = %v", err)
	}
	if model.PresetMode.ValueString() != "{{ 'auto' }}" {
		t.Fatalf("preset_mode = %q", model.PresetMode.ValueString())
	}
	values, ok := stringListValues(model.PresetModes)
	if !ok || len(values) != 3 || values[2] != "boost" {
		t.Fatalf("preset_modes = %#v", model.PresetModes)
	}
	if model.Oscillating.ValueString() != "{{ false }}" {
		t.Fatalf("oscillating = %q", model.Oscillating.ValueString())
	}
	if model.Direction.ValueString() != "{{ 'forward' }}" {
		t.Fatalf("direction = %q", model.Direction.ValueString())
	}
	if !model.Optimistic.ValueBool() {
		t.Fatalf("optimistic = %#v", model.Optimistic)
	}
	if model.SetPresetModeYAML.ValueString() != "action: script.set_fan_preset\n" {
		t.Fatalf("set_preset_mode_yaml = %q", model.SetPresetModeYAML.ValueString())
	}
	if model.SetOscillatingYAML.ValueString() != "action: script.set_fan_oscillating\n" {
		t.Fatalf("set_oscillating_yaml = %q", model.SetOscillatingYAML.ValueString())
	}
	if model.SetDirectionYAML.ValueString() != "action: script.set_fan_direction\n" {
		t.Fatalf("set_direction_yaml = %q", model.SetDirectionYAML.ValueString())
	}
}

func TestApplyTemplateOptionsKeepsSwitchStateAlias(t *testing.T) {
	t.Parallel()

	model := templateEntityModel{
		State: types.StringValue("{{ old }}"),
	}
	entry := homeassistant.ConfigEntry{EntryID: "entry-1", Domain: "template", Title: "Virtual switch"}
	step := &homeassistant.FlowStep{
		StepID: "switch",
		DataSchema: []homeassistant.FlowField{
			{Name: "value_template", Description: map[string]any{"suggested_value": "{{ is_state('input_boolean.virtual', 'on') }}"}},
		},
	}

	if err := applyTemplateOptionsToModel(&model, entry, step); err != nil {
		t.Fatalf("applyTemplateOptionsToModel() error = %v", err)
	}
	if model.State.ValueString() != "{{ is_state('input_boolean.virtual', 'on') }}" {
		t.Fatalf("state = %q", model.State.ValueString())
	}
	if !model.ValueTemplate.IsNull() {
		t.Fatalf("value_template = %#v, want null", model.ValueTemplate)
	}
}

func TestRenderTemplateEntityOptionsRejectsInvalidValueTemplate(t *testing.T) {
	t.Parallel()

	_, err := renderTemplateEntityOptions(templateEntityModel{
		TemplateType:  types.StringValue("sensor"),
		Name:          types.StringValue("Bad sensor"),
		ValueTemplate: types.StringValue("{{ 1 }}"),
	}, true)
	if err == nil {
		t.Fatalf("renderTemplateEntityOptions() error = nil, want error")
	}
}
