package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

type templateEntityModel struct {
	ID                  types.String  `tfsdk:"id"`
	EntityID            types.String  `tfsdk:"entity_id"`
	TemplateType        types.String  `tfsdk:"template_type"`
	Name                types.String  `tfsdk:"name"`
	DeviceID            types.String  `tfsdk:"device_id"`
	DeviceClass         types.String  `tfsdk:"device_class"`
	State               types.String  `tfsdk:"state"`
	ValueTemplate       types.String  `tfsdk:"value_template"`
	Availability        types.String  `tfsdk:"availability"`
	UnitOfMeasurement   types.String  `tfsdk:"unit_of_measurement"`
	StateClass          types.String  `tfsdk:"state_class"`
	URL                 types.String  `tfsdk:"url"`
	VerifySSL           types.Bool    `tfsdk:"verify_ssl"`
	Position            types.String  `tfsdk:"position"`
	Percentage          types.String  `tfsdk:"percentage"`
	Level               types.String  `tfsdk:"level"`
	HS                  types.String  `tfsdk:"hs"`
	Temperature         types.String  `tfsdk:"temperature"`
	CodeFormat          types.String  `tfsdk:"code_format"`
	CodeArmRequired     types.Bool    `tfsdk:"code_arm_required"`
	EventType           types.String  `tfsdk:"event_type"`
	EventTypes          types.String  `tfsdk:"event_types"`
	Options             types.String  `tfsdk:"options"`
	InZones             types.String  `tfsdk:"in_zones"`
	Latitude            types.String  `tfsdk:"latitude"`
	Longitude           types.String  `tfsdk:"longitude"`
	LocationAccuracy    types.String  `tfsdk:"location_accuracy"`
	Min                 types.Float64 `tfsdk:"min"`
	Max                 types.Float64 `tfsdk:"max"`
	Step                types.Float64 `tfsdk:"step"`
	SpeedCount          types.Int64   `tfsdk:"speed_count"`
	PresetMode          types.String  `tfsdk:"preset_mode"`
	PresetModes         types.List    `tfsdk:"preset_modes"`
	Oscillating         types.String  `tfsdk:"oscillating"`
	Direction           types.String  `tfsdk:"direction"`
	Optimistic          types.Bool    `tfsdk:"optimistic"`
	FanSpeed            types.String  `tfsdk:"fan_speed"`
	FanSpeeds           types.List    `tfsdk:"fan_speeds"`
	InstalledVersion    types.String  `tfsdk:"installed_version"`
	LatestVersion       types.String  `tfsdk:"latest_version"`
	InProgress          types.String  `tfsdk:"in_progress"`
	ReleaseSummary      types.String  `tfsdk:"release_summary"`
	ReleaseURL          types.String  `tfsdk:"release_url"`
	UpdateTitle         types.String  `tfsdk:"update_title"`
	UpdatePercentage    types.String  `tfsdk:"update_percentage"`
	Backup              types.Bool    `tfsdk:"backup"`
	SpecificVersion     types.Bool    `tfsdk:"specific_version"`
	Condition           types.String  `tfsdk:"condition"`
	Humidity            types.String  `tfsdk:"humidity"`
	TemperatureUnit     types.String  `tfsdk:"temperature_unit"`
	ForecastDaily       types.String  `tfsdk:"forecast_daily"`
	ForecastHourly      types.String  `tfsdk:"forecast_hourly"`
	TurnOnYAML          types.String  `tfsdk:"turn_on_yaml"`
	TurnOffYAML         types.String  `tfsdk:"turn_off_yaml"`
	PressYAML           types.String  `tfsdk:"press_yaml"`
	SetValueYAML        types.String  `tfsdk:"set_value_yaml"`
	SelectOptionYAML    types.String  `tfsdk:"select_option_yaml"`
	OpenCoverYAML       types.String  `tfsdk:"open_cover_yaml"`
	CloseCoverYAML      types.String  `tfsdk:"close_cover_yaml"`
	StopCoverYAML       types.String  `tfsdk:"stop_cover_yaml"`
	SetPositionYAML     types.String  `tfsdk:"set_cover_position_yaml"`
	SetPercentageYAML   types.String  `tfsdk:"set_percentage_yaml"`
	SetLevelYAML        types.String  `tfsdk:"set_level_yaml"`
	SetHSYAML           types.String  `tfsdk:"set_hs_yaml"`
	SetTemperatureYAML  types.String  `tfsdk:"set_temperature_yaml"`
	SetPresetModeYAML   types.String  `tfsdk:"set_preset_mode_yaml"`
	SetOscillatingYAML  types.String  `tfsdk:"set_oscillating_yaml"`
	SetDirectionYAML    types.String  `tfsdk:"set_direction_yaml"`
	LockYAML            types.String  `tfsdk:"lock_yaml"`
	UnlockYAML          types.String  `tfsdk:"unlock_yaml"`
	OpenYAML            types.String  `tfsdk:"open_yaml"`
	DisarmYAML          types.String  `tfsdk:"disarm_yaml"`
	ArmAwayYAML         types.String  `tfsdk:"arm_away_yaml"`
	ArmCustomBypassYAML types.String  `tfsdk:"arm_custom_bypass_yaml"`
	ArmHomeYAML         types.String  `tfsdk:"arm_home_yaml"`
	ArmNightYAML        types.String  `tfsdk:"arm_night_yaml"`
	ArmVacationYAML     types.String  `tfsdk:"arm_vacation_yaml"`
	TriggerYAML         types.String  `tfsdk:"trigger_yaml"`
	InstallYAML         types.String  `tfsdk:"install_yaml"`
	StartYAML           types.String  `tfsdk:"start_yaml"`
	StopYAML            types.String  `tfsdk:"stop_yaml"`
	PauseYAML           types.String  `tfsdk:"pause_yaml"`
	ReturnToBaseYAML    types.String  `tfsdk:"return_to_base_yaml"`
	CleanSpotYAML       types.String  `tfsdk:"clean_spot_yaml"`
	LocateYAML          types.String  `tfsdk:"locate_yaml"`
	SetFanSpeedYAML     types.String  `tfsdk:"set_fan_speed_yaml"`
	RawOptionsYAML      types.String  `tfsdk:"raw_options_yaml"`
}

