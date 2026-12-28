package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type automationModel struct {
	ID                   types.String               `tfsdk:"id"`
	AutomationID         types.String               `tfsdk:"automation_id"`
	Alias                types.String               `tfsdk:"alias"`
	Description          types.String               `tfsdk:"description"`
	Mode                 types.String               `tfsdk:"mode"`
	Max                  types.Int64                `tfsdk:"max"`
	MaxExceeded          types.String               `tfsdk:"max_exceeded"`
	InitialState         types.Bool                 `tfsdk:"initial_state"`
	VariablesYAML        types.String               `tfsdk:"variables_yaml"`
	TriggerVariablesYAML types.String               `tfsdk:"trigger_variables_yaml"`
	TraceYAML            types.String               `tfsdk:"trace_yaml"`
	RawYAML              types.String               `tfsdk:"raw_yaml"`
	Blueprint            []automationBlueprintModel `tfsdk:"blueprint"`
	Triggers             []automationTriggerModel   `tfsdk:"trigger"`
	Conditions           []automationConditionModel `tfsdk:"condition"`
	Actions              []automationActionModel    `tfsdk:"action"`
}

type automationBlueprintModel struct {
	Path      types.String `tfsdk:"path"`
	InputYAML types.String `tfsdk:"input_yaml"`
}

type automationDurationModel struct {
	Value        types.String `tfsdk:"value"`
	Days         types.Int64  `tfsdk:"days"`
	Hours        types.Int64  `tfsdk:"hours"`
	Minutes      types.Int64  `tfsdk:"minutes"`
	Seconds      types.Int64  `tfsdk:"seconds"`
	Milliseconds types.Int64  `tfsdk:"milliseconds"`
}

type automationTargetModel struct {
	AreaIDs   types.List `tfsdk:"area_ids"`
	DeviceIDs types.List `tfsdk:"device_ids"`
	EntityIDs types.List `tfsdk:"entity_ids"`
}

type automationTriggerModel struct {
	Type           types.String              `tfsdk:"type"`
	Alias          types.String              `tfsdk:"alias"`
	ID             types.String              `tfsdk:"id"`
	Enabled        types.Bool                `tfsdk:"enabled"`
	EntityID       types.String              `tfsdk:"entity_id"`
	EntityIDs      types.List                `tfsdk:"entity_ids"`
	Attribute      types.String              `tfsdk:"attribute"`
	From           types.String              `tfsdk:"from"`
	To             types.String              `tfsdk:"to"`
	Above          types.Float64             `tfsdk:"above"`
	AboveEntityID  types.String              `tfsdk:"above_entity_id"`
	Below          types.Float64             `tfsdk:"below"`
	BelowEntityID  types.String              `tfsdk:"below_entity_id"`
	ValueTemplate  types.String              `tfsdk:"value_template"`
	Event          types.String              `tfsdk:"event"`
	EventType      types.String              `tfsdk:"event_type"`
	EventDataYAML  types.String              `tfsdk:"event_data_yaml"`
	At             types.String              `tfsdk:"at"`
	Weekday        types.List                `tfsdk:"weekday"`
	Hours          types.String              `tfsdk:"hours"`
	Minutes        types.String              `tfsdk:"minutes"`
	Seconds        types.String              `tfsdk:"seconds"`
	Offset         types.String              `tfsdk:"offset"`
	Topic          types.String              `tfsdk:"topic"`
	Payload        types.String              `tfsdk:"payload"`
	WebhookID      types.String              `tfsdk:"webhook_id"`
	AllowedMethods types.List                `tfsdk:"allowed_methods"`
	LocalOnly      types.Bool                `tfsdk:"local_only"`
	Zone           types.String              `tfsdk:"zone"`
	TagID          types.String              `tfsdk:"tag_id"`
	DeviceID       types.String              `tfsdk:"device_id"`
	Source         types.String              `tfsdk:"source"`
	NotificationID types.String              `tfsdk:"notification_id"`
	UpdateType     types.List                `tfsdk:"update_type"`
	Command        types.List                `tfsdk:"command"`
	VariablesYAML  types.String              `tfsdk:"variables_yaml"`
	RawYAML        types.String              `tfsdk:"raw_yaml"`
	ForDuration    []automationDurationModel `tfsdk:"for_duration"`
}

