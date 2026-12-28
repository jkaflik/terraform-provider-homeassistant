package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func automationModelFromConfig(automationID string, config map[string]any) (automationModel, error) {
	if id, ok := stringFromAny(config["id"]); ok && id != "" {
		automationID = id
	}

	model := automationModel{
		ID:           types.StringValue(automationID),
		AutomationID: types.StringValue(automationID),
	}
	setStringFromAny(config, "alias", &model.Alias)
	setStringFromAny(config, "description", &model.Description)
	setStringFromAny(config, "mode", &model.Mode)
	if model.Mode.IsNull() {
		model.Mode = types.StringValue("single")
	}
	setIntFromAny(config, "max", &model.Max)
	setStringFromAny(config, "max_exceeded", &model.MaxExceeded)
	setBoolFromAny(config, "initial_state", &model.InitialState)
	setYAMLFromAny(config, "variables", &model.VariablesYAML)
	setYAMLFromAny(config, "trigger_variables", &model.TriggerVariablesYAML)
	setYAMLFromAny(config, "trace", &model.TraceYAML)

	if blueprint, ok := config["use_blueprint"].(map[string]any); ok {
		model.Blueprint = []automationBlueprintModel{automationBlueprintModelFromConfig(blueprint)}
	} else {
		triggers, err := automationTriggerModelsFromConfig(firstSet(config, "triggers", "trigger"))
		if err != nil {
			return model, err
		}
		model.Triggers = triggers

		conditions, err := automationConditionModelsFromConfig(firstSet(config, "conditions", "condition"))
		if err != nil {
			return model, err
		}
		model.Conditions = conditions

		actions, err := automationActionModelsFromConfig(firstSet(config, "actions", "action"))
		if err != nil {
			return model, err
		}
		model.Actions = actions
	}

	raw := withoutKeys(config, map[string]bool{
		"id": true, "alias": true, "description": true, "mode": true, "max": true,
		"max_exceeded": true, "initial_state": true, "variables": true,
		"trigger_variables": true, "trace": true, "use_blueprint": true,
		"triggers": true, "trigger": true, "conditions": true, "condition": true,
		"actions": true, "action": true,
	})
	if len(raw) > 0 {
		rawYAML, err := marshalYAMLString(raw)
		if err != nil {
			return model, err
		}
		model.RawYAML = types.StringValue(rawYAML)
	}

	return model, nil
}

func automationBlueprintModelFromConfig(config map[string]any) automationBlueprintModel {
	model := automationBlueprintModel{}
	setStringFromAny(config, "path", &model.Path)
	setYAMLFromAny(config, "input", &model.InputYAML)
	return model
}

func automationTriggerModelsFromConfig(value any) ([]automationTriggerModel, error) {
	items := listFromAny(value)
	models := make([]automationTriggerModel, 0, len(items))
	for i, item := range items {
		config, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("trigger[%d] is %T, expected object", i, item)
		}
		models = append(models, automationTriggerModelFromConfig(config))
	}
	return models, nil
}

func automationTriggerModelFromConfig(config map[string]any) automationTriggerModel {
	raw := newAutomationTriggerModel("raw")
	setYAMLValue(config, &raw.RawYAML)
	return typedOrRaw(config, typedTriggerModelFromConfig(config), raw, renderAutomationTrigger)
}

func newAutomationTriggerModel(typ string) automationTriggerModel {
	return automationTriggerModel{
		Type:           types.StringValue(typ),
		EntityIDs:      stringListNull(),
		Weekday:        stringListNull(),
		AllowedMethods: stringListNull(),
		UpdateType:     stringListNull(),
		Command:        stringListNull(),
	}
}