var createOnlyDeviceClassTypes = map[string]bool{
	"button": true,
	"cover":  true,
	"event":  true,
	"update": true,
}

func renderTemplateEntityOptions(model templateEntityModel, create bool) (map[string]any, error) {
	options := map[string]any{}
	if stringIsSet(model.RawOptionsYAML) {
		raw, err := parseYAMLObject(model.RawOptionsYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_options_yaml: %w", err)
		}
		mergeMap(options, raw)
	}

	templateType := model.TemplateType.ValueString()
	if create {
		addString(options, "name", model.Name)
	}
	addString(options, "device_id", model.DeviceID)
	if create || !createOnlyDeviceClassTypes[templateType] {
		addString(options, "device_class", model.DeviceClass)
	}

	if err := addTemplateState(options, model); err != nil {
		return nil, err
	}

	addAdvancedString(options, "availability", model.Availability)
	addAdvancedString(options, "location_accuracy", model.LocationAccuracy)
	addString(options, "unit_of_measurement", model.UnitOfMeasurement)
	addString(options, "state_class", model.StateClass)
	addString(options, "url", model.URL)
	addBool(options, "verify_ssl", model.VerifySSL)
	addString(options, "position", model.Position)
	addString(options, "percentage", model.Percentage)
	addString(options, "level", model.Level)
	addString(options, "hs", model.HS)
	addString(options, "temperature", model.Temperature)
	addString(options, "code_format", model.CodeFormat)
	addBool(options, "code_arm_required", model.CodeArmRequired)
	addString(options, "event_type", model.EventType)
	addString(options, "event_types", model.EventTypes)
	addString(options, "options", model.Options)
	addString(options, "in_zones", model.InZones)
	addString(options, "latitude", model.Latitude)
	addString(options, "longitude", model.Longitude)
	addFloat(options, "min", model.Min)
	addFloat(options, "max", model.Max)
	addFloat(options, "step", model.Step)
	addInt(options, "speed_count", model.SpeedCount)
	addString(options, "preset_mode", model.PresetMode)
	addStringList(options, "preset_modes", model.PresetModes)
	addString(options, "oscillating", model.Oscillating)
	addString(options, "direction", model.Direction)
	addBool(options, "optimistic", model.Optimistic)
	addString(options, "fan_speed", model.FanSpeed)
	addStringList(options, "fan_speeds", model.FanSpeeds)
	addString(options, "installed_version", model.InstalledVersion)
	addString(options, "latest_version", model.LatestVersion)
	addString(options, "in_progress", model.InProgress)
	addString(options, "release_summary", model.ReleaseSummary)
	addString(options, "release_url", model.ReleaseURL)
	addString(options, "title", model.UpdateTitle)
	addString(options, "update_percentage", model.UpdatePercentage)
	addBool(options, "backup", model.Backup)
	addBool(options, "specific_version", model.SpecificVersion)
	addString(options, "condition", model.Condition)
	addString(options, "humidity", model.Humidity)
	addString(options, "temperature_unit", model.TemperatureUnit)
	addString(options, "forecast_daily", model.ForecastDaily)
	addString(options, "forecast_hourly", model.ForecastHourly)

	for _, action := range []struct {
		key   string
		value types.String
	}{
		{"turn_on", model.TurnOnYAML},
		{"turn_off", model.TurnOffYAML},
		{"press", model.PressYAML},
		{"set_value", model.SetValueYAML},
		{"select_option", model.SelectOptionYAML},
		{"open_cover", model.OpenCoverYAML},
		{"close_cover", model.CloseCoverYAML},
		{"stop_cover", model.StopCoverYAML},
		{"set_cover_position", model.SetPositionYAML},
		{"set_percentage", model.SetPercentageYAML},
		{"set_level", model.SetLevelYAML},
		{"set_hs", model.SetHSYAML},
		{"set_temperature", model.SetTemperatureYAML},
		{"set_preset_mode", model.SetPresetModeYAML},
		{"set_oscillating", model.SetOscillatingYAML},
		{"set_direction", model.SetDirectionYAML},
		{"lock", model.LockYAML},
		{"unlock", model.UnlockYAML},
		{"open", model.OpenYAML},
		{"disarm", model.DisarmYAML},
		{"arm_away", model.ArmAwayYAML},
		{"arm_custom_bypass", model.ArmCustomBypassYAML},
		{"arm_home", model.ArmHomeYAML},
		{"arm_night", model.ArmNightYAML},
		{"arm_vacation", model.ArmVacationYAML},
		{"trigger", model.TriggerYAML},
		{"install", model.InstallYAML},
		{"start", model.StartYAML},
		{"stop", model.StopYAML},
		{"pause", model.PauseYAML},
		{"return_to_base", model.ReturnToBaseYAML},
		{"clean_spot", model.CleanSpotYAML},
		{"locate", model.LocateYAML},
		{"set_fan_speed", model.SetFanSpeedYAML},
	} {
		if err := addYAMLValue(options, action.key, action.value); err != nil {
			return nil, err
		}
	}

	return options, nil
}