type automationConditionModel struct {
	Type           types.String              `tfsdk:"type"`
	Alias          types.String              `tfsdk:"alias"`
	Enabled        types.Bool                `tfsdk:"enabled"`
	EntityID       types.String              `tfsdk:"entity_id"`
	Attribute      types.String              `tfsdk:"attribute"`
	State          types.String              `tfsdk:"state"`
	States         types.List                `tfsdk:"states"`
	Match          types.String              `tfsdk:"match"`
	Above          types.Float64             `tfsdk:"above"`
	AboveEntityID  types.String              `tfsdk:"above_entity_id"`
	Below          types.Float64             `tfsdk:"below"`
	BelowEntityID  types.String              `tfsdk:"below_entity_id"`
	ValueTemplate  types.String              `tfsdk:"value_template"`
	After          types.String              `tfsdk:"after"`
	Before         types.String              `tfsdk:"before"`
	AfterOffset    types.String              `tfsdk:"after_offset"`
	BeforeOffset   types.String              `tfsdk:"before_offset"`
	Weekday        types.List                `tfsdk:"weekday"`
	Zone           types.String              `tfsdk:"zone"`
	DeviceID       types.String              `tfsdk:"device_id"`
	TriggerID      types.String              `tfsdk:"trigger_id"`
	ConditionsYAML types.String              `tfsdk:"conditions_yaml"`
	RawYAML        types.String              `tfsdk:"raw_yaml"`
	ForDuration    []automationDurationModel `tfsdk:"for_duration"`
}

type automationActionModel struct {
	Type              types.String            `tfsdk:"type"`
	Alias             types.String            `tfsdk:"alias"`
	Enabled           types.Bool              `tfsdk:"enabled"`
	ContinueOnError   types.Bool              `tfsdk:"continue_on_error"`
	Action            types.String            `tfsdk:"action"`
	DataYAML          types.String            `tfsdk:"data_yaml"`
	Event             types.String            `tfsdk:"event"`
	EventDataYAML     types.String            `tfsdk:"event_data_yaml"`
	VariablesYAML     types.String            `tfsdk:"variables_yaml"`
	Scene             types.String            `tfsdk:"scene"`
	Delay             types.String            `tfsdk:"delay"`
	WaitTemplate      types.String            `tfsdk:"wait_template"`
	Timeout           types.String            `tfsdk:"timeout"`
	ContinueOnTimeout types.Bool              `tfsdk:"continue_on_timeout"`
	Stop              types.String            `tfsdk:"stop"`
	Error             types.Bool              `tfsdk:"error"`
	TriggersYAML      types.String            `tfsdk:"triggers_yaml"`
	ConditionsYAML    types.String            `tfsdk:"conditions_yaml"`
	SequenceYAML      types.String            `tfsdk:"sequence_yaml"`
	ChooseYAML        types.String            `tfsdk:"choose_yaml"`
	DefaultYAML       types.String            `tfsdk:"default_yaml"`
	RepeatYAML        types.String            `tfsdk:"repeat_yaml"`
	ParallelYAML      types.String            `tfsdk:"parallel_yaml"`
	RawYAML           types.String            `tfsdk:"raw_yaml"`
	Target            []automationTargetModel `tfsdk:"target"`
}

