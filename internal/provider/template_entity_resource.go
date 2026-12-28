package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

var (
	_ resource.Resource                = &templateEntityResource{}
	_ resource.ResourceWithConfigure   = &templateEntityResource{}
	_ resource.ResourceWithImportState = &templateEntityResource{}
)

type templateEntityResource struct {
	client *homeassistant.Client
}

func NewTemplateEntityResource() resource.Resource {
	return &templateEntityResource{}
}

func (r *templateEntityResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_template_entity"
}

func (r *templateEntityResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Home Assistant Template helper config entry. This covers UI Template Helpers, not YAML `template:` blocks.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Home Assistant config entry id.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"entity_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Entity id created by the Template helper, when found in the entity registry.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"template_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Template helper type, for example `sensor`, `binary_sensor`, `switch`, `number`, or `select`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"alarm_control_panel", "binary_sensor", "button", "cover", "device_tracker",
						"event", "fan", "image", "light", "lock", "number", "select", "sensor",
						"switch", "update", "vacuum", "weather",
					),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Template helper name. Home Assistant does not expose this through the Template options flow, so changing it recreates the helper.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"device_id":           schema.StringAttribute{Optional: true, MarkdownDescription: "ID of the device to link the entity to."},
			"device_class":        schema.StringAttribute{Optional: true, MarkdownDescription: "Device class."},
			"state":               schema.StringAttribute{Optional: true, MarkdownDescription: "State template for most helper types."},
			"value_template":      schema.StringAttribute{Optional: true, MarkdownDescription: "State template field used by switch and alarm_control_panel helpers. Use `state` for other types."},
			"availability":        schema.StringAttribute{Optional: true, MarkdownDescription: "Availability template rendered as `advanced_options.availability`."},
			"unit_of_measurement": schema.StringAttribute{Optional: true, MarkdownDescription: "Unit of measurement."},
			"state_class":         schema.StringAttribute{Optional: true, MarkdownDescription: "Sensor state class."},
			"url":                 schema.StringAttribute{Optional: true, MarkdownDescription: "Image URL template."},
			"verify_ssl":          schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether to verify the TLS certificate of the image URL."},
			"position":            schema.StringAttribute{Optional: true, MarkdownDescription: "Cover position template, from 0 to 100."},
			"percentage":          schema.StringAttribute{Optional: true, MarkdownDescription: "Fan speed percentage template."},
			"level":               schema.StringAttribute{Optional: true, MarkdownDescription: "Light brightness template, from 0 to 255."},
			"hs":                  schema.StringAttribute{Optional: true, MarkdownDescription: "Light hue and saturation template."},
			"temperature":         schema.StringAttribute{Optional: true, MarkdownDescription: "Light color temperature or weather temperature template."},
			"code_format":         schema.StringAttribute{Optional: true, MarkdownDescription: "Alarm panel code format, or a lock code format template."},
			"code_arm_required":   schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether arming the alarm panel requires a code."},
			"event_type":          schema.StringAttribute{Optional: true, MarkdownDescription: "Template with the type of the last event."},
			"event_types":         schema.StringAttribute{Optional: true, MarkdownDescription: "Template with the list of supported event types."},
			"options":             schema.StringAttribute{Optional: true, MarkdownDescription: "Template with the list of select options."},
			"in_zones":            schema.StringAttribute{Optional: true, MarkdownDescription: "Template with the zones the tracked device is in."},
			"latitude":            schema.StringAttribute{Optional: true, MarkdownDescription: "Latitude template."},
			"longitude":           schema.StringAttribute{Optional: true, MarkdownDescription: "Longitude template."},
			"location_accuracy":   schema.StringAttribute{Optional: true, MarkdownDescription: "Location accuracy template rendered as `advanced_options.location_accuracy`."},
			"min":                 schema.Float64Attribute{Optional: true, MarkdownDescription: "Minimum number value."},
			"max":                 schema.Float64Attribute{Optional: true, MarkdownDescription: "Maximum number value."},
			"step":                schema.Float64Attribute{Optional: true, MarkdownDescription: "Number step."},
			"speed_count":         schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of fan speeds."},
			"preset_mode":         schema.StringAttribute{Optional: true, MarkdownDescription: "Fan preset mode template."},
			"preset_modes":        templateEntityStringListAttribute("Fan preset modes."),
			"oscillating":         schema.StringAttribute{Optional: true, MarkdownDescription: "Fan oscillating state template."},
			"direction":           schema.StringAttribute{Optional: true, MarkdownDescription: "Fan direction template. Valid rendered values are `forward` and `reverse`."},
			"optimistic":          schema.BoolAttribute{Optional: true, MarkdownDescription: "Fan optimistic mode."},
			"fan_speed":           schema.StringAttribute{Optional: true, MarkdownDescription: "Vacuum fan speed template."},
			"fan_speeds": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Vacuum fan speed names.",
			},
			"installed_version":       schema.StringAttribute{Optional: true, MarkdownDescription: "Installed version template."},
			"latest_version":          schema.StringAttribute{Optional: true, MarkdownDescription: "Latest version template."},
			"in_progress":             schema.StringAttribute{Optional: true, MarkdownDescription: "Template that tells whether the update is in progress."},
			"release_summary":         schema.StringAttribute{Optional: true, MarkdownDescription: "Release summary template."},
			"release_url":             schema.StringAttribute{Optional: true, MarkdownDescription: "Release URL template."},
			"update_title":            schema.StringAttribute{Optional: true, MarkdownDescription: "Template update title. Rendered as Home Assistant option `title`."},
			"update_percentage":       schema.StringAttribute{Optional: true, MarkdownDescription: "Update progress template, from 0 to 100."},
			"backup":                  schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the install action supports a backup."},
			"specific_version":        schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the install action supports a specific version."},
			"condition":               schema.StringAttribute{Optional: true, MarkdownDescription: "Weather condition template."},
			"humidity":                schema.StringAttribute{Optional: true, MarkdownDescription: "Weather humidity template."},
			"temperature_unit":        schema.StringAttribute{Optional: true, MarkdownDescription: "Weather temperature unit."},
			"forecast_daily":          schema.StringAttribute{Optional: true, MarkdownDescription: "Daily forecast template."},
			"forecast_hourly":         schema.StringAttribute{Optional: true, MarkdownDescription: "Hourly forecast template."},
			"turn_on_yaml":            yamlValueAttribute("YAML action/list rendered as `turn_on`."),
			"turn_off_yaml":           yamlValueAttribute("YAML action/list rendered as `turn_off`."),
			"press_yaml":              yamlValueAttribute("YAML action/list rendered as `press`."),
			"set_value_yaml":          yamlValueAttribute("YAML action/list rendered as `set_value`."),
			"select_option_yaml":      yamlValueAttribute("YAML action/list rendered as `select_option`."),
			"open_cover_yaml":         yamlValueAttribute("YAML action/list rendered as `open_cover`."),
			"close_cover_yaml":        yamlValueAttribute("YAML action/list rendered as `close_cover`."),
			"stop_cover_yaml":         yamlValueAttribute("YAML action/list rendered as `stop_cover`."),
			"set_cover_position_yaml": yamlValueAttribute("YAML action/list rendered as `set_cover_position`."),
			"set_percentage_yaml":     yamlValueAttribute("YAML action/list rendered as `set_percentage`."),
			"set_level_yaml":          yamlValueAttribute("YAML action/list rendered as `set_level`."),
			"set_hs_yaml":             yamlValueAttribute("YAML action/list rendered as `set_hs`."),
			"set_temperature_yaml":    yamlValueAttribute("YAML action/list rendered as `set_temperature`."),
			"set_preset_mode_yaml":    yamlValueAttribute("YAML action/list rendered as `set_preset_mode`."),
			"set_oscillating_yaml":    yamlValueAttribute("YAML action/list rendered as `set_oscillating`."),
			"set_direction_yaml":      yamlValueAttribute("YAML action/list rendered as `set_direction`."),
			"lock_yaml":               yamlValueAttribute("YAML action/list rendered as `lock`."),
			"unlock_yaml":             yamlValueAttribute("YAML action/list rendered as `unlock`."),
			"open_yaml":               yamlValueAttribute("YAML action/list rendered as `open`."),
			"disarm_yaml":             yamlValueAttribute("YAML action/list rendered as `disarm`."),
			"arm_away_yaml":           yamlValueAttribute("YAML action/list rendered as `arm_away`."),
			"arm_custom_bypass_yaml":  yamlValueAttribute("YAML action/list rendered as `arm_custom_bypass`."),
			"arm_home_yaml":           yamlValueAttribute("YAML action/list rendered as `arm_home`."),
			"arm_night_yaml":          yamlValueAttribute("YAML action/list rendered as `arm_night`."),
			"arm_vacation_yaml":       yamlValueAttribute("YAML action/list rendered as `arm_vacation`."),
			"trigger_yaml":            yamlValueAttribute("YAML action/list rendered as `trigger`."),
			"install_yaml":            yamlValueAttribute("YAML action/list rendered as `install`."),
			"start_yaml":              yamlValueAttribute("YAML action/list rendered as `start`."),
			"stop_yaml":               yamlValueAttribute("YAML action/list rendered as `stop`."),
			"pause_yaml":              yamlValueAttribute("YAML action/list rendered as `pause`."),
			"return_to_base_yaml":     yamlValueAttribute("YAML action/list rendered as `return_to_base`."),
			"clean_spot_yaml":         yamlValueAttribute("YAML action/list rendered as `clean_spot`."),
			"locate_yaml":             yamlValueAttribute("YAML action/list rendered as `locate`."),
			"set_fan_speed_yaml":      yamlValueAttribute("YAML action/list rendered as `set_fan_speed`."),
			"raw_options_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object merged into the Template helper options before typed fields. Typed fields override matching raw keys.",
			},
		},
	}
}