func addTemplateState(options map[string]any, model templateEntityModel) error {
	templateType := model.TemplateType.ValueString()
	if stringIsSet(model.State) && stringIsSet(model.ValueTemplate) {
		return fmt.Errorf("state and value_template cannot both be set")
	}
	if templateType == "switch" || templateType == "alarm_control_panel" {
		if stringIsSet(model.ValueTemplate) {
			options["value_template"] = model.ValueTemplate.ValueString()
		} else {
			addString(options, "value_template", model.State)
		}
		return nil
	}
	if stringIsSet(model.ValueTemplate) {
		return fmt.Errorf("value_template is only supported for switch and alarm_control_panel template helpers")
	}
	addString(options, "state", model.State)
	return nil
}

func addFloat(target map[string]any, key string, value types.Float64) {
	if !value.IsNull() && !value.IsUnknown() {
		target[key] = value.ValueFloat64()
	}
}

func addAdvancedString(target map[string]any, key string, value types.String) {
	if !stringIsSet(value) {
		return
	}
	advanced, ok := target["advanced_options"].(map[string]any)
	if !ok {
		advanced = map[string]any{}
		target["advanced_options"] = advanced
	}
	advanced[key] = value.ValueString()
}

func addYAMLValue(target map[string]any, key string, value types.String) error {
	if !stringIsSet(value) {
		return nil
	}
	parsed, err := parseYAML(value.ValueString())
	if err != nil {
		return fmt.Errorf("%s_yaml: %w", key, err)
	}
	target[key] = parsed
	return nil
}

func templateOptionsFromFlowStep(step *homeassistant.FlowStep) (map[string]any, map[string]bool) {
	return templateOptionsFromFields(step.DataSchema)
}