func renderAutomationConfig(model automationModel) (map[string]any, error) {
	config := map[string]any{}
	if stringIsSet(model.RawYAML) {
		raw, err := parseYAMLObject(model.RawYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_yaml: %w", err)
		}
		mergeMap(config, raw)
	}

	automationID := model.AutomationID.ValueString()
	if rawID, ok := config["id"].(string); ok && rawID != "" && rawID != automationID {
		return nil, fmt.Errorf("raw_yaml id %q conflicts with automation_id %q", rawID, automationID)
	}
	config["id"] = automationID
	addString(config, "alias", model.Alias)
	addString(config, "description", model.Description)
	addString(config, "mode", model.Mode)
	addInt(config, "max", model.Max)
	addString(config, "max_exceeded", model.MaxExceeded)
	addBool(config, "initial_state", model.InitialState)
	if err := addYAMLObject(config, "variables", model.VariablesYAML); err != nil {
		return nil, err
	}
	if err := addYAMLObject(config, "trigger_variables", model.TriggerVariablesYAML); err != nil {
		return nil, err
	}
	if err := addYAMLObject(config, "trace", model.TraceYAML); err != nil {
		return nil, err
	}

	if len(model.Blueprint) > 0 {
		blueprint, err := renderAutomationBlueprint(model.Blueprint[0])
		if err != nil {
			return nil, err
		}
		config["use_blueprint"] = blueprint
		return config, nil
	}

	triggers := make([]any, 0, len(model.Triggers))
	for i, trigger := range model.Triggers {
		rendered, err := renderAutomationTrigger(trigger)
		if err != nil {
			return nil, fmt.Errorf("trigger[%d]: %w", i, err)
		}
		triggers = append(triggers, rendered)
	}
	if len(triggers) > 0 {
		config["triggers"] = triggers
	}

	conditions := make([]any, 0, len(model.Conditions))
	for i, condition := range model.Conditions {
		rendered, err := renderAutomationCondition(condition)
		if err != nil {
			return nil, fmt.Errorf("condition[%d]: %w", i, err)
		}
		conditions = append(conditions, rendered)
	}
	if len(conditions) > 0 {
		config["conditions"] = conditions
	}

	actions := make([]any, 0, len(model.Actions))
	for i, action := range model.Actions {
		rendered, err := renderAutomationAction(action)
		if err != nil {
			return nil, fmt.Errorf("action[%d]: %w", i, err)
		}
		actions = append(actions, rendered)
	}
	if len(actions) > 0 {
		config["actions"] = actions
	}

	return config, nil
}

func renderAutomationBlueprint(model automationBlueprintModel) (map[string]any, error) {
	blueprint := map[string]any{"path": model.Path.ValueString()}
	if err := addYAMLObject(blueprint, "input", model.InputYAML); err != nil {
		return nil, fmt.Errorf("blueprint input_yaml: %w", err)
	}
	return blueprint, nil
}

func renderAutomationTrigger(model automationTriggerModel) (map[string]any, error) {
	trigger := map[string]any{}
	if stringIsSet(model.RawYAML) {
		raw, err := parseYAMLObject(model.RawYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_yaml: %w", err)
		}
		mergeMap(trigger, raw)
	}

	typ := model.Type.ValueString()
	if typ == "raw" {
		return trigger, nil
	}
	trigger["trigger"] = typ
	addString(trigger, "alias", model.Alias)
	addString(trigger, "id", model.ID)
	addBool(trigger, "enabled", model.Enabled)
	if err := addYAMLObject(trigger, "variables", model.VariablesYAML); err != nil {
		return nil, err
	}

	entityID, ok, err := renderEntityID(model.EntityID, model.EntityIDs)
	if err != nil {
		return nil, err
	}

	switch typ {
	case "state":
		if ok {
			trigger["entity_id"] = entityID
		}
		addString(trigger, "attribute", model.Attribute)
		addString(trigger, "from", model.From)
		addString(trigger, "to", model.To)
		if err := addDuration(trigger, "for", model.ForDuration); err != nil {
			return nil, err
		}
	case "numeric_state":
		if ok {
			trigger["entity_id"] = entityID
		}
		addString(trigger, "attribute", model.Attribute)
		if err := addNumericBound(trigger, "above", model.Above, model.AboveEntityID); err != nil {
			return nil, err
		}
		if err := addNumericBound(trigger, "below", model.Below, model.BelowEntityID); err != nil {
			return nil, err
		}
		addString(trigger, "value_template", model.ValueTemplate)
		if err := addDuration(trigger, "for", model.ForDuration); err != nil {
			return nil, err
		}
	case "event":
		addString(trigger, "event_type", model.EventType)
		if err := addYAMLObject(trigger, "event_data", model.EventDataYAML); err != nil {
			return nil, err
		}
	case "time":
		addString(trigger, "at", model.At)
		addStringList(trigger, "weekday", model.Weekday)
	case "time_pattern":
		addString(trigger, "hours", model.Hours)
		addString(trigger, "minutes", model.Minutes)
		addString(trigger, "seconds", model.Seconds)
	case "sun":
		addString(trigger, "event", model.Event)
		addString(trigger, "offset", model.Offset)
	case "homeassistant":
		addString(trigger, "event", model.Event)
	case "mqtt":
		addString(trigger, "topic", model.Topic)
		addString(trigger, "payload", model.Payload)
		addString(trigger, "value_template", model.ValueTemplate)
	case "webhook":
		addString(trigger, "webhook_id", model.WebhookID)
		addStringList(trigger, "allowed_methods", model.AllowedMethods)
		addBool(trigger, "local_only", model.LocalOnly)
	case "zone":
		if ok {
			trigger["entity_id"] = entityID
		}
		addString(trigger, "zone", model.Zone)
		addString(trigger, "event", model.Event)
	case "tag":
		addString(trigger, "tag_id", model.TagID)
		addString(trigger, "device_id", model.DeviceID)
	case "template":
		addString(trigger, "value_template", model.ValueTemplate)
		if err := addDuration(trigger, "for", model.ForDuration); err != nil {
			return nil, err
		}
	case "persistent_notification":
		addString(trigger, "notification_id", model.NotificationID)
		addStringList(trigger, "update_type", model.UpdateType)
	case "calendar":
		if ok {
			trigger["entity_id"] = entityID
		}
		addString(trigger, "event", model.Event)
		addString(trigger, "offset", model.Offset)
	case "conversation":
		addStringList(trigger, "command", model.Command)
	case "geo_location":
		addString(trigger, "source", model.Source)
		addString(trigger, "zone", model.Zone)
		addString(trigger, "event", model.Event)
	case "device":
		if ok {
			trigger["entity_id"] = entityID
		}
		addString(trigger, "device_id", model.DeviceID)
	}

	return trigger, nil
}

