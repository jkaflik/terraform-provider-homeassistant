package provider

import (
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func preserveYAMLString(prior, remote types.String) types.String {
	if !stringIsSet(prior) || !stringIsSet(remote) {
		return remote
	}

	priorValue, err := parseYAML(prior.ValueString())
	if err != nil {
		return remote
	}
	remoteValue, err := parseYAML(remote.ValueString())
	if err != nil {
		return remote
	}
	if reflect.DeepEqual(priorValue, remoteValue) {
		return prior
	}
	return remote
}

func preserveTrimmedString(prior, remote types.String) types.String {
	if !stringIsSet(prior) || !stringIsSet(remote) {
		return remote
	}
	if strings.TrimSpace(prior.ValueString()) == strings.TrimSpace(remote.ValueString()) {
		return prior
	}
	return remote
}

func preserveAutomationModelStrings(prior automationModel, remote *automationModel) {
	remote.VariablesYAML = preserveYAMLString(prior.VariablesYAML, remote.VariablesYAML)
	remote.TriggerVariablesYAML = preserveYAMLString(prior.TriggerVariablesYAML, remote.TriggerVariablesYAML)
	remote.TraceYAML = preserveYAMLString(prior.TraceYAML, remote.TraceYAML)
	remote.RawYAML = preserveYAMLString(prior.RawYAML, remote.RawYAML)

	if len(prior.Blueprint) == len(remote.Blueprint) {
		for i := range remote.Blueprint {
			remote.Blueprint[i].InputYAML = preserveYAMLString(prior.Blueprint[i].InputYAML, remote.Blueprint[i].InputYAML)
		}
	}
	if len(prior.Triggers) == len(remote.Triggers) {
		for i := range remote.Triggers {
			preserveAutomationTriggerStrings(prior.Triggers[i], &remote.Triggers[i])
		}
	}
	if len(prior.Conditions) == len(remote.Conditions) {
		for i := range remote.Conditions {
			preserveAutomationConditionStrings(prior.Conditions[i], &remote.Conditions[i])
		}
	}
	if len(prior.Actions) == len(remote.Actions) {
		for i := range remote.Actions {
			preserveAutomationActionStrings(prior.Actions[i], &remote.Actions[i])
		}
	}
}

func preserveScriptModelStrings(prior scriptModel, remote *scriptModel) {
	remote.VariablesYAML = preserveYAMLString(prior.VariablesYAML, remote.VariablesYAML)
	remote.FieldsYAML = preserveYAMLString(prior.FieldsYAML, remote.FieldsYAML)
	remote.RawYAML = preserveYAMLString(prior.RawYAML, remote.RawYAML)
	if len(prior.Sequence) == len(remote.Sequence) {
		for i := range remote.Sequence {
			preserveAutomationActionStrings(prior.Sequence[i], &remote.Sequence[i])
		}
	}
}

func preserveAutomationTriggerStrings(prior automationTriggerModel, remote *automationTriggerModel) {
	if sameRendered(prior, *remote, renderAutomationTrigger) {
		*remote = prior
		return
	}
	remote.ValueTemplate = preserveTrimmedString(prior.ValueTemplate, remote.ValueTemplate)
	remote.EventDataYAML = preserveYAMLString(prior.EventDataYAML, remote.EventDataYAML)
	remote.VariablesYAML = preserveYAMLString(prior.VariablesYAML, remote.VariablesYAML)
	remote.RawYAML = preserveYAMLString(prior.RawYAML, remote.RawYAML)
}

func preserveAutomationConditionStrings(prior automationConditionModel, remote *automationConditionModel) {
	if sameRendered(prior, *remote, renderAutomationCondition) {
		*remote = prior
		return
	}
	remote.ValueTemplate = preserveTrimmedString(prior.ValueTemplate, remote.ValueTemplate)
	remote.ConditionsYAML = preserveYAMLString(prior.ConditionsYAML, remote.ConditionsYAML)
	remote.RawYAML = preserveYAMLString(prior.RawYAML, remote.RawYAML)
}

func preserveAutomationActionStrings(prior automationActionModel, remote *automationActionModel) {
	if sameRendered(prior, *remote, renderAutomationAction) {
		*remote = prior
		return
	}
	remote.DataYAML = preserveYAMLString(prior.DataYAML, remote.DataYAML)
	remote.EventDataYAML = preserveYAMLString(prior.EventDataYAML, remote.EventDataYAML)
	remote.VariablesYAML = preserveYAMLString(prior.VariablesYAML, remote.VariablesYAML)
	remote.WaitTemplate = preserveTrimmedString(prior.WaitTemplate, remote.WaitTemplate)
	remote.TriggersYAML = preserveYAMLString(prior.TriggersYAML, remote.TriggersYAML)
	remote.ConditionsYAML = preserveYAMLString(prior.ConditionsYAML, remote.ConditionsYAML)
	remote.SequenceYAML = preserveYAMLString(prior.SequenceYAML, remote.SequenceYAML)
	remote.ChooseYAML = preserveYAMLString(prior.ChooseYAML, remote.ChooseYAML)
	remote.DefaultYAML = preserveYAMLString(prior.DefaultYAML, remote.DefaultYAML)
	remote.RepeatYAML = preserveYAMLString(prior.RepeatYAML, remote.RepeatYAML)
	remote.ParallelYAML = preserveYAMLString(prior.ParallelYAML, remote.ParallelYAML)
	remote.RawYAML = preserveYAMLString(prior.RawYAML, remote.RawYAML)
}

func preserveTemplateEntityModelStrings(prior templateEntityModel, remote *templateEntityModel) {
	remote.State = preserveTrimmedString(prior.State, remote.State)
	remote.ValueTemplate = preserveTrimmedString(prior.ValueTemplate, remote.ValueTemplate)
	remote.Availability = preserveTrimmedString(prior.Availability, remote.Availability)
	remote.Position = preserveTrimmedString(prior.Position, remote.Position)
	remote.Percentage = preserveTrimmedString(prior.Percentage, remote.Percentage)
	remote.PresetMode = preserveTrimmedString(prior.PresetMode, remote.PresetMode)
	remote.Oscillating = preserveTrimmedString(prior.Oscillating, remote.Oscillating)
	remote.Direction = preserveTrimmedString(prior.Direction, remote.Direction)
	remote.Level = preserveTrimmedString(prior.Level, remote.Level)
	remote.HS = preserveTrimmedString(prior.HS, remote.HS)
	remote.Temperature = preserveTrimmedString(prior.Temperature, remote.Temperature)
	remote.InProgress = preserveTrimmedString(prior.InProgress, remote.InProgress)
	remote.UpdatePercentage = preserveTrimmedString(prior.UpdatePercentage, remote.UpdatePercentage)
	remote.Condition = preserveTrimmedString(prior.Condition, remote.Condition)
	remote.Humidity = preserveTrimmedString(prior.Humidity, remote.Humidity)
	remote.ForecastDaily = preserveTrimmedString(prior.ForecastDaily, remote.ForecastDaily)
	remote.ForecastHourly = preserveTrimmedString(prior.ForecastHourly, remote.ForecastHourly)

	remote.TurnOnYAML = preserveYAMLString(prior.TurnOnYAML, remote.TurnOnYAML)
	remote.TurnOffYAML = preserveYAMLString(prior.TurnOffYAML, remote.TurnOffYAML)
	remote.PressYAML = preserveYAMLString(prior.PressYAML, remote.PressYAML)
	remote.SetValueYAML = preserveYAMLString(prior.SetValueYAML, remote.SetValueYAML)
	remote.SelectOptionYAML = preserveYAMLString(prior.SelectOptionYAML, remote.SelectOptionYAML)
	remote.OpenCoverYAML = preserveYAMLString(prior.OpenCoverYAML, remote.OpenCoverYAML)
	remote.CloseCoverYAML = preserveYAMLString(prior.CloseCoverYAML, remote.CloseCoverYAML)
	remote.StopCoverYAML = preserveYAMLString(prior.StopCoverYAML, remote.StopCoverYAML)
	remote.SetPositionYAML = preserveYAMLString(prior.SetPositionYAML, remote.SetPositionYAML)
	remote.SetPercentageYAML = preserveYAMLString(prior.SetPercentageYAML, remote.SetPercentageYAML)
	remote.SetLevelYAML = preserveYAMLString(prior.SetLevelYAML, remote.SetLevelYAML)
	remote.SetHSYAML = preserveYAMLString(prior.SetHSYAML, remote.SetHSYAML)
	remote.SetTemperatureYAML = preserveYAMLString(prior.SetTemperatureYAML, remote.SetTemperatureYAML)
	remote.SetPresetModeYAML = preserveYAMLString(prior.SetPresetModeYAML, remote.SetPresetModeYAML)
	remote.SetOscillatingYAML = preserveYAMLString(prior.SetOscillatingYAML, remote.SetOscillatingYAML)
	remote.SetDirectionYAML = preserveYAMLString(prior.SetDirectionYAML, remote.SetDirectionYAML)
	remote.LockYAML = preserveYAMLString(prior.LockYAML, remote.LockYAML)
	remote.UnlockYAML = preserveYAMLString(prior.UnlockYAML, remote.UnlockYAML)
	remote.OpenYAML = preserveYAMLString(prior.OpenYAML, remote.OpenYAML)
	remote.DisarmYAML = preserveYAMLString(prior.DisarmYAML, remote.DisarmYAML)
	remote.ArmAwayYAML = preserveYAMLString(prior.ArmAwayYAML, remote.ArmAwayYAML)
	remote.ArmCustomBypassYAML = preserveYAMLString(prior.ArmCustomBypassYAML, remote.ArmCustomBypassYAML)
	remote.ArmHomeYAML = preserveYAMLString(prior.ArmHomeYAML, remote.ArmHomeYAML)
	remote.ArmNightYAML = preserveYAMLString(prior.ArmNightYAML, remote.ArmNightYAML)
	remote.ArmVacationYAML = preserveYAMLString(prior.ArmVacationYAML, remote.ArmVacationYAML)
	remote.TriggerYAML = preserveYAMLString(prior.TriggerYAML, remote.TriggerYAML)
	remote.InstallYAML = preserveYAMLString(prior.InstallYAML, remote.InstallYAML)
	remote.StartYAML = preserveYAMLString(prior.StartYAML, remote.StartYAML)
	remote.StopYAML = preserveYAMLString(prior.StopYAML, remote.StopYAML)
	remote.PauseYAML = preserveYAMLString(prior.PauseYAML, remote.PauseYAML)
	remote.ReturnToBaseYAML = preserveYAMLString(prior.ReturnToBaseYAML, remote.ReturnToBaseYAML)
	remote.CleanSpotYAML = preserveYAMLString(prior.CleanSpotYAML, remote.CleanSpotYAML)
	remote.LocateYAML = preserveYAMLString(prior.LocateYAML, remote.LocateYAML)
	remote.SetFanSpeedYAML = preserveYAMLString(prior.SetFanSpeedYAML, remote.SetFanSpeedYAML)
	remote.RawOptionsYAML = preserveYAMLString(prior.RawOptionsYAML, remote.RawOptionsYAML)
}