func (r *templateEntityResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *templateEntityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan templateEntityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	resp.Diagnostics.Append(validateTemplateEntityModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	options, err := renderTemplateEntityOptions(plan, true)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Template Helper Configuration", err.Error())
		return
	}

	flow, err := client.CreateConfigFlow(ctx, "template")
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Template Flow", err.Error())
		return
	}
	defer client.DeleteConfigFlow(ctx, flow.FlowID)

	flow, err = client.SubmitConfigFlow(ctx, flow.FlowID, map[string]any{
		"next_step_id": plan.TemplateType.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Selecting Template Helper Type", err.Error())
		return
	}

	flow, err = client.SubmitConfigFlow(ctx, flow.FlowID, options)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Template Helper", err.Error())
		return
	}
	if flow.Type != "create_entry" || flow.Result == nil || flow.Result.EntryID == "" {
		resp.Diagnostics.AddError("Unexpected Template Flow Result", fmt.Sprintf("Expected create_entry result, got type %q.", flow.Type))
		return
	}

	plan.ID = types.StringValue(flow.Result.EntryID)
	plan.EntityID = r.findEntityID(ctx, flow.Result.EntryID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *templateEntityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state templateEntityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	entryID := state.ID.ValueString()
	entry, err := client.FetchConfigEntry(ctx, entryID)
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Template Helper", err.Error())
		return
	}
	prior := state
	if entry.Domain != "template" {
		resp.Diagnostics.AddError("Unexpected Config Entry Domain", fmt.Sprintf("Config entry %q has domain %q, expected template.", entryID, entry.Domain))
		return
	}

	flow, err := client.CreateOptionsFlow(ctx, entryID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Template Helper Options", err.Error())
		return
	}
	defer client.DeleteOptionsFlow(ctx, flow.FlowID)
	if flow.Type == "form" && flow.StepID != "" {
		if err := applyTemplateOptionsToModel(&state, *entry, flow); err != nil {
			resp.Diagnostics.AddError("Error Decoding Template Helper Options", err.Error())
			return
		}
	}

	preserveTemplateEntityModelStrings(prior, &state)
	state.EntityID = r.findEntityID(ctx, entryID)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *templateEntityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan templateEntityModel
	var state templateEntityModel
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

	resp.Diagnostics.Append(validateTemplateEntityModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.ID.ValueString() != plan.ID.ValueString() {
		resp.Diagnostics.AddError("Changing id Is Not Supported", "Import or recreate the Template helper to change its config entry id.")
		return
	}

	options, err := renderTemplateEntityOptions(plan, false)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Template Helper Configuration", err.Error())
		return
	}

	flow, err := client.CreateOptionsFlow(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Template Helper Options Flow", err.Error())
		return
	}
	defer client.DeleteOptionsFlow(ctx, flow.FlowID)
	if flow.Type != "form" {
		resp.Diagnostics.AddError("Unexpected Template Options Flow Result", fmt.Sprintf("Expected form result, got type %q.", flow.Type))
		return
	}

	flow, err = client.SubmitOptionsFlow(ctx, flow.FlowID, options)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Template Helper", err.Error())
		return
	}
	if flow.Type != "create_entry" {
		resp.Diagnostics.AddError("Unexpected Template Options Flow Result", fmt.Sprintf("Expected create_entry result, got type %q.", flow.Type))
		return
	}

	plan.ID = types.StringValue(state.ID.ValueString())
	plan.EntityID = r.findEntityID(ctx, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *templateEntityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state templateEntityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	if err := client.DeleteConfigEntry(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Template Helper", err.Error())
	}
}