func renderAutomationCondition(model automationConditionModel) (map[string]any, error) {
	condition := map[string]any{}
	if stringIsSet(model.RawYAML) {
		raw, err := parseYAMLObject(model.RawYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_yaml: %w", err)
		}
		mergeMap(condition, raw)
	}

	typ := model.Type.ValueString()
	if typ == "raw" {
		return condition, nil
	}
	condition["condition"] = typ
	addString(condition, "alias", model.Alias)
	addBool(condition, "enabled", model.Enabled)

	switch typ {
	case "state":
		addString(condition, "entity_id", model.EntityID)
		addString(condition, "attribute", model.Attribute)
		if states, ok := stringListValues(model.States); ok {
			condition["state"] = states
		} else {
			addString(condition, "state", model.State)
		}
		addString(condition, "match", model.Match)
		if err := addDuration(condition, "for", model.ForDuration); err != nil {
			return nil, err
		}
	case "numeric_state":
		addString(condition, "entity_id", model.EntityID)
		addString(condition, "attribute", model.Attribute)
		if err := addNumericBound(condition, "above", model.Above, model.AboveEntityID); err != nil {
			return nil, err
		}
		if err := addNumericBound(condition, "below", model.Below, model.BelowEntityID); err != nil {
			return nil, err
		}
		addString(condition, "value_template", model.ValueTemplate)
	case "sun":
		addString(condition, "after", model.After)
		addString(condition, "before", model.Before)
		addString(condition, "after_offset", model.AfterOffset)
		addString(condition, "before_offset", model.BeforeOffset)
	case "time":
		addString(condition, "after", model.After)
		addString(condition, "before", model.Before)
		addStringList(condition, "weekday", model.Weekday)
	case "template":
		addString(condition, "value_template", model.ValueTemplate)
	case "trigger":
		addString(condition, "id", model.TriggerID)
	case "zone":
		addString(condition, "entity_id", model.EntityID)
		addString(condition, "zone", model.Zone)
	case "and", "or", "not":
		conditions, err := parseYAMLListOrObjectKey(model.ConditionsYAML.ValueString(), "conditions")
		if err != nil {
			return nil, fmt.Errorf("conditions_yaml: %w", err)
		}
		condition["conditions"] = conditions
	case "device":
		addString(condition, "entity_id", model.EntityID)
		addString(condition, "device_id", model.DeviceID)
	}

	return condition, nil
}

