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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

type storageHelperDefinition struct {
	domain              string
	markdownDescription string
	schema              func() schema.Schema
	newModel            func() storageHelperModel
	render              func(storageHelperModel) (map[string]any, error)
	apply               func(storageHelperModel, map[string]any) error
}

type storageHelperResource struct {
	client     *homeassistant.Client
	definition storageHelperDefinition
}

type storageHelperModel interface {
	helperID() string
	setHelperID(string)
	setEntityID(string)
}

var _ resource.ResourceWithUpgradeState = (*storageHelperResource)(nil)

func NewInputBooleanResource() resource.Resource {
	return &storageHelperResource{definition: inputBooleanDefinition()}
}

func NewInputNumberResource() resource.Resource {
	return &storageHelperResource{definition: inputNumberDefinition()}
}

func NewInputDatetimeResource() resource.Resource {
	return &storageHelperResource{definition: inputDatetimeDefinition()}
}

func NewInputTextResource() resource.Resource {
	return &storageHelperResource{definition: inputTextDefinition()}
}

func NewInputSelectResource() resource.Resource {
	return &storageHelperResource{definition: inputSelectDefinition()}
}

func NewInputButtonResource() resource.Resource {
	return &storageHelperResource{definition: inputButtonDefinition()}
}

func NewCounterResource() resource.Resource {
	return &storageHelperResource{definition: counterDefinition()}
}

func NewTimerResource() resource.Resource {
	return &storageHelperResource{definition: timerDefinition()}
}

func NewScheduleResource() resource.Resource {
	return &storageHelperResource{definition: scheduleDefinition()}
}

func (r *storageHelperResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.definition.domain
}

func (r *storageHelperResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.definition.schema()
	resp.Schema.Version = 1
}

func (r *storageHelperResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	priorSchema := r.definition.priorSchema()
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &priorSchema,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				model := r.definition.newModel()
				resp.Diagnostics.Append(req.State.Get(ctx, model)...)
				if resp.Diagnostics.HasError() {
					return
				}

				clearStorageHelperInitial(model)
				resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			},
		},
	}
}

func (d storageHelperDefinition) priorSchema() schema.Schema {
	prior := d.schema()
	switch initial := prior.Attributes["initial"].(type) {
	case schema.BoolAttribute:
		initial.WriteOnly = false
		prior.Attributes["initial"] = initial
	case schema.Float64Attribute:
		initial.WriteOnly = false
		prior.Attributes["initial"] = initial
	case schema.Int64Attribute:
		initial.WriteOnly = false
		prior.Attributes["initial"] = initial
	case schema.StringAttribute:
		initial.WriteOnly = false
		prior.Attributes["initial"] = initial
	}
	return prior
}

func clearStorageHelperInitial(model storageHelperModel) {
	switch model := model.(type) {
	case *inputBooleanModel:
		model.Initial = types.BoolNull()
	case *inputNumberModel:
		model.Initial = types.Float64Null()
	case *inputDatetimeModel:
		model.Initial = types.StringNull()
	case *inputTextModel:
		model.Initial = types.StringNull()
	case *inputSelectModel:
		model.Initial = types.StringNull()
	case *counterModel:
		model.Initial = types.Int64Null()
	}
}

