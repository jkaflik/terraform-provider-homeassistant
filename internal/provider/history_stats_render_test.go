package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

func TestRenderHistoryStatsFlow(t *testing.T) {
	t.Parallel()
	model := historyStatsModel{
		Name:           types.StringValue("Lawn east 24h"),
		SourceEntityID: types.StringValue("switch.lawn_east"),
		States:         stringList("on"),
		Type:           types.StringValue("time"),
		End:            types.StringValue("{{ now() }}"),
		Duration: []historyStatsDurationModel{{
			Hours: types.Int64Value(24),
		}},
	}
	setup := renderHistoryStatsSetup(model)
	if setup["entity_id"] != "switch.lawn_east" || setup["type"] != "time" {
		t.Fatalf("setup = %#v", setup)
	}
	state := renderHistoryStatsState(model)
	states := state["state"].([]string)
	if len(states) != 1 || states[0] != "on" {
		t.Fatalf("state = %#v", state)
	}
	options := renderHistoryStatsOptions(model)
	if options["end"] != "{{ now() }}" || options["duration"].(map[string]any)["hours"] != int64(24) {
		t.Fatalf("options = %#v", options)
	}
	if diagnostics := validateHistoryStatsModel(model); diagnostics.HasError() {
		t.Fatalf("validateHistoryStatsModel() = %#v", diagnostics)
	}
}

func TestValidateHistoryStatsPeriod(t *testing.T) {
	t.Parallel()
	model := historyStatsModel{
		Type:   types.StringValue("time"),
		Start:  types.StringValue("{{ today_at() }}"),
		States: stringList("on"),
	}
	if diagnostics := validateHistoryStatsModel(model); !diagnostics.HasError() {
		t.Fatal("expected period validation error")
	}
}

func TestApplyHistoryStatsOptionsToModel(t *testing.T) {
	t.Parallel()
	model := historyStatsModel{}
	entry := homeassistant.ConfigEntry{EntryID: "entry-1", Domain: "history_stats", Title: "Lawn east 48h"}
	step := &homeassistant.FlowStep{DataSchema: []homeassistant.FlowField{
		{Name: "entity_id", Description: map[string]any{"suggested_value": "switch.lawn_east"}},
		{Name: "state", Description: map[string]any{"suggested_value": []any{"on"}}},
		{Name: "type", Description: map[string]any{"suggested_value": "time"}},
		{Name: "end", Description: map[string]any{"suggested_value": "{{ now() }}"}},
		{Name: "duration", Description: map[string]any{"suggested_value": map[string]any{"hours": float64(48)}}},
		{Name: "advanced_settings", Schema: []homeassistant.FlowField{
			{Name: "min_state_duration", Description: map[string]any{"suggested_value": map[string]any{"seconds": float64(5)}}},
		}},
	}}
	if err := applyHistoryStatsOptionsToModel(&model, entry, step); err != nil {
		t.Fatalf("applyHistoryStatsOptionsToModel() error = %v", err)
	}
	if model.Name.ValueString() != "Lawn east 48h" || model.SourceEntityID.ValueString() != "switch.lawn_east" {
		t.Fatalf("model = %#v", model)
	}
	if len(model.Duration) != 1 || model.Duration[0].Hours.ValueInt64() != 48 {
		t.Fatalf("duration = %#v", model.Duration)
	}
	if len(model.MinStateDuration) != 1 || model.MinStateDuration[0].Seconds.ValueInt64() != 5 {
		t.Fatalf("min_state_duration = %#v", model.MinStateDuration)
	}
}