func renderAutomationAction(model automationActionModel) (map[string]any, error) {
	action := map[string]any{}
	if stringIsSet(model.RawYAML) {
		raw, err := parseYAMLObject(model.RawYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_yaml: %w", err)
		}
		mergeMap(action, raw)
	}

	typ := model.Type.ValueString()
	if typ == "raw" {
		return action, nil
	}
	addString(action, "alias", model.Alias)
	addBool(action, "enabled", model.Enabled)
	addBool(action, "continue_on_error", model.ContinueOnError)

	switch typ {
	case "call_service":
		addString(action, "action", model.Action)
		target, err := renderAutomationTarget(model.Target)
		if err != nil {
			return nil, err
		}
		if len(target) > 0 {
			action["target"] = target
		}
		if err := addYAMLObject(action, "data", model.DataYAML); err != nil {
			return nil, err
		}
	case "delay":
		addString(action, "delay", model.Delay)
	case "wait_template":
		addString(action, "wait_template", model.WaitTemplate)
		addString(action, "timeout", model.Timeout)
		addBool(action, "continue_on_timeout", model.ContinueOnTimeout)
	case "wait_for_trigger":
		triggers, err := parseYAMLListOrObjectKey(model.TriggersYAML.ValueString(), "triggers")
		if err != nil {
			return nil, fmt.Errorf("triggers_yaml: %w", err)
		}
		action["wait_for_trigger"] = triggers
		addString(action, "timeout", model.Timeout)
		addBool(action, "continue_on_timeout", model.ContinueOnTimeout)
	case "condition":
		condition, err := parseYAMLObjectOrListAsCondition(model.ConditionsYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("conditions_yaml: %w", err)
		}
		mergeMap(action, condition)
	case "event":
		addString(action, "event", model.Event)
		if err := addYAMLObject(action, "event_data", model.EventDataYAML); err != nil {
			return nil, err
		}
	case "variables":
		if err := addYAMLObject(action, "variables", model.VariablesYAML); err != nil {
			return nil, err
		}
	case "scene":
		addString(action, "scene", model.Scene)
	case "stop":
		addString(action, "stop", model.Stop)
		addBool(action, "error", model.Error)
	case "choose":
		choose, err := parseYAMLListOrObjectKey(model.ChooseYAML.ValueString(), "choose")
		if err != nil {
			return nil, fmt.Errorf("choose_yaml: %w", err)
		}
		action["choose"] = choose
		if stringIsSet(model.DefaultYAML) {
			defaults, err := parseYAMLListOrObjectKey(model.DefaultYAML.ValueString(), "default")
			if err != nil {
				return nil, fmt.Errorf("default_yaml: %w", err)
			}
			action["default"] = defaults
		}
	case "if":
		conditions, err := parseYAMLListOrObjectKey(model.ConditionsYAML.ValueString(), "if")
		if err != nil {
			return nil, fmt.Errorf("conditions_yaml: %w", err)
		}
		sequence, err := parseYAMLListOrObjectKey(model.SequenceYAML.ValueString(), "then")
		if err != nil {
			return nil, fmt.Errorf("sequence_yaml: %w", err)
		}
		action["if"] = conditions
		action["then"] = sequence
		if stringIsSet(model.DefaultYAML) {
			elseSequence, err := parseYAMLListOrObjectKey(model.DefaultYAML.ValueString(), "else")
			if err != nil {
				return nil, fmt.Errorf("default_yaml: %w", err)
			}
			action["else"] = elseSequence
		}
	case "repeat":
		repeat, err := parseYAMLObject(model.RepeatYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("repeat_yaml: %w", err)
		}
		action["repeat"] = repeat
	case "parallel":
		parallel, err := parseYAMLListOrObjectKey(model.ParallelYAML.ValueString(), "parallel")
		if err != nil {
			return nil, fmt.Errorf("parallel_yaml: %w", err)
		}
		action["parallel"] = parallel
	case "sequence":
		sequence, err := parseYAMLListOrObjectKey(model.SequenceYAML.ValueString(), "sequence")
		if err != nil {
			return nil, fmt.Errorf("sequence_yaml: %w", err)
		}
		action["sequence"] = sequence
	}

	return action, nil
}

