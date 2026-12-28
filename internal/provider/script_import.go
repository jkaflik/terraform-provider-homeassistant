package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func scriptModelFromConfig(scriptID string, config map[string]any) (scriptModel, error) {
	if id, ok := stringFromAny(config["id"]); ok && id != "" {
		scriptID = id
	}

	model := scriptModel{
		ID:       types.StringValue(scriptID),
		ScriptID: types.StringValue(scriptID),
	}
	setStringFromAny(config, "alias", &model.Alias)
	setStringFromAny(config, "description", &model.Description)
	setStringFromAny(config, "icon", &model.Icon)
	setStringFromAny(config, "mode", &model.Mode)
	if model.Mode.IsNull() {
		model.Mode = types.StringValue("single")
	}
	setIntFromAny(config, "max", &model.Max)
	setStringFromAny(config, "max_exceeded", &model.MaxExceeded)
	setYAMLFromAny(config, "variables", &model.VariablesYAML)
	setYAMLFromAny(config, "fields", &model.FieldsYAML)

	sequence, err := automationActionModelsFromConfig(firstSet(config, "sequence", "actions", "action"))
	if err != nil {
		return model, err
	}
	model.Sequence = sequence

	raw := withoutKeys(config, map[string]bool{
		"id": true, "alias": true, "description": true, "icon": true, "mode": true,
		"max": true, "max_exceeded": true, "variables": true, "fields": true,
		"sequence": true, "actions": true, "action": true,
	})
	if len(raw) > 0 {
		rawYAML, err := marshalYAMLString(raw)
		if err != nil {
			return model, fmt.Errorf("raw_yaml: %w", err)
		}
		model.RawYAML = types.StringValue(rawYAML)
	}

	return model, nil
}