func (r *templateEntityResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	entry, err := client.FetchConfigEntry(ctx, req.ID)
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Template Helper Not Found", fmt.Sprintf("No config entry with id %q exists in Home Assistant.", req.ID))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Template Helper", err.Error())
		return
	}
	if entry.Domain != "template" {
		resp.Diagnostics.AddError("Unexpected Config Entry Domain", fmt.Sprintf("Config entry %q has domain %q, expected template.", req.ID, entry.Domain))
		return
	}

	model := templateEntityModel{ID: types.StringValue(req.ID)}
	flow, err := client.CreateOptionsFlow(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Template Helper Options", err.Error())
		return
	}
	defer client.DeleteOptionsFlow(ctx, flow.FlowID)
	if err := applyTemplateOptionsToModel(&model, *entry, flow); err != nil {
		resp.Diagnostics.AddError("Error Importing Template Helper", err.Error())
		return
	}
	model.EntityID = r.findEntityID(ctx, req.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *templateEntityResource) configuredClient() (*homeassistant.Client, error) {
	if r.client == nil {
		return nil, errors.New("provider is not configured")
	}
	return r.client, nil
}

func (r *templateEntityResource) findEntityID(ctx context.Context, entryID string) types.String {
	if r.client == nil || entryID == "" {
		return types.StringNull()
	}
	entries, err := r.client.ListEntityRegistry(ctx)
	if err != nil {
		return types.StringNull()
	}
	for _, entry := range entries {
		if entry.ConfigEntryID == entryID {
			return types.StringValue(entry.EntityID)
		}
	}
	return types.StringNull()
}

func yamlValueAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: description,
	}
}

func templateEntityStringListAttribute(description string) schema.ListAttribute {
	return schema.ListAttribute{
		Optional:            true,
		ElementType:         types.StringType,
		MarkdownDescription: description,
		Validators: []validator.List{
			listvalidator.SizeAtLeast(1),
		},
	}
}

func importTemplateEntityState(ctx context.Context, resp *resource.ImportStateResponse, id string) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