func templateOptionsFromFields(fields []homeassistant.FlowField) (map[string]any, map[string]bool) {
	options := map[string]any{}
	fieldNames := map[string]bool{}
	for _, field := range fields {
		if field.Name == "" {
			continue
		}
		fieldNames[field.Name] = true
		if len(field.Schema) > 0 {
			nested, nestedFieldNames := templateOptionsFromFields(field.Schema)
			for nestedName := range nestedFieldNames {
				fieldNames[field.Name+"."+nestedName] = true
			}
			if len(nested) > 0 {
				options[field.Name] = nested
			}
		}
		if value, ok := field.Description["suggested_value"]; ok {
			options[field.Name] = value
		}
	}
	return options, fieldNames
}

func applyTemplateOptionsToModel(model *templateEntityModel, entry homeassistant.ConfigEntry, step *homeassistant.FlowStep) error {
	options, fieldNames := templateOptionsFromFlowStep(step)
	templateType := step.StepID
	preferStateAlias := (templateType == "switch" || templateType == "alarm_control_panel") && stringIsSet(model.State) && !stringIsSet(model.ValueTemplate)
	for name := range fieldNames {
		clearTemplateModelField(model, name)
	}

	model.ID = types.StringValue(entry.EntryID)
	model.Name = types.StringValue(entry.Title)
	if templateType != "" {
		model.TemplateType = types.StringValue(templateType)
	}

	setStringFromAny(options, "device_id", &model.DeviceID)
	setStringFromAny(options, "device_class", &model.DeviceClass)
	if valueTemplate, ok := stringFromAny(options["value_template"]); ok {
		if preferStateAlias {
			model.State = types.StringValue(valueTemplate)
			model.ValueTemplate = types.StringNull()
		} else {
			model.State = types.StringNull()
			model.ValueTemplate = types.StringValue(valueTemplate)
		}
	} else {
		setStringFromAny(options, "state", &model.State)
		if fieldNames["state"] {
			model.ValueTemplate = types.StringNull()
		}
	}
	if advanced, ok := options["advanced_options"].(map[string]any); ok {
		setStringFromAny(advanced, "availability", &model.Availability)
		setStringFromAny(advanced, "location_accuracy", &model.LocationAccuracy)
	}
	setStringFromAny(options, "unit_of_measurement", &model.UnitOfMeasurement)
	setStringFromAny(options, "state_class", &model.StateClass)
	setStringFromAny(options, "url", &model.URL)
	setBoolFromAny(options, "verify_ssl", &model.VerifySSL)
	setStringFromAny(options, "position", &model.Position)
	setStringFromAny(options, "percentage", &model.Percentage)
	setStringFromAny(options, "level", &model.Level)
	setStringFromAny(options, "hs", &model.HS)
	setStringFromAny(options, "temperature", &model.Temperature)
	setStringFromAny(options, "code_format", &model.CodeFormat)
	setBoolFromAny(options, "code_arm_required", &model.CodeArmRequired)
	setStringFromAny(options, "event_type", &model.EventType)
	setStringFromAny(options, "event_types", &model.EventTypes)
	setStringFromAny(options, "options", &model.Options)
	setStringFromAny(options, "in_zones", &model.InZones)
	setStringFromAny(options, "latitude", &model.Latitude)
	setStringFromAny(options, "longitude", &model.Longitude)
	setFloatFromAny(options, "min", &model.Min)
	setFloatFromAny(options, "max", &model.Max)
	setFloatFromAny(options, "step", &model.Step)
	setIntFromAny(options, "speed_count", &model.SpeedCount)
	setStringFromAny(options, "preset_mode", &model.PresetMode)
	setListFromAny(options, "preset_modes", &model.PresetModes)
	setStringFromAny(options, "oscillating", &model.Oscillating)
	setStringFromAny(options, "direction", &model.Direction)
	setBoolFromAny(options, "optimistic", &model.Optimistic)
	setStringFromAny(options, "fan_speed", &model.FanSpeed)
	setListFromAny(options, "fan_speeds", &model.FanSpeeds)
	setStringFromAny(options, "installed_version", &model.InstalledVersion)
	setStringFromAny(options, "latest_version", &model.LatestVersion)
	setStringFromAny(options, "in_progress", &model.InProgress)
	setStringFromAny(options, "release_summary", &model.ReleaseSummary)
	setStringFromAny(options, "release_url", &model.ReleaseURL)
	setStringFromAny(options, "title", &model.UpdateTitle)
	setStringFromAny(options, "update_percentage", &model.UpdatePercentage)
	setBoolFromAny(options, "backup", &model.Backup)
	setBoolFromAny(options, "specific_version", &model.SpecificVersion)
	setStringFromAny(options, "condition", &model.Condition)
	setStringFromAny(options, "humidity", &model.Humidity)
	setStringFromAny(options, "temperature_unit", &model.TemperatureUnit)
	setStringFromAny(options, "forecast_daily", &model.ForecastDaily)
	setStringFromAny(options, "forecast_hourly", &model.ForecastHourly)

	for _, action := range []struct {
		key    string
		target *types.String
	}{
		{"turn_on", &model.TurnOnYAML},
		{"turn_off", &model.TurnOffYAML},
		{"press", &model.PressYAML},
		{"set_value", &model.SetValueYAML},
		{"select_option", &model.SelectOptionYAML},
		{"open_cover", &model.OpenCoverYAML},
		{"close_cover", &model.CloseCoverYAML},
		{"stop_cover", &model.StopCoverYAML},
		{"set_cover_position", &model.SetPositionYAML},
		{"set_percentage", &model.SetPercentageYAML},
		{"set_level", &model.SetLevelYAML},
		{"set_hs", &model.SetHSYAML},
		{"set_temperature", &model.SetTemperatureYAML},
		{"set_preset_mode", &model.SetPresetModeYAML},
		{"set_oscillating", &model.SetOscillatingYAML},
		{"set_direction", &model.SetDirectionYAML},
		{"lock", &model.LockYAML},
		{"unlock", &model.UnlockYAML},
		{"open", &model.OpenYAML},
		{"disarm", &model.DisarmYAML},
		{"arm_away", &model.ArmAwayYAML},
		{"arm_custom_bypass", &model.ArmCustomBypassYAML},
		{"arm_home", &model.ArmHomeYAML},
		{"arm_night", &model.ArmNightYAML},
		{"arm_vacation", &model.ArmVacationYAML},
		{"trigger", &model.TriggerYAML},
		{"install", &model.InstallYAML},
		{"start", &model.StartYAML},
		{"stop", &model.StopYAML},
		{"pause", &model.PauseYAML},
		{"return_to_base", &model.ReturnToBaseYAML},
		{"clean_spot", &model.CleanSpotYAML},
		{"locate", &model.LocateYAML},
		{"set_fan_speed", &model.SetFanSpeedYAML},
	} {
		setYAMLFromAny(options, action.key, action.target)
	}

	return nil
}

