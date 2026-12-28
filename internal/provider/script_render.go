package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

type scriptModel struct {
	ID            types.String            `tfsdk:"id"`
	ScriptID      types.String            `tfsdk:"script_id"`
	Alias         types.String            `tfsdk:"alias"`
	Description   types.String            `tfsdk:"description"`
	Icon          types.String            `tfsdk:"icon"`
	Mode          types.String            `tfsdk:"mode"`
	Max           types.Int64             `tfsdk:"max"`
	MaxExceeded   types.String            `tfsdk:"max_exceeded"`
	VariablesYAML types.String            `tfsdk:"variables_yaml"`
	FieldsYAML    types.String            `tfsdk:"fields_yaml"`
	RawYAML       types.String            `tfsdk:"raw_yaml"`
	Sequence      []automationActionModel `tfsdk:"sequence"`
}

func renderScriptConfig(model scriptModel) (map[string]any, error) {
	config := map[string]any{}
	if stringIsSet(model.RawYAML) {
		raw, err := parseYAMLObject(model.RawYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_yaml: %w", err)
		}
		mergeMap(config, raw)
	}

	addString(config, "alias", model.Alias)
	addString(config, "description", model.Description)
	addString(config, "icon", model.Icon)
	addString(config, "mode", model.Mode)
	addInt(config, "max", model.Max)
	addString(config, "max_exceeded", model.MaxExceeded)
	if err := addYAMLObject(config, "variables", model.VariablesYAML); err != nil {
		return nil, err
	}
	if err := addYAMLObject(config, "fields", model.FieldsYAML); err != nil {
		return nil, err
	}

	sequence := make([]any, 0, len(model.Sequence))
	for i, action := range model.Sequence {
		rendered, err := renderAutomationAction(action)
		if err != nil {
			return nil, fmt.Errorf("sequence[%d]: %w", i, err)
		}
		sequence = append(sequence, rendered)
	}
	if len(sequence) > 0 {
		config["sequence"] = sequence
	}

	return config, nil
}
