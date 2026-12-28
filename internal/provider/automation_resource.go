package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

var (
	_ resource.Resource                = &automationResource{}
	_ resource.ResourceWithConfigure   = &automationResource{}
	_ resource.ResourceWithImportState = &automationResource{}
)

type automationResource struct {
	client *homeassistant.Client
}

func NewAutomationResource() resource.Resource {
	return &automationResource{}
}

func (r *automationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation"
}

func (r *automationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Home Assistant automation through the config automation REST API. Common trigger, condition, and action fields are typed; YAML escape hatches cover advanced Home Assistant structures.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Resource identifier. Equal to `automation_id`.",
			},
			"automation_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Stable Home Assistant automation id. This is used in `/api/config/automation/config/{id}` and written as the automation `id`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"alias": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Human-readable automation name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Automation description.",
			},
			"mode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("single"),
				MarkdownDescription: "Script execution mode: `single`, `restart`, `queued`, or `parallel`.",
				Validators: []validator.String{
					stringvalidator.OneOf("single", "restart", "queued", "parallel"),
				},
			},
			"max": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Maximum number of concurrent or queued runs for `queued` and `parallel` modes.",
			},
			"max_exceeded": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Log level when `max` is exceeded.",
				Validators: []validator.String{
					stringvalidator.OneOf("silent", "critical", "fatal", "error", "warning", "warn", "info", "debug", "notset"),
				},
			},
			"initial_state": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Initial enabled state after Home Assistant startup.",
			},
			"variables_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object rendered as top-level automation `variables`.",
			},
			"trigger_variables_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object rendered as top-level `trigger_variables`.",
			},
			"trace_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object rendered as top-level `trace` configuration.",
			},
			"raw_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object merged into the generated automation. Typed attributes override keys from this object. If `id` is present, it must match `automation_id`.",
			},
		},
		Blocks: map[string]schema.Block{
			"blueprint": automationBlueprintBlock(),
			"trigger":   automationTriggerBlock(),
			"condition": automationConditionBlock(),
			"action":    automationActionBlock(),
		},
	}
}

func (r *automationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*homeassistant.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *homeassistant.Client, got: %T.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *automationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan automationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	resp.Diagnostics.Append(validateAutomationModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := renderAutomationConfig(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Automation Configuration", err.Error())
		return
	}

	automationID := plan.AutomationID.ValueString()
	_, err = client.FetchAutomationConfig(ctx, automationID)
	if err == nil {
		resp.Diagnostics.AddError(
			"Automation Already Exists",
			fmt.Sprintf("Automation with automation_id %q already exists. Import it with `terraform import ... %s` before managing it.", automationID, automationID),
		)
		return
	}
	if !errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Error Reading Automation", err.Error())
		return
	}

	if err := client.SaveAutomationConfig(ctx, automationID, config); err != nil {
		resp.Diagnostics.AddError("Error Saving Automation", err.Error())
		return
	}

	plan.ID = types.StringValue(automationID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *automationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state automationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	automationID := state.AutomationID.ValueString()
	config, err := client.FetchAutomationConfig(ctx, automationID)
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Automation", err.Error())
		return
	}

	remoteState, err := automationModelFromConfig(automationID, config)
	if err != nil {
		resp.Diagnostics.AddError("Error Decoding Automation", err.Error())
		return
	}
	preserveAutomationModelStrings(state, &remoteState)
	resp.Diagnostics.Append(resp.State.Set(ctx, remoteState)...)
}

func (r *automationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan automationModel
	var state automationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	resp.Diagnostics.Append(validateAutomationModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.AutomationID.ValueString() != plan.AutomationID.ValueString() {
		resp.Diagnostics.AddError("Changing automation_id Is Not Supported", "Recreate or import the automation to change automation_id.")
		return
	}

	config, err := renderAutomationConfig(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Automation Configuration", err.Error())
		return
	}

	if err := client.SaveAutomationConfig(ctx, plan.AutomationID.ValueString(), config); err != nil {
		resp.Diagnostics.AddError("Error Saving Automation", err.Error())
		return
	}

	plan.ID = types.StringValue(plan.AutomationID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *automationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state automationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	if err := client.DeleteAutomationConfig(ctx, state.AutomationID.ValueString()); err != nil && !errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Automation", err.Error())
	}
}

func (r *automationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	config, err := client.FetchAutomationConfig(ctx, req.ID)
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Automation Not Found", fmt.Sprintf("No automation with automation_id %q exists in Home Assistant.", req.ID))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Automation", err.Error())
		return
	}

	state, err := automationModelFromConfig(req.ID, config)
	if err != nil {
		resp.Diagnostics.AddError("Error Importing Automation", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *automationResource) configuredClient() (*homeassistant.Client, error) {
	if r.client == nil {
		return nil, errors.New("provider is not configured")
	}
	return r.client, nil
}

func automationBlueprintBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Blueprint-based automation configuration. Cannot be combined with `trigger`, `condition`, or `action` blocks.",
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"path": schema.StringAttribute{
					Required:            true,
					MarkdownDescription: "Blueprint path, for example `homeassistant/motion_light.yaml`.",
				},
				"input_yaml": schema.StringAttribute{
					Optional:            true,
					MarkdownDescription: "YAML object rendered as `use_blueprint.input`.",
				},
			},
		},
	}
}

func automationTriggerBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Automation trigger. Supported typed trigger types include `state`, `numeric_state`, `event`, `time`, `time_pattern`, `sun`, `homeassistant`, `mqtt`, `webhook`, `zone`, `tag`, `template`, `persistent_notification`, `calendar`, `conversation`, `geo_location`, `device`, and `raw`.",
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"type":            requiredTypeAttribute("Trigger type."),
				"alias":           schema.StringAttribute{Optional: true, MarkdownDescription: "Trigger name shown in the editor and traces."},
				"id":              schema.StringAttribute{Optional: true, MarkdownDescription: "Trigger ID, used by `trigger` conditions."},
				"enabled":         schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the trigger is active."},
				"entity_id":       schema.StringAttribute{Optional: true, MarkdownDescription: "Entity to watch. Conflicts with `entity_ids`."},
				"entity_ids":      stringListAttribute("Entity ids rendered as `entity_id` list."),
				"attribute":       schema.StringAttribute{Optional: true, MarkdownDescription: "State attribute to watch instead of the state."},
				"from":            schema.StringAttribute{Optional: true, MarkdownDescription: "Previous state."},
				"to":              schema.StringAttribute{Optional: true, MarkdownDescription: "New state."},
				"above":           schema.Float64Attribute{Optional: true, MarkdownDescription: "Lower bound of the value."},
				"above_entity_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Entity that provides the lower bound."},
				"below":           schema.Float64Attribute{Optional: true, MarkdownDescription: "Upper bound of the value."},
				"below_entity_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Entity that provides the upper bound."},
				"value_template":  schema.StringAttribute{Optional: true, MarkdownDescription: "Template that produces the value to compare or, for `template` triggers, the condition to wait for."},
				"event":           schema.StringAttribute{Optional: true, MarkdownDescription: "Event of a `sun`, `homeassistant`, `zone`, `calendar` or `geo_location` trigger, for example `sunset`, `start` or `enter`."},
				"event_type":      schema.StringAttribute{Optional: true, MarkdownDescription: "Event type of an `event` trigger."},
				"event_data_yaml": yamlObjectAttribute("YAML object rendered as `event_data`."),
				"at":              schema.StringAttribute{Optional: true, MarkdownDescription: "Time of day, or an entity that provides it."},
				"weekday":         stringListAttribute("Weekday values."),
				"hours":           schema.StringAttribute{Optional: true, MarkdownDescription: "Hours pattern, for example `/2`."},
				"minutes":         schema.StringAttribute{Optional: true, MarkdownDescription: "Minutes pattern, for example `/5`."},
				"seconds":         schema.StringAttribute{Optional: true, MarkdownDescription: "Seconds pattern, for example `0`."},
				"offset":          schema.StringAttribute{Optional: true, MarkdownDescription: "Offset from the `sun` or `calendar` event, for example `-00:30:00`."},
				"topic":           schema.StringAttribute{Optional: true, MarkdownDescription: "MQTT topic."},
				"payload":         schema.StringAttribute{Optional: true, MarkdownDescription: "MQTT payload to match."},
				"webhook_id":      schema.StringAttribute{Optional: true, MarkdownDescription: "Webhook ID."},
				"allowed_methods": stringListAttribute("Webhook allowed HTTP methods."),
				"local_only":      schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the webhook accepts requests only from the local network."},
				"zone":            schema.StringAttribute{Optional: true, MarkdownDescription: "Zone entity."},
				"tag_id":          schema.StringAttribute{Optional: true, MarkdownDescription: "Tag ID."},
				"device_id":       schema.StringAttribute{Optional: true, MarkdownDescription: "Device ID."},
				"source":          schema.StringAttribute{Optional: true, MarkdownDescription: "Geolocation source."},
				"notification_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Persistent notification ID."},
				"update_type":     stringListAttribute("Persistent notification update types."),
				"command":         stringListAttribute("Conversation commands."),
				"variables_yaml":  yamlObjectAttribute("YAML object rendered as trigger `variables`."),
				"raw_yaml":        yamlObjectAttribute("YAML object merged into this trigger. Use with `type = \"raw\"` for unsupported trigger structures."),
			},
			Blocks: map[string]schema.Block{
				"for_duration": durationBlock(),
			},
		},
	}
}

func automationConditionBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Automation condition. Supported typed condition types include `state`, `numeric_state`, `sun`, `time`, `template`, `trigger`, `zone`, `and`, `or`, `not`, `device`, and `raw`.",
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"type":            requiredTypeAttribute("Condition type."),
				"alias":           schema.StringAttribute{Optional: true, MarkdownDescription: "Condition name shown in the editor and traces."},
				"enabled":         schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the condition is evaluated."},
				"entity_id":       schema.StringAttribute{Optional: true, MarkdownDescription: "Entity to check."},
				"device_id":       schema.StringAttribute{Optional: true, MarkdownDescription: "Device ID."},
				"attribute":       schema.StringAttribute{Optional: true, MarkdownDescription: "State attribute to check instead of the state."},
				"state":           schema.StringAttribute{Optional: true, MarkdownDescription: "Expected state. Conflicts with `states`."},
				"states":          stringListAttribute("Multiple states rendered as `state` list."),
				"match":           schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.OneOf("all", "any")}, MarkdownDescription: "Whether `all` or `any` of the entities must match."},
				"above":           schema.Float64Attribute{Optional: true, MarkdownDescription: "Lower bound of the value."},
				"above_entity_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Entity that provides the lower bound."},
				"below":           schema.Float64Attribute{Optional: true, MarkdownDescription: "Upper bound of the value."},
				"below_entity_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Entity that provides the upper bound."},
				"value_template":  schema.StringAttribute{Optional: true, MarkdownDescription: "Template that produces the value to compare or, for `template` conditions, the result."},
				"after":           schema.StringAttribute{Optional: true, MarkdownDescription: "Start time for `time`, or `sunrise` or `sunset` for `sun`."},
				"before":          schema.StringAttribute{Optional: true, MarkdownDescription: "End time for `time`, or `sunrise` or `sunset` for `sun`."},
				"after_offset":    schema.StringAttribute{Optional: true, MarkdownDescription: "Offset for `after` in `sun` conditions."},
				"before_offset":   schema.StringAttribute{Optional: true, MarkdownDescription: "Offset for `before` in `sun` conditions."},
				"weekday":         stringListAttribute("Weekday values."),
				"zone":            schema.StringAttribute{Optional: true, MarkdownDescription: "Zone entity."},
				"trigger_id":      schema.StringAttribute{Optional: true, MarkdownDescription: "ID of the trigger that must have fired."},
				"conditions_yaml": schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object rendered as nested `conditions` for `and`, `or`, and `not`, or as condition action payload on import."},
				"raw_yaml":        yamlObjectAttribute("YAML object merged into this condition. Use with `type = \"raw\"` for unsupported condition structures."),
			},
			Blocks: map[string]schema.Block{
				"for_duration": durationBlock(),
			},
		},
	}
}

func automationActionBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Automation action. Supported typed action types include `call_service`, `delay`, `wait_template`, `wait_for_trigger`, `condition`, `event`, `variables`, `scene`, `stop`, `choose`, `if`, `repeat`, `parallel`, `sequence`, and `raw`.",
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"type":                requiredTypeAttribute("Action type."),
				"alias":               schema.StringAttribute{Optional: true, MarkdownDescription: "Action name shown in the editor and traces."},
				"enabled":             schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the action runs."},
				"continue_on_error":   schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether to continue when the action fails."},
				"action":              schema.StringAttribute{Optional: true, MarkdownDescription: "Service action, for example `light.turn_on`, used with `type = \"call_service\"`."},
				"data_yaml":           yamlObjectAttribute("YAML object rendered as service `data`."),
				"event":               schema.StringAttribute{Optional: true, MarkdownDescription: "Event type to fire."},
				"event_data_yaml":     yamlObjectAttribute("YAML object rendered as `event_data`."),
				"variables_yaml":      yamlObjectAttribute("YAML object rendered as action `variables`."),
				"scene":               schema.StringAttribute{Optional: true, MarkdownDescription: "Scene entity to activate."},
				"delay":               schema.StringAttribute{Optional: true, MarkdownDescription: "Delay, for example `00:00:30`, or a template."},
				"wait_template":       schema.StringAttribute{Optional: true, MarkdownDescription: "Template to wait for."},
				"timeout":             schema.StringAttribute{Optional: true, MarkdownDescription: "Maximum time to wait, for example `00:01:00`."},
				"continue_on_timeout": schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether to continue after the timeout."},
				"stop":                schema.StringAttribute{Optional: true, MarkdownDescription: "Reason for stopping the run."},
				"error":               schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether stopping counts as an error."},
				"triggers_yaml":       schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object rendered as `wait_for_trigger`."},
				"conditions_yaml":     schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object used by `condition` and `if` actions."},
				"sequence_yaml":       schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object used by `sequence`, `if.then`, and related complex actions."},
				"choose_yaml":         schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object rendered as `choose`."},
				"default_yaml":        schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object rendered as `default` or `else`."},
				"repeat_yaml":         yamlObjectAttribute("YAML object rendered as `repeat`."),
				"parallel_yaml":       schema.StringAttribute{Optional: true, MarkdownDescription: "YAML list/object rendered as `parallel`."},
				"raw_yaml":            yamlObjectAttribute("YAML object merged into this action. Use with `type = \"raw\"` for unsupported action structures."),
			},
			Blocks: map[string]schema.Block{
				"target": automationTargetBlock(),
			},
		},
	}
}

func automationTargetBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Service target. Only one target block is supported per action.",
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"area_ids":   stringListAttribute("Target area ids."),
				"device_ids": stringListAttribute("Target device ids."),
				"entity_ids": stringListAttribute("Target entity ids."),
			},
		},
	}
}

func durationBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Duration. Use `value` for Home Assistant duration strings, or numeric fields for duration objects.",
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"value":        schema.StringAttribute{Optional: true, MarkdownDescription: "Duration string, for example `00:05:00`."},
				"days":         schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of days."},
				"hours":        schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of hours."},
				"minutes":      schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of minutes."},
				"seconds":      schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of seconds."},
				"milliseconds": schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of milliseconds."},
			},
		},
	}
}

func requiredTypeAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: description,
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
		},
	}
}

func stringListAttribute(description string) schema.ListAttribute {
	return schema.ListAttribute{
		Optional:            true,
		ElementType:         types.StringType,
		MarkdownDescription: description,
	}
}

func yamlObjectAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: description,
	}
}

func validateAutomationModel(model automationModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if len(model.Blueprint) > 1 {
		diagnostics.AddAttributeError(path.Root("blueprint"), "Too Many Blueprint Blocks", "Only one blueprint block is supported.")
	}
	if len(model.Blueprint) > 0 && (len(model.Triggers) > 0 || len(model.Conditions) > 0 || len(model.Actions) > 0) {
		diagnostics.AddAttributeError(path.Root("blueprint"), "Conflicting Automation Configuration", "blueprint cannot be combined with trigger, condition, or action blocks.")
	}
	if len(model.Blueprint) == 0 {
		if len(model.Triggers) == 0 {
			diagnostics.AddAttributeError(path.Root("trigger"), "Missing Automation Trigger", "Set at least one trigger block or use a blueprint block.")
		}
		if len(model.Actions) == 0 {
			diagnostics.AddAttributeError(path.Root("action"), "Missing Automation Action", "Set at least one action block or use a blueprint block.")
		}
	}

	for i, trigger := range model.Triggers {
		triggerPath := path.Root("trigger").AtListIndex(i)
		if trigger.Type.ValueString() == "raw" && !stringIsSet(trigger.RawYAML) {
			diagnostics.AddAttributeError(triggerPath.AtName("raw_yaml"), "Missing Raw Trigger YAML", "Set raw_yaml when type is raw.")
		}
		if stringIsSet(trigger.EntityID) {
			if _, ok := stringListValues(trigger.EntityIDs); ok {
				diagnostics.AddAttributeError(triggerPath.AtName("entity_ids"), "Conflicting Entity ID Fields", "Set only one of entity_id or entity_ids.")
			}
		}
		if len(trigger.ForDuration) > 1 {
			diagnostics.AddAttributeError(triggerPath.AtName("for_duration"), "Too Many Duration Blocks", "Only one for_duration block is supported.")
		}
	}

	for i, condition := range model.Conditions {
		conditionPath := path.Root("condition").AtListIndex(i)
		if condition.Type.ValueString() == "raw" && !stringIsSet(condition.RawYAML) {
			diagnostics.AddAttributeError(conditionPath.AtName("raw_yaml"), "Missing Raw Condition YAML", "Set raw_yaml when type is raw.")
		}
		if stringIsSet(condition.State) {
			if _, ok := stringListValues(condition.States); ok {
				diagnostics.AddAttributeError(conditionPath.AtName("states"), "Conflicting State Fields", "Set only one of state or states.")
			}
		}
		if len(condition.ForDuration) > 1 {
			diagnostics.AddAttributeError(conditionPath.AtName("for_duration"), "Too Many Duration Blocks", "Only one for_duration block is supported.")
		}
	}

	for i, action := range model.Actions {
		actionPath := path.Root("action").AtListIndex(i)
		if action.Type.ValueString() == "raw" && !stringIsSet(action.RawYAML) {
			diagnostics.AddAttributeError(actionPath.AtName("raw_yaml"), "Missing Raw Action YAML", "Set raw_yaml when type is raw.")
		}
		if len(action.Target) > 1 {
			diagnostics.AddAttributeError(actionPath.AtName("target"), "Too Many Target Blocks", "Only one target block is supported.")
		}
	}

	return diagnostics
}