func typedTriggerModelFromConfig(config map[string]any) automationTriggerModel {
	typ, _ := stringFromAny(firstSet(config, "trigger", "platform"))
	model := newAutomationTriggerModel(typ)
	setStringFromAny(config, "alias", &model.Alias)
	setStringFromAny(config, "id", &model.ID)
	setBoolFromAny(config, "enabled", &model.Enabled)
	setEntityIDFromAny(config["entity_id"], &model.EntityID, &model.EntityIDs)
	setStringFromAny(config, "attribute", &model.Attribute)
	setStringFromAny(config, "from", &model.From)
	setStringFromAny(config, "to", &model.To)
	setNumericBoundFromAny(config, "above", &model.Above, &model.AboveEntityID)
	setNumericBoundFromAny(config, "below", &model.Below, &model.BelowEntityID)
	setStringFromAny(config, "value_template", &model.ValueTemplate)
	setStringFromAny(config, "event", &model.Event)
	setStringFromAny(config, "event_type", &model.EventType)
	setYAMLFromAny(config, "event_data", &model.EventDataYAML)
	setStringFromAny(config, "at", &model.At)
	setListFromAny(config, "weekday", &model.Weekday)
	setStringFromAny(config, "hours", &model.Hours)
	setStringFromAny(config, "minutes", &model.Minutes)
	setStringFromAny(config, "seconds", &model.Seconds)
	setStringFromAny(config, "offset", &model.Offset)
	setStringFromAny(config, "topic", &model.Topic)
	setStringFromAny(config, "payload", &model.Payload)
	setStringFromAny(config, "webhook_id", &model.WebhookID)
	setListFromAny(config, "allowed_methods", &model.AllowedMethods)
	setBoolFromAny(config, "local_only", &model.LocalOnly)
	setStringFromAny(config, "zone", &model.Zone)
	setStringFromAny(config, "tag_id", &model.TagID)
	setStringFromAny(config, "device_id", &model.DeviceID)
	setStringFromAny(config, "source", &model.Source)
	setStringFromAny(config, "notification_id", &model.NotificationID)
	setListFromAny(config, "update_type", &model.UpdateType)
	setListFromAny(config, "command", &model.Command)
	setYAMLFromAny(config, "variables", &model.VariablesYAML)
	model.ForDuration = durationModelFromAny(config["for"])

	raw := withoutKeys(config, map[string]bool{
		"trigger": true, "platform": true, "alias": true, "id": true, "enabled": true,
		"entity_id": true, "attribute": true, "from": true, "to": true, "above": true,
		"below": true, "value_template": true, "event": true, "event_type": true,
		"event_data": true, "at": true, "weekday": true, "hours": true, "minutes": true,
		"seconds": true, "offset": true, "topic": true, "payload": true,
		"webhook_id": true, "allowed_methods": true, "local_only": true, "zone": true,
		"tag_id": true, "device_id": true, "source": true, "notification_id": true,
		"update_type": true, "command": true, "variables": true, "for": true,
	})
	if len(raw) > 0 {
		setYAMLValue(raw, &model.RawYAML)
	}
	return model
}

func automationConditionModelsFromConfig(value any) ([]automationConditionModel, error) {
	items := listFromAny(value)
	models := make([]automationConditionModel, 0, len(items))
	for i, item := range items {
		config, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("condition[%d] is %T, expected object", i, item)
		}
		models = append(models, automationConditionModelFromConfig(config))
	}
	return models, nil
}

func automationConditionModelFromConfig(config map[string]any) automationConditionModel {
	raw := newAutomationConditionModel("raw")
	setYAMLValue(config, &raw.RawYAML)
	return typedOrRaw(config, typedConditionModelFromConfig(config), raw, renderAutomationCondition)
}

func newAutomationConditionModel(typ string) automationConditionModel {
	return automationConditionModel{
		Type:    types.StringValue(typ),
		States:  stringListNull(),
		Weekday: stringListNull(),
	}
}

func typedConditionModelFromConfig(config map[string]any) automationConditionModel {
	typ, _ := stringFromAny(config["condition"])
	model := newAutomationConditionModel(typ)
	setStringFromAny(config, "alias", &model.Alias)
	setBoolFromAny(config, "enabled", &model.Enabled)
	setStringFromAny(config, "entity_id", &model.EntityID)
	setStringFromAny(config, "device_id", &model.DeviceID)
	setStringFromAny(config, "attribute", &model.Attribute)
	if _, ok := config["state"].([]any); ok {
		setListFromAny(config, "state", &model.States)
	} else {
		setStringFromAny(config, "state", &model.State)
	}
	setStringFromAny(config, "match", &model.Match)
	setNumericBoundFromAny(config, "above", &model.Above, &model.AboveEntityID)
	setNumericBoundFromAny(config, "below", &model.Below, &model.BelowEntityID)
	setStringFromAny(config, "value_template", &model.ValueTemplate)
	setStringFromAny(config, "after", &model.After)
	setStringFromAny(config, "before", &model.Before)
	setStringFromAny(config, "after_offset", &model.AfterOffset)
	setStringFromAny(config, "before_offset", &model.BeforeOffset)
	setListFromAny(config, "weekday", &model.Weekday)
	setStringFromAny(config, "zone", &model.Zone)
	setStringFromAny(config, "id", &model.TriggerID)
	setYAMLFromAny(config, "conditions", &model.ConditionsYAML)
	model.ForDuration = durationModelFromAny(config["for"])

	raw := withoutKeys(config, map[string]bool{
		"condition": true, "alias": true, "enabled": true, "entity_id": true,
		"device_id": true, "attribute": true, "state": true, "match": true,
		"above": true, "below": true, "value_template": true, "after": true,
		"before": true, "after_offset": true, "before_offset": true,
		"weekday": true, "zone": true, "id": true, "conditions": true, "for": true,
	})
	if len(raw) > 0 {
		setYAMLValue(raw, &model.RawYAML)
	}
	return model
}