func (r *storageHelperResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *storageHelperResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	model := r.definition.newModel()
	config := r.definition.newModel()
	resp.Diagnostics.Append(req.Plan.Get(ctx, model)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	payload, err := r.definition.renderCreate(model, config)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Helper Configuration", err.Error())
		return
	}

	created, err := client.CreateHelper(ctx, r.definition.domain, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Helper", err.Error())
		return
	}
	if err := r.definition.apply(model, created); err != nil {
		resp.Diagnostics.AddError("Error Decoding Helper", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (d storageHelperDefinition) renderCreate(plan, config storageHelperModel) (map[string]any, error) {
	payload, err := d.render(plan)
	if err != nil {
		return nil, err
	}
	configPayload, err := d.render(config)
	if err != nil {
		return nil, err
	}

	if initial, ok := configPayload["initial"]; ok {
		payload["initial"] = initial
	} else {
		delete(payload, "initial")
	}
	return payload, nil
}

func (r *storageHelperResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	model := r.definition.newModel()
	resp.Diagnostics.Append(req.State.Get(ctx, model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	helper, err := r.findHelper(ctx, client, model.helperID())
	if errors.Is(err, homeassistant.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Helper", err.Error())
		return
	}
	if err := r.definition.apply(model, helper); err != nil {
		resp.Diagnostics.AddError("Error Decoding Helper", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *storageHelperResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := r.definition.newModel()
	state := r.definition.newModel()
	resp.Diagnostics.Append(req.Plan.Get(ctx, plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	payload, err := r.definition.renderUpdate(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Helper Configuration", err.Error())
		return
	}

	updated, err := client.UpdateHelper(ctx, r.definition.domain, state.helperID(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Helper", err.Error())
		return
	}
	if err := r.definition.apply(plan, updated); err != nil {
		resp.Diagnostics.AddError("Error Decoding Helper", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (d storageHelperDefinition) renderUpdate(model storageHelperModel) (map[string]any, error) {
	payload, err := d.render(model)
	if err != nil {
		return nil, err
	}

	delete(payload, "initial")
	return payload, nil
}

func (r *storageHelperResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	model := r.definition.newModel()
	resp.Diagnostics.Append(req.State.Get(ctx, model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := r.configuredClient()
	if err != nil {
		resp.Diagnostics.AddError("Provider Not Configured", err.Error())
		return
	}

	if err := client.DeleteHelper(ctx, r.definition.domain, model.helperID()); err != nil && !errors.Is(err, homeassistant.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Helper", err.Error())
	}
}

func (r *storageHelperResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *storageHelperResource) configuredClient() (*homeassistant.Client, error) {
	if r.client == nil {
		return nil, errors.New("provider is not configured")
	}
	return r.client, nil
}

func (r *storageHelperResource) findHelper(ctx context.Context, client *homeassistant.Client, helperID string) (map[string]any, error) {
	helpers, err := client.ListHelpers(ctx, r.definition.domain)
	if err != nil {
		return nil, err
	}
	for _, helper := range helpers {
		id, _ := stringFromAny(helper["id"])
		if id == helperID {
			return helper, nil
		}
	}
	return nil, homeassistant.ErrNotFound
}

func commonHelperAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Home Assistant helper id.",
		},
		"entity_id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Home Assistant entity id for this helper.",
		},
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Helper name.",
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
			},
		},
		"icon": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Material Design icon, for example `mdi:toggle-switch`.",
		},
	}
}

func mergeAttributes(base map[string]schema.Attribute, extra map[string]schema.Attribute) map[string]schema.Attribute {
	merged := map[string]schema.Attribute{}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

func setHelperIdentity(model storageHelperModel, domain string, item map[string]any) {
	if id, ok := stringFromAny(item["id"]); ok {
		model.setHelperID(id)
		model.setEntityID(domain + "." + id)
	}
}

func helperBasePayload(name, icon types.String) map[string]any {
	payload := map[string]any{}
	addString(payload, "name", name)
	addString(payload, "icon", icon)
	return payload
}

func setStringAttr(target *types.String, item map[string]any, key string) {
	if value, ok := stringFromAny(item[key]); ok {
		*target = types.StringValue(value)
		return
	}
	*target = types.StringNull()
}

func setBoolAttr(target *types.Bool, item map[string]any, key string) {
	if value, ok := item[key].(bool); ok {
		*target = types.BoolValue(value)
		return
	}
	*target = types.BoolNull()
}

func setFloatAttr(target *types.Float64, item map[string]any, key string) {
	var value types.Float64
	setFloatFromAny(item, key, &value)
	if value.IsNull() {
		*target = types.Float64Null()
		return
	}
	*target = value
}

func setIntAttr(target *types.Int64, item map[string]any, key string) {
	var value types.Int64
	setIntFromAny(item, key, &value)
	if value.IsNull() {
		*target = types.Int64Null()
		return
	}
	*target = value
}

type inputBooleanModel struct {
	ID       types.String `tfsdk:"id"`
	EntityID types.String `tfsdk:"entity_id"`
	Name     types.String `tfsdk:"name"`
	Icon     types.String `tfsdk:"icon"`
	Initial  types.Bool   `tfsdk:"initial"`
}

func (m *inputBooleanModel) helperID() string      { return m.ID.ValueString() }
func (m *inputBooleanModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *inputBooleanModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func inputBooleanDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "input_boolean",
		markdownDescription: "Manages a Home Assistant input_boolean helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant input_boolean helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"initial": schema.BoolAttribute{Optional: true, WriteOnly: true, MarkdownDescription: "Value used only when creating the helper. If omitted, Home Assistant restores the previous state."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &inputBooleanModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*inputBooleanModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addBool(payload, "initial", m.Initial)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*inputBooleanModel)
			setHelperIdentity(m, "input_boolean", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			return nil
		},
	}
}

type inputNumberModel struct {
	ID                types.String  `tfsdk:"id"`
	EntityID          types.String  `tfsdk:"entity_id"`
	Name              types.String  `tfsdk:"name"`
	Icon              types.String  `tfsdk:"icon"`
	Initial           types.Float64 `tfsdk:"initial"`
	Min               types.Float64 `tfsdk:"min"`
	Max               types.Float64 `tfsdk:"max"`
	Step              types.Float64 `tfsdk:"step"`
	Mode              types.String  `tfsdk:"mode"`
	UnitOfMeasurement types.String  `tfsdk:"unit_of_measurement"`
}

func (m *inputNumberModel) helperID() string      { return m.ID.ValueString() }
func (m *inputNumberModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *inputNumberModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func inputNumberDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "input_number",
		markdownDescription: "Manages a Home Assistant input_number helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant input_number helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"initial":             schema.Float64Attribute{Optional: true, WriteOnly: true, MarkdownDescription: "Value used only when creating the helper. If omitted, Home Assistant restores the previous state."},
					"min":                 schema.Float64Attribute{Required: true, MarkdownDescription: "Minimum value."},
					"max":                 schema.Float64Attribute{Required: true, MarkdownDescription: "Maximum value."},
					"step":                schema.Float64Attribute{Optional: true, Computed: true, Default: float64default.StaticFloat64(1), MarkdownDescription: "Step size. Defaults to `1`."},
					"mode":                schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("slider"), Validators: []validator.String{stringvalidator.OneOf("box", "slider")}, MarkdownDescription: "Display mode: `slider` or `box`. Defaults to `slider`."},
					"unit_of_measurement": schema.StringAttribute{Optional: true, MarkdownDescription: "Unit of measurement."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &inputNumberModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*inputNumberModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addFloat(payload, "initial", m.Initial)
			addFloat(payload, "min", m.Min)
			addFloat(payload, "max", m.Max)
			addFloat(payload, "step", m.Step)
			addString(payload, "mode", m.Mode)
			addString(payload, "unit_of_measurement", m.UnitOfMeasurement)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*inputNumberModel)
			setHelperIdentity(m, "input_number", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			setFloatAttr(&m.Min, item, "min")
			setFloatAttr(&m.Max, item, "max")
			setFloatAttr(&m.Step, item, "step")
			setStringAttr(&m.Mode, item, "mode")
			setStringAttr(&m.UnitOfMeasurement, item, "unit_of_measurement")
			return nil
		},
	}
}

type inputDatetimeModel struct {
	ID       types.String `tfsdk:"id"`
	EntityID types.String `tfsdk:"entity_id"`
	Name     types.String `tfsdk:"name"`
	Icon     types.String `tfsdk:"icon"`
	Initial  types.String `tfsdk:"initial"`
	HasDate  types.Bool   `tfsdk:"has_date"`
	HasTime  types.Bool   `tfsdk:"has_time"`
}

func (m *inputDatetimeModel) helperID() string      { return m.ID.ValueString() }
func (m *inputDatetimeModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *inputDatetimeModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func inputDatetimeDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "input_datetime",
		markdownDescription: "Manages a Home Assistant input_datetime helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant input_datetime helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"initial":  schema.StringAttribute{Optional: true, WriteOnly: true, MarkdownDescription: "Date/time value used only when creating the helper."},
					"has_date": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), MarkdownDescription: "Whether the helper stores a date. Defaults to `true`."},
					"has_time": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), MarkdownDescription: "Whether the helper stores a time. Defaults to `false`."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &inputDatetimeModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*inputDatetimeModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addString(payload, "initial", m.Initial)
			addBool(payload, "has_date", m.HasDate)
			addBool(payload, "has_time", m.HasTime)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*inputDatetimeModel)
			setHelperIdentity(m, "input_datetime", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			setBoolAttr(&m.HasDate, item, "has_date")
			setBoolAttr(&m.HasTime, item, "has_time")
			return nil
		},
	}
}

type inputTextModel struct {
	ID                types.String `tfsdk:"id"`
	EntityID          types.String `tfsdk:"entity_id"`
	Name              types.String `tfsdk:"name"`
	Icon              types.String `tfsdk:"icon"`
	Initial           types.String `tfsdk:"initial"`
	MinLength         types.Int64  `tfsdk:"min_length"`
	MaxLength         types.Int64  `tfsdk:"max_length"`
	Pattern           types.String `tfsdk:"pattern"`
	Mode              types.String `tfsdk:"mode"`
	UnitOfMeasurement types.String `tfsdk:"unit_of_measurement"`
}

func (m *inputTextModel) helperID() string      { return m.ID.ValueString() }
func (m *inputTextModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *inputTextModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func inputTextDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "input_text",
		markdownDescription: "Manages a Home Assistant input_text helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant input_text helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"initial":             schema.StringAttribute{Optional: true, WriteOnly: true, MarkdownDescription: "Value used only when creating the helper."},
					"min_length":          schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), MarkdownDescription: "Minimum text length. Defaults to `0`."},
					"max_length":          schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(100), MarkdownDescription: "Maximum text length. Defaults to `100`."},
					"pattern":             schema.StringAttribute{Optional: true, MarkdownDescription: "Regular expression the text must match."},
					"mode":                schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("text"), Validators: []validator.String{stringvalidator.OneOf("text", "password")}, MarkdownDescription: "Display mode: `text` or `password`. Defaults to `text`."},
					"unit_of_measurement": schema.StringAttribute{Optional: true, MarkdownDescription: "Unit of measurement."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &inputTextModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*inputTextModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addString(payload, "initial", m.Initial)
			addInt(payload, "min", m.MinLength)
			addInt(payload, "max", m.MaxLength)
			addString(payload, "pattern", m.Pattern)
			addString(payload, "mode", m.Mode)
			addString(payload, "unit_of_measurement", m.UnitOfMeasurement)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*inputTextModel)
			setHelperIdentity(m, "input_text", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			setIntAttr(&m.MinLength, item, "min")
			setIntAttr(&m.MaxLength, item, "max")
			setStringAttr(&m.Pattern, item, "pattern")
			setStringAttr(&m.Mode, item, "mode")
			setStringAttr(&m.UnitOfMeasurement, item, "unit_of_measurement")
			return nil
		},
	}
}