func clearTemplateModelField(model *templateEntityModel, name string) {
	switch name {
	case "device_id":
		model.DeviceID = types.StringNull()
	case "device_class":
		model.DeviceClass = types.StringNull()
	case "state":
		model.State = types.StringNull()
	case "value_template":
		model.ValueTemplate = types.StringNull()
	case "advanced_options.availability":
		model.Availability = types.StringNull()
	case "advanced_options.location_accuracy":
		model.LocationAccuracy = types.StringNull()
	case "unit_of_measurement":
		model.UnitOfMeasurement = types.StringNull()
	case "state_class":
		model.StateClass = types.StringNull()
	case "url":
		model.URL = types.StringNull()
	case "verify_ssl":
		model.VerifySSL = types.BoolNull()
	case "position":
		model.Position = types.StringNull()
	case "percentage":
		model.Percentage = types.StringNull()
	case "level":
		model.Level = types.StringNull()
	case "hs":
		model.HS = types.StringNull()
	case "temperature":
		model.Temperature = types.StringNull()
	case "code_format":
		model.CodeFormat = types.StringNull()
	case "code_arm_required":
		model.CodeArmRequired = types.BoolNull()
	case "event_type":
		model.EventType = types.StringNull()
	case "event_types":
		model.EventTypes = types.StringNull()
	case "options":
		model.Options = types.StringNull()
	case "in_zones":
		model.InZones = types.StringNull()
	case "latitude":
		model.Latitude = types.StringNull()
	case "longitude":
		model.Longitude = types.StringNull()
	case "min":
		model.Min = types.Float64Null()
	case "max":
		model.Max = types.Float64Null()
	case "step":
		model.Step = types.Float64Null()
	case "speed_count":
		model.SpeedCount = types.Int64Null()
	case "preset_mode":
		model.PresetMode = types.StringNull()
	case "preset_modes":
		model.PresetModes = stringListNull()
	case "oscillating":
		model.Oscillating = types.StringNull()
	case "direction":
		model.Direction = types.StringNull()
	case "optimistic":
		model.Optimistic = types.BoolNull()
	case "fan_speed":
		model.FanSpeed = types.StringNull()
	case "fan_speeds":
		model.FanSpeeds = stringListNull()
	case "installed_version":
		model.InstalledVersion = types.StringNull()
	case "latest_version":
		model.LatestVersion = types.StringNull()
	case "in_progress":
		model.InProgress = types.StringNull()
	case "release_summary":
		model.ReleaseSummary = types.StringNull()
	case "release_url":
		model.ReleaseURL = types.StringNull()
	case "title":
		model.UpdateTitle = types.StringNull()
	case "update_percentage":
		model.UpdatePercentage = types.StringNull()
	case "backup":
		model.Backup = types.BoolNull()
	case "specific_version":
		model.SpecificVersion = types.BoolNull()
	case "condition":
		model.Condition = types.StringNull()
	case "humidity":
		model.Humidity = types.StringNull()
	case "temperature_unit":
		model.TemperatureUnit = types.StringNull()
	case "forecast_daily":
		model.ForecastDaily = types.StringNull()
	case "forecast_hourly":
		model.ForecastHourly = types.StringNull()
	case "turn_on":
		model.TurnOnYAML = types.StringNull()
	case "turn_off":
		model.TurnOffYAML = types.StringNull()
	case "press":
		model.PressYAML = types.StringNull()
	case "set_value":
		model.SetValueYAML = types.StringNull()
	case "select_option":
		model.SelectOptionYAML = types.StringNull()
	case "open_cover":
		model.OpenCoverYAML = types.StringNull()
	case "close_cover":
		model.CloseCoverYAML = types.StringNull()
	case "stop_cover":
		model.StopCoverYAML = types.StringNull()
	case "set_cover_position":
		model.SetPositionYAML = types.StringNull()
	case "set_percentage":
		model.SetPercentageYAML = types.StringNull()
	case "set_level":
		model.SetLevelYAML = types.StringNull()
	case "set_hs":
		model.SetHSYAML = types.StringNull()
	case "set_temperature":
		model.SetTemperatureYAML = types.StringNull()
	case "set_preset_mode":
		model.SetPresetModeYAML = types.StringNull()
	case "set_oscillating":
		model.SetOscillatingYAML = types.StringNull()
	case "set_direction":
		model.SetDirectionYAML = types.StringNull()
	case "lock":
		model.LockYAML = types.StringNull()
	case "unlock":
		model.UnlockYAML = types.StringNull()
	case "open":
		model.OpenYAML = types.StringNull()
	case "disarm":
		model.DisarmYAML = types.StringNull()
	case "arm_away":
		model.ArmAwayYAML = types.StringNull()
	case "arm_custom_bypass":
		model.ArmCustomBypassYAML = types.StringNull()
	case "arm_home":
		model.ArmHomeYAML = types.StringNull()
	case "arm_night":
		model.ArmNightYAML = types.StringNull()
	case "arm_vacation":
		model.ArmVacationYAML = types.StringNull()
	case "trigger":
		model.TriggerYAML = types.StringNull()
	case "install":
		model.InstallYAML = types.StringNull()
	case "start":
		model.StartYAML = types.StringNull()
	case "stop":
		model.StopYAML = types.StringNull()
	case "pause":
		model.PauseYAML = types.StringNull()
	case "return_to_base":
		model.ReturnToBaseYAML = types.StringNull()
	case "clean_spot":
		model.CleanSpotYAML = types.StringNull()
	case "locate":
		model.LocateYAML = types.StringNull()
	case "set_fan_speed":
		model.SetFanSpeedYAML = types.StringNull()
	}
}

func setFloatFromAny(config map[string]any, key string, target *types.Float64) {
	switch value := config[key].(type) {
	case int:
		*target = types.Float64Value(float64(value))
	case int64:
		*target = types.Float64Value(float64(value))
	case float64:
		*target = types.Float64Value(value)
	}
}

func validateTemplateEntityModel(model templateEntityModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if stringIsSet(model.State) && stringIsSet(model.ValueTemplate) {
		diagnostics.AddAttributeError(path.Root("value_template"), "Conflicting Template Fields", "Set only one of state or value_template.")
	}
	if stringIsSet(model.ValueTemplate) {
		templateType := model.TemplateType.ValueString()
		if templateType != "switch" && templateType != "alarm_control_panel" {
			diagnostics.AddAttributeError(path.Root("value_template"), "Unsupported Template Field", "value_template is only supported for switch and alarm_control_panel helpers. Use state for other helper types.")
		}
	}
	return diagnostics
}
