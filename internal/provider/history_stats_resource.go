package provider

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

var (
	_ resource.Resource                = &historyStatsResource{}
	_ resource.ResourceWithConfigure   = &historyStatsResource{}
	_ resource.ResourceWithImportState = &historyStatsResource{}
)

type historyStatsResource struct {
	client *homeassistant.Client
}

func NewHistoryStatsResource() resource.Resource {
	return &historyStatsResource{}
}

func (r *historyStatsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_history_stats"
}

func (r *historyStatsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	requiresReplace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Home Assistant History Stats helper through its config entry flow.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Home Assistant config entry ID."},
			"entity_id":        schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, MarkdownDescription: "Entity ID created by the helper."},
			"name":             schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}, PlanModifiers: requiresReplace, MarkdownDescription: "Helper name. Changing it recreates the helper."},
			"source_entity_id": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}, PlanModifiers: requiresReplace, MarkdownDescription: "Entity whose history is measured. Changing it recreates the helper."},
			"states": schema.ListAttribute{
				Required: true, ElementType: types.StringType,
				MarkdownDescription: "States to measure. Changing them recreates the helper.",
				Validators:          []validator.List{listvalidator.SizeAtLeast(1)},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Statistic type: `time`, `ratio` or `count`. Changing it recreates the helper.",
				Validators:          []validator.String{stringvalidator.OneOf("time", "ratio", "count")},
				PlanModifiers:       requiresReplace,
			},
			"start": schema.StringAttribute{Optional: true, MarkdownDescription: "Period start template."},
			"end":   schema.StringAttribute{Optional: true, MarkdownDescription: "Period end template."},
			"state_class": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Sensor state class: `measurement` or `total_increasing`.",
				Validators:          []validator.String{stringvalidator.OneOf("measurement", "total_increasing")},
			},
		},
		Blocks: map[string]schema.Block{
			"duration":           historyStatsDurationBlock("Rolling period duration. Set exactly two of start, end, and duration."),
			"min_state_duration": historyStatsDurationBlock("Minimum source-state duration included in the statistic."),
		},
	}
}

func historyStatsDurationBlock(description string) schema.Block {
	attributes := map[string]schema.Attribute{}
	for _, name := range []string{"days", "hours", "minutes", "seconds", "milliseconds"} {
		attributes[name] = schema.Int64Attribute{Optional: true, MarkdownDescription: "Number of " + name + ".", Validators: []validator.Int64{int64validator.AtLeast(0)}}
	}
	return schema.ListNestedBlock{
		MarkdownDescription: description,
		Validators:          []validator.List{listvalidator.SizeAtMost(1)},
		NestedObject:        schema.NestedBlockObject{Attributes: attributes},
	}
}

func (r *historyStatsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*homeassistant.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *homeassistant.Client, got: %T.", req.ProviderData))
		return
	}
	r.client = client
}

func (r *historyStatsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan historyStatsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(validateHistoryStatsModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	flow, err := client.CreateConfigFlow(ctx, "history_stats")
	if err != nil {
		resp.Diagnostics.AddError("Error Creating History Stats Flow", err.Error())
		return
	}
	defer client.DeleteConfigFlow(ctx, flow.FlowID)
	for _, submission := range []struct {
		step string
		data map[string]any
	}{
		{"user", renderHistoryStatsSetup(plan)},
		{"state", renderHistoryStatsState(plan)},
		{"options", renderHistoryStatsOptions(plan)},
	} {
		if flow.Type != "form" || flow.StepID != submission.step {
			resp.Diagnostics.AddError("Unexpected History Stats Flow Result", fmt.Sprintf("Expected %q form, got type %q step %q.", submission.step, flow.Type, flow.StepID))
			return
		}
		flow, err = client.SubmitConfigFlow(ctx, flow.FlowID, submission.data)
		if err != nil {
			resp.Diagnostics.AddError("Error Creating History Stats Helper", err.Error())
			return
		}
	}
	if flow.Type != "create_entry" || flow.Result == nil || flow.Result.EntryID == "" {
		resp.Diagnostics.AddError("Unexpected History Stats Flow Result", fmt.Sprintf("Expected create_entry result, got type %q.", flow.Type))
		return
	}
	plan.ID = types.StringValue(flow.Result.EntryID)
	plan.EntityID = r.waitForEntityID(ctx, flow.Result.EntryID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *historyStatsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state historyStatsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}
	entry, err := client.FetchConfigEntry(ctx, state.ID.ValueString())
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading History Stats Helper", err.Error())
		return
	}
	if entry.Domain != "history_stats" {
		resp.Diagnostics.AddError("Unexpected Config Entry Domain", fmt.Sprintf("Config entry %q has domain %q, expected history_stats.", state.ID.ValueString(), entry.Domain))
		return
	}
	flow, err := client.CreateOptionsFlow(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading History Stats Options", err.Error())
		return
	}
	defer client.DeleteOptionsFlow(ctx, flow.FlowID)
	if err := applyHistoryStatsOptionsToModel(&state, *entry, flow); err != nil {
		resp.Diagnostics.AddError("Error Decoding History Stats Options", err.Error())
		return
	}
	state.EntityID = r.findEntityID(ctx, entry.EntryID)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *historyStatsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan historyStatsModel
	var state historyStatsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(validateHistoryStatsModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}
	flow, err := client.CreateOptionsFlow(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Creating History Stats Options Flow", err.Error())
		return
	}
	defer client.DeleteOptionsFlow(ctx, flow.FlowID)
	flow, err = client.SubmitOptionsFlow(ctx, flow.FlowID, renderHistoryStatsOptions(plan))
	if err != nil {
		resp.Diagnostics.AddError("Error Updating History Stats Helper", err.Error())
		return
	}
	if flow.Type != "create_entry" {
		resp.Diagnostics.AddError("Unexpected History Stats Options Flow Result", fmt.Sprintf("Expected create_entry result, got type %q.", flow.Type))
		return
	}
	plan.ID = state.ID
	plan.EntityID = r.findEntityID(ctx, state.ID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *historyStatsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state historyStatsModel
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
		resp.Diagnostics.AddError("Error Deleting History Stats Helper", err.Error())
	}
}

func (r *historyStatsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}
	entry, err := client.FetchConfigEntry(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading History Stats Helper", err.Error())
		return
	}
	if entry.Domain != "history_stats" {
		resp.Diagnostics.AddError("Unexpected Config Entry Domain", fmt.Sprintf("Config entry %q has domain %q, expected history_stats.", req.ID, entry.Domain))
		return
	}
	flow, err := client.CreateOptionsFlow(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading History Stats Options", err.Error())
		return
	}
	defer client.DeleteOptionsFlow(ctx, flow.FlowID)
	model := historyStatsModel{ID: types.StringValue(req.ID)}
	if err := applyHistoryStatsOptionsToModel(&model, *entry, flow); err != nil {
		resp.Diagnostics.AddError("Error Importing History Stats Helper", err.Error())
		return
	}
	model.EntityID = r.findEntityID(ctx, req.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *historyStatsResource) configuredClient() (*homeassistant.Client, error) {
	if r.client == nil {
		return nil, errors.New("provider is not configured")
	}
	return r.client, nil
}

func (r *historyStatsResource) findEntityID(ctx context.Context, entryID string) types.String {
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

func (r *historyStatsResource) waitForEntityID(ctx context.Context, entryID string) types.String {
	for range 20 {
		entityID := r.findEntityID(ctx, entryID)
		if !entityID.IsNull() {
			return entityID
		}
		select {
		case <-ctx.Done():
			return types.StringNull()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return types.StringNull()
}