func renderAutomationTarget(targets []automationTargetModel) (map[string]any, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	if len(targets) > 1 {
		return nil, fmt.Errorf("only one target block is supported")
	}

	target := map[string]any{}
	addStringList(target, "area_id", targets[0].AreaIDs)
	addStringList(target, "device_id", targets[0].DeviceIDs)
	addStringList(target, "entity_id", targets[0].EntityIDs)
	return target, nil
}

func addString(target map[string]any, key string, value types.String) {
	if stringIsSet(value) {
		target[key] = value.ValueString()
	}
}

func addBool(target map[string]any, key string, value types.Bool) {
	if !value.IsNull() && !value.IsUnknown() {
		target[key] = value.ValueBool()
	}
}

func addInt(target map[string]any, key string, value types.Int64) {
	if !value.IsNull() && !value.IsUnknown() {
		target[key] = value.ValueInt64()
	}
}

func addStringList(target map[string]any, key string, value types.List) {
	if values, ok := stringListValues(value); ok {
		target[key] = values
	}
}

func addYAMLObject(target map[string]any, key string, value types.String) error {
	if !stringIsSet(value) {
		return nil
	}
	parsed, err := parseYAMLObject(value.ValueString())
	if err != nil {
		return fmt.Errorf("%s_yaml: %w", key, err)
	}
	target[key] = parsed
	return nil
}

func addDuration(target map[string]any, key string, durations []automationDurationModel) error {
	if len(durations) == 0 {
		return nil
	}
	if len(durations) > 1 {
		return fmt.Errorf("only one %s_duration block is supported", key)
	}

	duration := durations[0]
	if stringIsSet(duration.Value) {
		target[key] = duration.Value.ValueString()
		return nil
	}

	rendered := map[string]any{}
	addInt(rendered, "days", duration.Days)
	addInt(rendered, "hours", duration.Hours)
	addInt(rendered, "minutes", duration.Minutes)
	addInt(rendered, "seconds", duration.Seconds)
	addInt(rendered, "milliseconds", duration.Milliseconds)
	if len(rendered) == 0 {
		return fmt.Errorf("%s_duration must set value or at least one numeric field", key)
	}
	target[key] = rendered
	return nil
}

func addNumericBound(target map[string]any, key string, number types.Float64, entityID types.String) error {
	if !number.IsNull() && !number.IsUnknown() && stringIsSet(entityID) {
		return fmt.Errorf("%s and %s_entity_id cannot both be set", key, key)
	}
	if !number.IsNull() && !number.IsUnknown() {
		target[key] = number.ValueFloat64()
		return nil
	}
	if stringIsSet(entityID) {
		target[key] = entityID.ValueString()
	}
	return nil
}

func renderEntityID(entityID types.String, entityIDs types.List) (any, bool, error) {
	list, listSet := stringListValues(entityIDs)
	stringSet := stringIsSet(entityID)
	if listSet && stringSet {
		return nil, false, fmt.Errorf("entity_id and entity_ids cannot both be set")
	}
	if listSet {
		return list, true, nil
	}
	if stringSet {
		return entityID.ValueString(), true, nil
	}
	return nil, false, nil
}

func parseYAMLObjectOrListAsCondition(input string) (map[string]any, error) {
	value, err := parseYAML(input)
	if err != nil {
		return nil, err
	}
	if object, ok := value.(map[string]any); ok {
		return object, nil
	}
	if list, ok := value.([]any); ok {
		return map[string]any{"condition": "and", "conditions": list}, nil
	}
	return nil, fmt.Errorf("expected YAML object or list, got %T", value)
}

func stringIsSet(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown() && value.ValueString() != ""
}

func stringListValues(value types.List) ([]string, bool) {
	if value.IsNull() || value.IsUnknown() {
		return nil, false
	}
	elements := value.Elements()
	if len(elements) == 0 {
		return nil, false
	}

	result := make([]string, 0, len(elements))
	for _, element := range elements {
		stringValue, ok := element.(types.String)
		if !ok || stringValue.IsNull() || stringValue.IsUnknown() {
			continue
		}
		result = append(result, stringValue.ValueString())
	}
	if len(result) == 0 {
		return nil, false
	}
	return result, true
}

func stringList(values ...string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}

func stringListNull() types.List {
	return types.ListNull(types.StringType)
}