type inputSelectModel struct {
	ID       types.String `tfsdk:"id"`
	EntityID types.String `tfsdk:"entity_id"`
	Name     types.String `tfsdk:"name"`
	Icon     types.String `tfsdk:"icon"`
	Initial  types.String `tfsdk:"initial"`
	Options  types.List   `tfsdk:"options"`
}

func (m *inputSelectModel) helperID() string      { return m.ID.ValueString() }
func (m *inputSelectModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *inputSelectModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func inputSelectDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "input_select",
		markdownDescription: "Manages a Home Assistant input_select helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant input_select helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"initial": schema.StringAttribute{Optional: true, WriteOnly: true, MarkdownDescription: "Value used only when creating the helper."},
					"options": schema.ListAttribute{Required: true, ElementType: types.StringType, Validators: []validator.List{listvalidator.SizeAtLeast(1)}, MarkdownDescription: "Available options."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &inputSelectModel{Options: stringListNull()} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*inputSelectModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addString(payload, "initial", m.Initial)
			addStringList(payload, "options", m.Options)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*inputSelectModel)
			setHelperIdentity(m, "input_select", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			m.Options = stringListNull()
			setListFromAny(item, "options", &m.Options)
			return nil
		},
	}
}

type inputButtonModel struct {
	ID       types.String `tfsdk:"id"`
	EntityID types.String `tfsdk:"entity_id"`
	Name     types.String `tfsdk:"name"`
	Icon     types.String `tfsdk:"icon"`
}

