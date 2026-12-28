package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestStorageHelperInitialIsCreateOnly(t *testing.T) {
	t.Parallel()

	definition := inputBooleanDefinition()
	plan := &inputBooleanModel{
		Name:    types.StringValue("Guest mode"),
		Initial: types.BoolNull(),
	}
	config := &inputBooleanModel{
		Name:    types.StringValue("Guest mode"),
		Initial: types.BoolValue(true),
	}

	createPayload, err := definition.renderCreate(plan, config)
	if err != nil {
		t.Fatalf("render create payload error = %v", err)
	}
	if createPayload["initial"] != true {
		t.Fatalf("create initial = %#v", createPayload["initial"])
	}

	updatePayload, err := definition.renderUpdate(config)
	if err != nil {
		t.Fatalf("render update payload error = %v", err)
	}
	if _, ok := updatePayload["initial"]; ok {
		t.Fatalf("update payload contains initial: %#v", updatePayload)
	}
}

func TestStorageHelperInitialIsWriteOnly(t *testing.T) {
	t.Parallel()

	tests := map[string]storageHelperDefinition{
		"input_boolean":  inputBooleanDefinition(),
		"input_number":   inputNumberDefinition(),
		"input_datetime": inputDatetimeDefinition(),
		"input_text":     inputTextDefinition(),
		"input_select":   inputSelectDefinition(),
		"counter":        counterDefinition(),
	}

	for name, definition := range tests {
		t.Run(name, func(t *testing.T) {
			attribute := definition.schema().Attributes["initial"]
			if !attribute.IsOptional() {
				t.Fatal("initial is not optional")
			}
			if !attribute.IsWriteOnly() {
				t.Fatal("initial is not write-only")
			}
			if attribute.IsComputed() {
				t.Fatal("initial is computed")
			}
			if definition.priorSchema().Attributes["initial"].IsWriteOnly() {
				t.Fatal("prior initial is write-only")
			}
		})
	}
}

func TestClearStorageHelperInitial(t *testing.T) {
	t.Parallel()

	model := &inputBooleanModel{Initial: types.BoolValue(true)}
	clearStorageHelperInitial(model)
	if !model.Initial.IsNull() {
		t.Fatalf("initial = %#v, want null", model.Initial)
	}
}

func TestRenderInputNumberHelper(t *testing.T) {
	t.Parallel()

	model := &inputNumberModel{
		Name:              types.StringValue("Target temperature"),
		Icon:              types.StringValue("mdi:thermometer"),
		Initial:           types.Float64Value(20),
		Min:               types.Float64Value(16),
		Max:               types.Float64Value(24),
		Step:              types.Float64Value(0.5),
		Mode:              types.StringValue("slider"),
		UnitOfMeasurement: types.StringValue("C"),
	}

	payload, err := inputNumberDefinition().render(model)
	if err != nil {
		t.Fatalf("render input_number error = %v", err)
	}
	if payload["name"] != "Target temperature" {
		t.Fatalf("name = %#v", payload["name"])
	}
	if payload["initial"] != 20.0 {
		t.Fatalf("initial = %#v", payload["initial"])
	}
	if payload["min"] != 16.0 || payload["max"] != 24.0 || payload["step"] != 0.5 {
		t.Fatalf("numeric payload = %#v", payload)
	}
	if payload["mode"] != "slider" {
		t.Fatalf("mode = %#v", payload["mode"])
	}
}

func TestApplyInputSelectHelper(t *testing.T) {
	t.Parallel()

	model := &inputSelectModel{}
	item := map[string]any{
		"id":      "mode",
		"name":    "Mode",
		"initial": "auto",
		"options": []any{"auto", "manual"},
	}

	if err := inputSelectDefinition().apply(model, item); err != nil {
		t.Fatalf("apply input_select error = %v", err)
	}
	if model.ID.ValueString() != "mode" {
		t.Fatalf("id = %q", model.ID.ValueString())
	}
	if model.EntityID.ValueString() != "input_select.mode" {
		t.Fatalf("entity_id = %q", model.EntityID.ValueString())
	}
	if !model.Initial.IsNull() {
		t.Fatalf("initial = %#v, want null", model.Initial)
	}
	options, ok := stringListValues(model.Options)
	if !ok || len(options) != 2 || options[1] != "manual" {
		t.Fatalf("options = %#v", options)
	}
}

func TestRenderScheduleHelper(t *testing.T) {
	t.Parallel()

	model := &scheduleModel{
		Name: types.StringValue("Work hours"),
		Monday: []scheduleBlockModel{
			{
				From: types.StringValue("08:00"),
				To:   types.StringValue("16:00"),
				DataYAML: types.StringValue(`
mode: work
priority: 1
`),
			},
		},
	}

	payload, err := scheduleDefinition().render(model)
	if err != nil {
		t.Fatalf("render schedule error = %v", err)
	}
	monday := payload["monday"].([]any)
	if len(monday) != 1 {
		t.Fatalf("monday = %#v", monday)
	}
	block := monday[0].(map[string]any)
	if block["from"] != "08:00" || block["to"] != "16:00" {
		t.Fatalf("block = %#v", block)
	}
	data := block["data"].(map[string]any)
	if data["mode"] != "work" || data["priority"] != 1 {
		t.Fatalf("data = %#v", data)
	}
}

func TestApplyScheduleHelper(t *testing.T) {
	t.Parallel()

	model := &scheduleModel{}
	item := map[string]any{
		"id":   "work_hours",
		"name": "Work hours",
		"monday": []any{map[string]any{
			"from": "08:00:00",
			"to":   "16:00:00",
			"data": map[string]any{"mode": "work"},
		}},
	}

	if err := scheduleDefinition().apply(model, item); err != nil {
		t.Fatalf("apply schedule error = %v", err)
	}
	if model.EntityID.ValueString() != "schedule.work_hours" {
		t.Fatalf("entity_id = %q", model.EntityID.ValueString())
	}
	if len(model.Monday) != 1 || model.Monday[0].From.ValueString() != "08:00:00" {
		t.Fatalf("monday = %#v", model.Monday)
	}
	if !stringIsSet(model.Monday[0].DataYAML) {
		t.Fatalf("data_yaml was not set")
	}
}