func automationActionModelsFromConfig(value any) ([]automationActionModel, error) {
	items := listFromAny(value)
	models := make([]automationActionModel, 0, len(items))
	for i, item := range items {
		config, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("action[%d] is %T, expected object", i, item)
		}
		models = append(models, automationActionModelFromConfig(config))
	}
	return models, nil
}

func automationActionModelFromConfig(config map[string]any) automationActionModel {
	raw := automationActionModel{Type: types.StringValue("raw")}
	setYAMLValue(config, &raw.RawYAML)
	return typedOrRaw(config, typedActionModelFromConfig(config), raw, renderAutomationAction)
}

func typedActionModelFromConfig(config map[string]any) automationActionModel {
	model := automationActionModel{}
	typ := automationActionType(config)
	model.Type = types.StringValue(typ)
	setStringFromAny(config, "alias", &model.Alias)
	setBoolFromAny(config, "enabled", &model.Enabled)
	setBoolFromAny(config, "continue_on_error", &model.ContinueOnError)
	setStringFromAny(config, "action", &model.Action)
	if model.Action.IsNull() {
		setStringFromAny(config, "service", &model.Action)
	}
	setYAMLFromAny(config, "data", &model.DataYAML)
	setStringFromAny(config, "event", &model.Event)
	setYAMLFromAny(config, "event_data", &model.EventDataYAML)
	setYAMLFromAny(config, "variables", &model.VariablesYAML)
	setStringFromAny(config, "scene", &model.Scene)
	setStringFromAny(config, "delay", &model.Delay)
	setStringFromAny(config, "wait_template", &model.WaitTemplate)
	setStringFromAny(config, "timeout", &model.Timeout)
	setBoolFromAny(config, "continue_on_timeout", &model.ContinueOnTimeout)
	setStringFromAny(config, "stop", &model.Stop)
	setBoolFromAny(config, "error", &model.Error)
	setYAMLFromAny(config, "wait_for_trigger", &model.TriggersYAML)
	setYAMLFromAny(config, "condition", &model.ConditionsYAML)
	setYAMLFromAny(config, "conditions", &model.ConditionsYAML)
	setYAMLFromAny(config, "sequence", &model.SequenceYAML)
	setYAMLFromAny(config, "choose", &model.ChooseYAML)
	setYAMLFromAny(config, "default", &model.DefaultYAML)
	setYAMLFromAny(config, "repeat", &model.RepeatYAML)
	setYAMLFromAny(config, "parallel", &model.ParallelYAML)
	setYAMLFromAny(config, "if", &model.ConditionsYAML)
	setYAMLFromAny(config, "then", &model.SequenceYAML)
	setYAMLFromAny(config, "else", &model.DefaultYAML)
	if target, ok := config["target"].(map[string]any); ok {
		model.Target = []automationTargetModel{automationTargetModelFromConfig(target)}
	}
	if typ == "condition" {
		conditionConfig := withoutKeys(config, map[string]bool{
			"alias": true, "enabled": true, "continue_on_error": true,
		})
		setYAMLValue(conditionConfig, &model.ConditionsYAML)
		return model
	}

	if typ == "raw" {
		setYAMLValue(config, &model.RawYAML)
		return model
	}

	raw := withoutKeys(config, map[string]bool{
		"alias": true, "enabled": true, "continue_on_error": true, "action": true,
		"service": true, "target": true, "data": true, "event": true,
		"event_data": true, "variables": true, "scene": true, "delay": true,
		"wait_template": true, "timeout": true, "continue_on_timeout": true,
		"stop": true, "error": true, "wait_for_trigger": true, "condition": true,
		"conditions": true, "sequence": true, "choose": true, "default": true,
		"repeat": true, "parallel": true, "if": true, "then": true, "else": true,
	})
	if len(raw) > 0 {
		setYAMLValue(raw, &model.RawYAML)
	}
	return model
}

// actionTypes lists the keys that identify an action. The order matters for
// actions with more than one of them.
var actionTypes = []struct{ key, typ string }{
	{"action", "call_service"}, {"service", "call_service"},
	{"condition", "condition"}, {"conditions", "condition"},
	{"if", "if"}, {"choose", "choose"}, {"repeat", "repeat"},
	{"parallel", "parallel"}, {"sequence", "sequence"},
	{"wait_template", "wait_template"}, {"wait_for_trigger", "wait_for_trigger"},
	{"delay", "delay"}, {"event", "event"}, {"scene", "scene"}, {"stop", "stop"},
	{"variables", "variables"},
}