func (m *inputButtonModel) helperID() string      { return m.ID.ValueString() }
func (m *inputButtonModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *inputButtonModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func inputButtonDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "input_button",
		markdownDescription: "Manages a Home Assistant input_button helper.",
		schema: func() schema.Schema {
			return schema.Schema{MarkdownDescription: "Manages a Home Assistant input_button helper.", Attributes: commonHelperAttributes()}
		},
		newModel: func() storageHelperModel { return &inputButtonModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*inputButtonModel)
			return helperBasePayload(m.Name, m.Icon), nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*inputButtonModel)
			setHelperIdentity(m, "input_button", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			return nil
		},
	}
}

type counterModel struct {
	ID       types.String `tfsdk:"id"`
	EntityID types.String `tfsdk:"entity_id"`
	Name     types.String `tfsdk:"name"`
	Icon     types.String `tfsdk:"icon"`
	Initial  types.Int64  `tfsdk:"initial"`
	Restore  types.Bool   `tfsdk:"restore"`
	Minimum  types.Int64  `tfsdk:"minimum"`
	Maximum  types.Int64  `tfsdk:"maximum"`
	Step     types.Int64  `tfsdk:"step"`
}

func (m *counterModel) helperID() string      { return m.ID.ValueString() }
func (m *counterModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *counterModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func counterDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "counter",
		markdownDescription: "Manages a Home Assistant counter helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant counter helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"initial": schema.Int64Attribute{Optional: true, WriteOnly: true, MarkdownDescription: "Value used only when creating the helper."},
					"restore": schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether to restore the last value after a restart."},
					"minimum": schema.Int64Attribute{Optional: true, MarkdownDescription: "Minimum value."},
					"maximum": schema.Int64Attribute{Optional: true, MarkdownDescription: "Maximum value."},
					"step":    schema.Int64Attribute{Optional: true, MarkdownDescription: "Step size."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &counterModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*counterModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addInt(payload, "initial", m.Initial)
			addBool(payload, "restore", m.Restore)
			addInt(payload, "minimum", m.Minimum)
			addInt(payload, "maximum", m.Maximum)
			addInt(payload, "step", m.Step)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*counterModel)
			setHelperIdentity(m, "counter", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			setBoolAttr(&m.Restore, item, "restore")
			setIntAttr(&m.Minimum, item, "minimum")
			setIntAttr(&m.Maximum, item, "maximum")
			setIntAttr(&m.Step, item, "step")
			return nil
		},
	}
}

