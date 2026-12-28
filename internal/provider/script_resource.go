package provider

import (
	"context"
	"errors"
	"fmt"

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
	_ resource.Resource                = &scriptResource{}
	_ resource.ResourceWithConfigure   = &scriptResource{}
	_ resource.ResourceWithImportState = &scriptResource{}
)

type scriptResource struct {
	client *homeassistant.Client
}

func NewScriptResource() resource.Resource {
	return &scriptResource{}
}

func (r *scriptResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_script"
}

func (r *scriptResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Home Assistant script through the config script REST API. Sequence action fields mirror `homeassistant_automation` action blocks; YAML escape hatches cover advanced Home Assistant structures.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Resource identifier. Equal to `script_id`.",
			},
			"script_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Stable Home Assistant script id. This is used in `/api/config/script/config/{id}` and becomes the script entity slug.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"alias": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Human-readable script name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Script description.",
			},
			"icon": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Script icon, for example `mdi:script-text-play`.",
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
			"variables_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object rendered as top-level script `variables`.",
			},
			"fields_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object rendered as top-level script `fields`.",
			},
			"raw_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "YAML object merged into the generated script. Typed attributes override keys from this object.",
			},
		},
		Blocks: map[string]schema.Block{
			"sequence": automationActionBlock(),
		},
	}
}

func (r *scriptResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *scriptResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scriptModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	resp.Diagnostics.Append(validateScriptModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := renderScriptConfig(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Script Configuration", err.Error())
		return
	}

	scriptID := plan.ScriptID.ValueString()
	_, err = client.FetchScriptConfig(ctx, scriptID)
	if err == nil {
		resp.Diagnostics.AddError(
			"Script Already Exists",
			fmt.Sprintf("Script with script_id %q already exists. Import it with `terraform import ... %s` before managing it.", scriptID, scriptID),
		)
		return
	}
	if !errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Error Reading Script", err.Error())
		return
	}

	if err := client.SaveScriptConfig(ctx, scriptID, config); err != nil {
		resp.Diagnostics.AddError("Error Saving Script", err.Error())
		return
	}

	plan.ID = types.StringValue(scriptID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *scriptResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scriptModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	scriptID := state.ScriptID.ValueString()
	config, err := client.FetchScriptConfig(ctx, scriptID)
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Script", err.Error())
		return
	}

	remoteState, err := scriptModelFromConfig(scriptID, config)
	if err != nil {
		resp.Diagnostics.AddError("Error Decoding Script", err.Error())
		return
	}
	preserveScriptModelStrings(state, &remoteState)
	resp.Diagnostics.Append(resp.State.Set(ctx, remoteState)...)
}

func (r *scriptResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scriptModel
	var state scriptModel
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

	resp.Diagnostics.Append(validateScriptModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.ScriptID.ValueString() != plan.ScriptID.ValueString() {
		resp.Diagnostics.AddError("Changing script_id Is Not Supported", "Recreate or import the script to change script_id.")
		return
	}

	config, err := renderScriptConfig(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Script Configuration", err.Error())
		return
	}
	if err := client.SaveScriptConfig(ctx, plan.ScriptID.ValueString(), config); err != nil {
		resp.Diagnostics.AddError("Error Saving Script", err.Error())
		return
	}

	plan.ID = types.StringValue(plan.ScriptID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *scriptResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scriptModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	if err := client.DeleteScriptConfig(ctx, state.ScriptID.ValueString()); err != nil && !errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Script", err.Error())
	}
}

func (r *scriptResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	config, err := client.FetchScriptConfig(ctx, req.ID)
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Script Not Found", fmt.Sprintf("No script with script_id %q exists in Home Assistant.", req.ID))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Script", err.Error())
		return
	}

	state, err := scriptModelFromConfig(req.ID, config)
	if err != nil {
		resp.Diagnostics.AddError("Error Importing Script", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *scriptResource) configuredClient() (*homeassistant.Client, error) {
	if r.client == nil {
		return nil, errors.New("provider is not configured")
	}
	return r.client, nil
}

func validateScriptModel(model scriptModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if !stringIsSet(model.RawYAML) && len(model.Sequence) == 0 {
		diagnostics.AddAttributeError(path.Root("sequence"), "Missing Script Sequence", "Set at least one sequence block or use raw_yaml.")
	}
	for i, action := range model.Sequence {
		actionPath := path.Root("sequence").AtListIndex(i)
		if action.Type.ValueString() == "raw" && !stringIsSet(action.RawYAML) {
			diagnostics.AddAttributeError(actionPath.AtName("raw_yaml"), "Missing Raw Sequence YAML", "Set raw_yaml when type is raw.")
		}
		if len(action.Target) > 1 {
			diagnostics.AddAttributeError(actionPath.AtName("target"), "Too Many Target Blocks", "Only one target block is supported.")
		}
	}
	return diagnostics
}
