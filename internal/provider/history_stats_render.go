package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

type historyStatsModel struct {
	ID               types.String                `tfsdk:"id"`
	EntityID         types.String                `tfsdk:"entity_id"`
	Name             types.String                `tfsdk:"name"`
	SourceEntityID   types.String                `tfsdk:"source_entity_id"`
	States           types.List                  `tfsdk:"states"`
	Type             types.String                `tfsdk:"type"`
	Start            types.String                `tfsdk:"start"`
	End              types.String                `tfsdk:"end"`
	Duration         []historyStatsDurationModel `tfsdk:"duration"`
	StateClass       types.String                `tfsdk:"state_class"`
	MinStateDuration []historyStatsDurationModel `tfsdk:"min_state_duration"`
}

type historyStatsDurationModel struct {
	Days         types.Int64 `tfsdk:"days"`
	Hours        types.Int64 `tfsdk:"hours"`
	Minutes      types.Int64 `tfsdk:"minutes"`
	Seconds      types.Int64 `tfsdk:"seconds"`
	Milliseconds types.Int64 `tfsdk:"milliseconds"`
}

func renderHistoryStatsSetup(model historyStatsModel) map[string]any {
	return map[string]any{
		"name":      model.Name.ValueString(),
		"entity_id": model.SourceEntityID.ValueString(),
		"type":      model.Type.ValueString(),
	}
}

func renderHistoryStatsState(model historyStatsModel) map[string]any {
	states, _ := stringListValues(model.States)
	return map[string]any{"state": states}
}

func renderHistoryStatsOptions(model historyStatsModel) map[string]any {
	options := map[string]any{}
	addString(options, "start", model.Start)
	addString(options, "end", model.End)
	if len(model.Duration) == 1 {
		options["duration"] = renderHistoryStatsDuration(model.Duration[0])
	}
	addString(options, "state_class", model.StateClass)
	if len(model.MinStateDuration) == 1 {
		options["advanced_settings"] = map[string]any{
			"min_state_duration": renderHistoryStatsDuration(model.MinStateDuration[0]),
		}
	}
	return options
}

func renderHistoryStatsDuration(model historyStatsDurationModel) map[string]any {
	result := map[string]any{}
	addInt(result, "days", model.Days)
	addInt(result, "hours", model.Hours)
	addInt(result, "minutes", model.Minutes)
	addInt(result, "seconds", model.Seconds)
	addInt(result, "milliseconds", model.Milliseconds)
	return result
}

func validateHistoryStatsModel(model historyStatsModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	periodFields := 0
	if stringIsSet(model.Start) {
		periodFields++
	}
	if stringIsSet(model.End) {
		periodFields++
	}
	if len(model.Duration) == 1 {
		periodFields++
	}
	if periodFields != 2 {
		diagnostics.AddAttributeError(path.Root("duration"), "Invalid History Stats Period", "Set exactly two of start, end, and duration.")
	}
	if len(model.Duration) == 1 && len(renderHistoryStatsDuration(model.Duration[0])) == 0 {
		diagnostics.AddAttributeError(path.Root("duration"), "Empty Duration", "Set at least one duration field.")
	}
	if len(model.MinStateDuration) == 1 && len(renderHistoryStatsDuration(model.MinStateDuration[0])) == 0 {
		diagnostics.AddAttributeError(path.Root("min_state_duration"), "Empty Minimum State Duration", "Set at least one duration field.")
	}
	if model.Type.ValueString() == "ratio" && model.StateClass.ValueString() == "total_increasing" {
		diagnostics.AddAttributeError(path.Root("state_class"), "Invalid State Class", "Ratio history statistics only support the measurement state class.")
	}
	return diagnostics
}

func applyHistoryStatsOptionsToModel(model *historyStatsModel, entry homeassistant.ConfigEntry, step *homeassistant.FlowStep) error {
	options, _ := templateOptionsFromFlowStep(step)
	model.ID = types.StringValue(entry.EntryID)
	model.Name = types.StringValue(entry.Title)
	setStringFromAny(options, "entity_id", &model.SourceEntityID)
	setListFromAny(options, "state", &model.States)
	setStringFromAny(options, "type", &model.Type)
	setStringFromAny(options, "start", &model.Start)
	setStringFromAny(options, "end", &model.End)
	model.Duration = historyStatsDurationFromAny(options["duration"])
	setStringFromAny(options, "state_class", &model.StateClass)
	model.MinStateDuration = nil
	if advanced, ok := options["advanced_settings"].(map[string]any); ok {
		model.MinStateDuration = historyStatsDurationFromAny(advanced["min_state_duration"])
	}
	if model.SourceEntityID.IsNull() || model.Type.IsNull() || model.States.IsNull() {
		return fmt.Errorf("options flow did not expose the source entity, type, and states")
	}
	return nil
}

func historyStatsDurationFromAny(value any) []historyStatsDurationModel {
	object, ok := value.(map[string]any)
	if !ok || len(object) == 0 {
		return nil
	}
	model := historyStatsDurationModel{}
	setIntFromAny(object, "days", &model.Days)
	setIntFromAny(object, "hours", &model.Hours)
	setIntFromAny(object, "minutes", &model.Minutes)
	setIntFromAny(object, "seconds", &model.Seconds)
	setIntFromAny(object, "milliseconds", &model.Milliseconds)
	return []historyStatsDurationModel{model}
}