type timerModel struct {
	ID       types.String `tfsdk:"id"`
	EntityID types.String `tfsdk:"entity_id"`
	Name     types.String `tfsdk:"name"`
	Icon     types.String `tfsdk:"icon"`
	Duration types.String `tfsdk:"duration"`
	Restore  types.Bool   `tfsdk:"restore"`
}

func (m *timerModel) helperID() string      { return m.ID.ValueString() }
func (m *timerModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *timerModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func timerDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "timer",
		markdownDescription: "Manages a Home Assistant timer helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant timer helper.",
				Attributes: mergeAttributes(commonHelperAttributes(), map[string]schema.Attribute{
					"duration": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("00:00:00"), MarkdownDescription: "Default duration, for example `00:10:00`. Defaults to `00:00:00`."},
					"restore":  schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), MarkdownDescription: "Whether to restore an active timer after a restart. Defaults to `false`."},
				}),
			}
		},
		newModel: func() storageHelperModel { return &timerModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*timerModel)
			payload := helperBasePayload(m.Name, m.Icon)
			addString(payload, "duration", m.Duration)
			addBool(payload, "restore", m.Restore)
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*timerModel)
			setHelperIdentity(m, "timer", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			setStringAttr(&m.Duration, item, "duration")
			setBoolAttr(&m.Restore, item, "restore")
			return nil
		},
	}
}

type scheduleModel struct {
	ID        types.String         `tfsdk:"id"`
	EntityID  types.String         `tfsdk:"entity_id"`
	Name      types.String         `tfsdk:"name"`
	Icon      types.String         `tfsdk:"icon"`
	Sunday    []scheduleBlockModel `tfsdk:"sunday"`
	Monday    []scheduleBlockModel `tfsdk:"monday"`
	Tuesday   []scheduleBlockModel `tfsdk:"tuesday"`
	Wednesday []scheduleBlockModel `tfsdk:"wednesday"`
	Thursday  []scheduleBlockModel `tfsdk:"thursday"`
	Friday    []scheduleBlockModel `tfsdk:"friday"`
	Saturday  []scheduleBlockModel `tfsdk:"saturday"`
}

type scheduleBlockModel struct {
	From     types.String `tfsdk:"from"`
	To       types.String `tfsdk:"to"`
	DataYAML types.String `tfsdk:"data_yaml"`
}