func automationActionType(config map[string]any) string {
	for _, candidate := range actionTypes {
		if _, ok := config[candidate.key]; ok {
			return candidate.typ
		}
	}
	return "raw"
}

func automationTargetModelFromConfig(config map[string]any) automationTargetModel {
	model := automationTargetModel{
		AreaIDs:   stringListNull(),
		DeviceIDs: stringListNull(),
		EntityIDs: stringListNull(),
	}
	setListFromAny(config, "area_id", &model.AreaIDs)
	setListFromAny(config, "device_id", &model.DeviceIDs)
	setListFromAny(config, "entity_id", &model.EntityIDs)
	return model
}

func durationModelFromAny(value any) []automationDurationModel {
	if value == nil {
		return nil
	}
	model := automationDurationModel{}
	if text, ok := stringFromAny(value); ok {
		model.Value = types.StringValue(text)
		return []automationDurationModel{model}
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	setIntFromAny(object, "days", &model.Days)
	setIntFromAny(object, "hours", &model.Hours)
	setIntFromAny(object, "minutes", &model.Minutes)
	setIntFromAny(object, "seconds", &model.Seconds)
	setIntFromAny(object, "milliseconds", &model.Milliseconds)
	return []automationDurationModel{model}
}

func setStringFromAny(config map[string]any, key string, target *types.String) {
	if value, ok := stringFromAny(config[key]); ok {
		*target = types.StringValue(value)
	}
}

func setBoolFromAny(config map[string]any, key string, target *types.Bool) {
	if value, ok := config[key].(bool); ok {
		*target = types.BoolValue(value)
	}
}

func setIntFromAny(config map[string]any, key string, target *types.Int64) {
	switch value := config[key].(type) {
	case int:
		*target = types.Int64Value(int64(value))
	case int64:
		*target = types.Int64Value(value)
	case float64:
		if value == float64(int64(value)) {
			*target = types.Int64Value(int64(value))
		}
	}
}

func setNumericBoundFromAny(config map[string]any, key string, number *types.Float64, entityID *types.String) {
	switch value := config[key].(type) {
	case int:
		*number = types.Float64Value(float64(value))
	case int64:
		*number = types.Float64Value(float64(value))
	case float64:
		*number = types.Float64Value(value)
	case string:
		*entityID = types.StringValue(value)
	}
}

func setYAMLFromAny(config map[string]any, key string, target *types.String) {
	value, ok := config[key]
	if !ok {
		return
	}
	setYAMLValue(value, target)
}

func setYAMLValue(value any, target *types.String) {
	yamlValue, err := marshalYAMLString(value)
	if err == nil {
		*target = types.StringValue(yamlValue)
	}
}

func setListFromAny(config map[string]any, key string, target *types.List) {
	values := stringValuesFromAny(config[key])
	if len(values) > 0 {
		*target = stringList(values...)
	}
}

func setEntityIDFromAny(value any, entityID *types.String, entityIDs *types.List) {
	if text, ok := value.(string); ok {
		*entityID = types.StringValue(text)
		return
	}
	values := stringValuesFromAny(value)
	if len(values) > 0 {
		*entityIDs = stringList(values...)
	}
}

func stringFromAny(value any) (string, bool) {
	switch typed := value.(type) {
	case string:
		return typed, true
	case int:
		return fmt.Sprintf("%d", typed), true
	case int64:
		return fmt.Sprintf("%d", typed), true
	case float64:
		if typed == float64(int64(typed)) {
			return fmt.Sprintf("%d", int64(typed)), true
		}
		return fmt.Sprintf("%g", typed), true
	default:
		return "", false
	}
}

func stringValuesFromAny(value any) []string {
	if value == nil {
		return nil
	}
	if text, ok := value.(string); ok {
		return []string{text}
	}
	items := listFromAny(value)
	values := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := stringFromAny(item); ok {
			values = append(values, text)
		}
	}
	return values
}

func listFromAny(value any) []any {
	switch typed := value.(type) {
	case nil:
		return nil
	case []any:
		return typed
	case []string:
		items := make([]any, 0, len(typed))
		for _, item := range typed {
			items = append(items, item)
		}
		return items
	default:
		return []any{typed}
	}
}

func firstSet(config map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := config[key]; ok {
			return value
		}
	}
	return nil
}

func withoutKeys(config map[string]any, known map[string]bool) map[string]any {
	raw := map[string]any{}
	for key, value := range config {
		if !known[key] {
			raw[key] = value
		}
	}
	return raw
}