func (m *scheduleModel) helperID() string      { return m.ID.ValueString() }
func (m *scheduleModel) setHelperID(id string) { m.ID = types.StringValue(id) }
func (m *scheduleModel) setEntityID(id string) { m.EntityID = types.StringValue(id) }

func scheduleDefinition() storageHelperDefinition {
	return storageHelperDefinition{
		domain:              "schedule",
		markdownDescription: "Manages a Home Assistant schedule helper.",
		schema: func() schema.Schema {
			return schema.Schema{
				MarkdownDescription: "Manages a Home Assistant schedule helper.",
				Attributes:          commonHelperAttributes(),
				Blocks: map[string]schema.Block{
					"sunday":    scheduleDayBlock(),
					"monday":    scheduleDayBlock(),
					"tuesday":   scheduleDayBlock(),
					"wednesday": scheduleDayBlock(),
					"thursday":  scheduleDayBlock(),
					"friday":    scheduleDayBlock(),
					"saturday":  scheduleDayBlock(),
				},
			}
		},
		newModel: func() storageHelperModel { return &scheduleModel{} },
		render: func(model storageHelperModel) (map[string]any, error) {
			m := model.(*scheduleModel)
			payload := helperBasePayload(m.Name, m.Icon)
			for _, day := range scheduleDays(m) {
				blocks, err := renderScheduleBlocks(day.blocks)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", day.name, err)
				}
				payload[day.name] = blocks
			}
			return payload, nil
		},
		apply: func(model storageHelperModel, item map[string]any) error {
			m := model.(*scheduleModel)
			setHelperIdentity(m, "schedule", item)
			setStringAttr(&m.Name, item, "name")
			setStringAttr(&m.Icon, item, "icon")
			m.Sunday = scheduleBlocksFromAny(item["sunday"])
			m.Monday = scheduleBlocksFromAny(item["monday"])
			m.Tuesday = scheduleBlocksFromAny(item["tuesday"])
			m.Wednesday = scheduleBlocksFromAny(item["wednesday"])
			m.Thursday = scheduleBlocksFromAny(item["thursday"])
			m.Friday = scheduleBlocksFromAny(item["friday"])
			m.Saturday = scheduleBlocksFromAny(item["saturday"])
			return nil
		},
	}
}

func scheduleDayBlock() schema.Block {
	return schema.ListNestedBlock{
		MarkdownDescription: "Schedule time range for this weekday.",
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"from":      schema.StringAttribute{Required: true, MarkdownDescription: "Start time, for example `08:00` or `08:00:00`."},
				"to":        schema.StringAttribute{Required: true, MarkdownDescription: "End time, for example `17:00` or `24:00`."},
				"data_yaml": schema.StringAttribute{Optional: true, MarkdownDescription: "YAML object with custom attributes applied while this block is active."},
			},
		},
	}
}

type scheduleDay struct {
	name   string
	blocks []scheduleBlockModel
}

func scheduleDays(model *scheduleModel) []scheduleDay {
	return []scheduleDay{
		{"sunday", model.Sunday},
		{"monday", model.Monday},
		{"tuesday", model.Tuesday},
		{"wednesday", model.Wednesday},
		{"thursday", model.Thursday},
		{"friday", model.Friday},
		{"saturday", model.Saturday},
	}
}

func renderScheduleBlocks(blocks []scheduleBlockModel) ([]any, error) {
	rendered := make([]any, 0, len(blocks))
	for i, block := range blocks {
		item := map[string]any{
			"from": block.From.ValueString(),
			"to":   block.To.ValueString(),
		}
		if stringIsSet(block.DataYAML) {
			data, err := parseYAMLObject(block.DataYAML.ValueString())
			if err != nil {
				return nil, fmt.Errorf("block[%d].data_yaml: %w", i, err)
			}
			item["data"] = data
		}
		rendered = append(rendered, item)
	}
	return rendered, nil
}

func scheduleBlocksFromAny(value any) []scheduleBlockModel {
	items := listFromAny(value)
	blocks := make([]scheduleBlockModel, 0, len(items))
	for _, item := range items {
		config, ok := item.(map[string]any)
		if !ok {
			continue
		}
		block := scheduleBlockModel{}
		setStringFromAny(config, "from", &block.From)
		setStringFromAny(config, "to", &block.To)
		setYAMLFromAny(config, "data", &block.DataYAML)
		blocks = append(blocks, block)
	}
	return blocks
}
