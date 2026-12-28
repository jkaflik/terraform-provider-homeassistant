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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
	"gopkg.in/yaml.v3"
)

var (
	_ resource.Resource                = &lovelaceDashboardResource{}
	_ resource.ResourceWithConfigure   = &lovelaceDashboardResource{}
	_ resource.ResourceWithImportState = &lovelaceDashboardResource{}
)

type lovelaceDashboardResource struct {
	client *homeassistant.Client
}

type lovelaceDashboardModel struct {
	ID            types.String        `tfsdk:"id"`
	DashboardID   types.String        `tfsdk:"dashboard_id"`
	URLPath       types.String        `tfsdk:"url_path"`
	Title         types.String        `tfsdk:"title"`
	Icon          types.String        `tfsdk:"icon"`
	ShowInSidebar types.Bool          `tfsdk:"show_in_sidebar"`
	RequireAdmin  types.Bool          `tfsdk:"require_admin"`
	ConfigYAML    types.String        `tfsdk:"config_yaml"`
	Views         []lovelaceViewModel `tfsdk:"view"`
}

type lovelaceViewModel struct {
	Title                 types.String `tfsdk:"title"`
	Path                  types.String `tfsdk:"path"`
	Icon                  types.String `tfsdk:"icon"`
	Type                  types.String `tfsdk:"type"`
	Theme                 types.String `tfsdk:"theme"`
	Visible               types.Bool   `tfsdk:"visible"`
	Subview               types.Bool   `tfsdk:"subview"`
	BackPath              types.String `tfsdk:"back_path"`
	MaxColumns            types.Int64  `tfsdk:"max_columns"`
	DenseSectionPlacement types.Bool   `tfsdk:"dense_section_placement"`
	TopMargin             types.Bool   `tfsdk:"top_margin"`
	SectionsYAML          types.String `tfsdk:"sections_yaml"`
	CardsYAML             types.String `tfsdk:"cards_yaml"`
	BadgesYAML            types.String `tfsdk:"badges_yaml"`
	RawYAML               types.String `tfsdk:"raw_yaml"`
}

func NewLovelaceDashboardResource() resource.Resource {
	return &lovelaceDashboardResource{}
}

func (r *lovelaceDashboardResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lovelace_dashboard"
}

func (r *lovelaceDashboardResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Home Assistant Lovelace storage dashboard through the WebSocket API. Views are typed; cards, sections, and badges can be supplied as YAML fragments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Resource identifier. Equal to `url_path`.",
			},
			"dashboard_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Home Assistant dashboard identifier.",
			},
			"url_path": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Dashboard URL path, for example `energy-usage`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"title": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Dashboard title shown in Home Assistant.",
			},
			"icon": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Material Design icon, for example `mdi:window-shutter`.",
			},
			"show_in_sidebar": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether to show the dashboard in the Home Assistant sidebar.",
			},
			"require_admin": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether the dashboard requires administrator access.",
			},
			"config_yaml": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Full Lovelace dashboard YAML config. Use this for strategy or other dashboard configs that are not modeled as typed views. Cannot be combined with `view` blocks.",
			},
		},
		Blocks: map[string]schema.Block{
			"view": schema.ListNestedBlock{
				MarkdownDescription: "Typed Lovelace view. Use YAML fragments for sections, cards, badges, or extra raw view fields.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"title": schema.StringAttribute{Optional: true, MarkdownDescription: "View title."},
						"path":  schema.StringAttribute{Optional: true, MarkdownDescription: "View URL path."},
						"icon":  schema.StringAttribute{Optional: true, MarkdownDescription: "Material Design icon."},
						"type":  schema.StringAttribute{Optional: true, MarkdownDescription: "View type, for example `sections`, `masonry`, `sidebar` or `panel`."},
						"theme": schema.StringAttribute{Optional: true, MarkdownDescription: "Theme name."},
						"visible": schema.BoolAttribute{
							Optional:            true,
							MarkdownDescription: "Simple boolean visibility. Use `raw_yaml` for advanced per-user visibility rules.",
						},
						"subview":                 schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether the view is a subview, which is hidden from the navigation."},
						"back_path":               schema.StringAttribute{Optional: true, MarkdownDescription: "Path opened by the back button of a subview."},
						"max_columns":             schema.Int64Attribute{Optional: true, MarkdownDescription: "Maximum number of columns in a `sections` view."},
						"dense_section_placement": schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether to fill gaps between sections in a `sections` view."},
						"top_margin":              schema.BoolAttribute{Optional: true, MarkdownDescription: "Whether to add a margin above the view."},
						"sections_yaml": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "YAML list of Lovelace sections, or an object with a `sections` key.",
						},
						"cards_yaml": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "YAML list of Lovelace cards, or an object with a `cards` key.",
						},
						"badges_yaml": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "YAML list of Lovelace badges, or an object with a `badges` key.",
						},
						"raw_yaml": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "YAML object merged into the generated view. Typed attributes override keys from this object.",
						},
					},
				},
			},
		},
	}
}

func (r *lovelaceDashboardResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *lovelaceDashboardResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan lovelaceDashboardModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(validateDashboardModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := renderLovelaceConfig(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Lovelace Configuration", err.Error())
		return
	}

	dashboard, err := r.findDashboard(ctx, plan.URLPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Dashboards", err.Error())
		return
	}
	if dashboard != nil {
		resp.Diagnostics.AddError(
			"Dashboard Already Exists",
			fmt.Sprintf("Dashboard with url_path %q already exists. Import it with `terraform import ... %s` before managing it.", plan.URLPath.ValueString(), plan.URLPath.ValueString()),
		)
		return
	}

	dashboard, err = r.client.CreateDashboard(ctx, homeassistant.CreateDashboardInput{
		URLPath:       plan.URLPath.ValueString(),
		Title:         plan.Title.ValueString(),
		Icon:          stringValue(plan.Icon),
		ShowInSidebar: plan.ShowInSidebar.ValueBool(),
		RequireAdmin:  plan.RequireAdmin.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Dashboard", err.Error())
		return
	}

	if err := r.client.SaveLovelaceConfig(ctx, plan.URLPath.ValueString(), config); err != nil {
		resp.Diagnostics.AddError("Error Saving Lovelace Config", err.Error())
		return
	}

	plan.ID = types.StringValue(plan.URLPath.ValueString())
	plan.DashboardID = types.StringValue(dashboard.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *lovelaceDashboardResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state lovelaceDashboardModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dashboard, err := r.findDashboard(ctx, state.URLPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Dashboards", err.Error())
		return
	}
	if dashboard == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.ID = types.StringValue(state.URLPath.ValueString())
	state.DashboardID = types.StringValue(dashboard.ID)
	state.Title = types.StringValue(dashboard.Title)
	if dashboard.Icon == "" {
		state.Icon = types.StringNull()
	} else {
		state.Icon = types.StringValue(dashboard.Icon)
	}
	state.ShowInSidebar = types.BoolValue(dashboard.ShowInSidebar)
	state.RequireAdmin = types.BoolValue(dashboard.RequireAdmin)
	if !state.ConfigYAML.IsNull() && !state.ConfigYAML.IsUnknown() && state.ConfigYAML.ValueString() != "" {
		config, err := r.client.FetchLovelaceConfig(ctx, state.URLPath.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Lovelace Config", err.Error())
			return
		}
		configYAML, err := marshalYAMLString(config)
		if err != nil {
			resp.Diagnostics.AddError("Error Encoding Lovelace Config", err.Error())
			return
		}
		state.ConfigYAML = types.StringValue(configYAML)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *lovelaceDashboardResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan lovelaceDashboardModel
	var state lovelaceDashboardModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(validateDashboardModel(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := renderLovelaceConfig(plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Lovelace Configuration", err.Error())
		return
	}

	dashboard, err := r.findDashboard(ctx, state.URLPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Dashboards", err.Error())
		return
	}
	if dashboard == nil {
		resp.Diagnostics.AddError("Dashboard Not Found", "The dashboard no longer exists in Home Assistant. Recreate it with terraform apply.")
		return
	}

	if state.URLPath.ValueString() != plan.URLPath.ValueString() {
		resp.Diagnostics.AddError("Changing url_path Is Not Supported", "Import or recreate the dashboard to change url_path.")
		return
	}

	updated, err := r.client.UpdateDashboard(ctx, dashboard.ID, homeassistant.UpdateDashboardInput{
		Title:         plan.Title.ValueString(),
		Icon:          stringValue(plan.Icon),
		ShowInSidebar: plan.ShowInSidebar.ValueBool(),
		RequireAdmin:  plan.RequireAdmin.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Dashboard", err.Error())
		return
	}

	if err := r.client.SaveLovelaceConfig(ctx, plan.URLPath.ValueString(), config); err != nil {
		resp.Diagnostics.AddError("Error Saving Lovelace Config", err.Error())
		return
	}

	plan.ID = types.StringValue(plan.URLPath.ValueString())
	plan.DashboardID = types.StringValue(updated.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *lovelaceDashboardResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state lovelaceDashboardModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dashboard, err := r.findDashboard(ctx, state.URLPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Dashboards", err.Error())
		return
	}
	if dashboard == nil {
		return
	}

	if err := r.client.DeleteLovelaceConfig(ctx, state.URLPath.ValueString()); err != nil {
		resp.Diagnostics.AddWarning("Error Deleting Lovelace Config", err.Error())
	}
	if err := r.client.DeleteDashboard(ctx, dashboard.ID); err != nil {
		resp.Diagnostics.AddError("Error Deleting Dashboard", err.Error())
	}
}

func (r *lovelaceDashboardResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	dashboard, err := r.findDashboard(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Dashboards", err.Error())
		return
	}
	if dashboard == nil {
		resp.Diagnostics.AddError("Dashboard Not Found", fmt.Sprintf("No dashboard with url_path %q exists in Home Assistant.", req.ID))
		return
	}

	config, err := r.client.FetchLovelaceConfig(ctx, dashboard.URLPath)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Lovelace Config", err.Error())
		return
	}

	state := lovelaceDashboardModel{
		ID:            types.StringValue(dashboard.URLPath),
		DashboardID:   types.StringValue(dashboard.ID),
		URLPath:       types.StringValue(dashboard.URLPath),
		Title:         types.StringValue(dashboard.Title),
		ShowInSidebar: types.BoolValue(dashboard.ShowInSidebar),
		RequireAdmin:  types.BoolValue(dashboard.RequireAdmin),
	}
	if dashboard.Icon == "" {
		state.Icon = types.StringNull()
	} else {
		state.Icon = types.StringValue(dashboard.Icon)
	}

	views, ok := config["views"].([]any)
	if ok {
		viewModels, err := lovelaceViewModelsFromConfig(views)
		if err != nil {
			resp.Diagnostics.AddError("Error Importing Lovelace Views", err.Error())
			return
		}
		state.Views = viewModels
		state.ConfigYAML = types.StringNull()
	} else {
		configYAML, err := marshalYAMLString(config)
		if err != nil {
			resp.Diagnostics.AddError("Error Encoding Lovelace Config", err.Error())
			return
		}
		state.ConfigYAML = types.StringValue(configYAML)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *lovelaceDashboardResource) findDashboard(ctx context.Context, urlPath string) (*homeassistant.Dashboard, error) {
	if r.client == nil {
		return nil, errors.New("provider is not configured")
	}

	dashboards, err := r.client.ListDashboards(ctx)
	if err != nil {
		return nil, err
	}

	for _, dashboard := range dashboards {
		if dashboard.URLPath == urlPath {
			return &dashboard, nil
		}
	}

	return nil, nil
}

func validateDashboardModel(model lovelaceDashboardModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	configYAMLSet := !model.ConfigYAML.IsNull() && !model.ConfigYAML.IsUnknown() && model.ConfigYAML.ValueString() != ""
	if !configYAMLSet && len(model.Views) == 0 {
		diagnostics.AddAttributeError(path.Root("view"), "Missing Lovelace Configuration", "Set at least one view block or config_yaml.")
	}
	if configYAMLSet && len(model.Views) > 0 {
		diagnostics.AddAttributeError(path.Root("config_yaml"), "Conflicting Lovelace Configuration", "config_yaml cannot be combined with view blocks.")
	}

	for i, view := range model.Views {
		viewPath := path.Root("view").AtListIndex(i)
		if !view.SectionsYAML.IsNull() && !view.SectionsYAML.IsUnknown() && view.SectionsYAML.ValueString() != "" && !view.Type.IsNull() && view.Type.ValueString() != "sections" {
			diagnostics.AddAttributeError(viewPath.AtName("sections_yaml"), "sections_yaml Requires Sections View", "Use type = \"sections\" when sections_yaml is set.")
		}
	}

	return diagnostics
}

func stringValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func marshalYAMLString(value any) (string, error) {
	data, err := yaml.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func lovelaceViewModelsFromConfig(views []any) ([]lovelaceViewModel, error) {
	result := make([]lovelaceViewModel, 0, len(views))
	for i, viewAny := range views {
		view, ok := viewAny.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("view[%d] is %T, expected object", i, viewAny)
		}

		model := lovelaceViewModel{}
		setOptionalString := func(key string, target *types.String) {
			if value, ok := view[key].(string); ok && value != "" {
				*target = types.StringValue(value)
			} else {
				*target = types.StringNull()
			}
		}
		setOptionalBool := func(key string, target *types.Bool) {
			if value, ok := view[key].(bool); ok {
				*target = types.BoolValue(value)
			} else {
				*target = types.BoolNull()
			}
		}
		setOptionalInt := func(key string, target *types.Int64) {
			switch value := view[key].(type) {
			case int:
				*target = types.Int64Value(int64(value))
			case int64:
				*target = types.Int64Value(value)
			case float64:
				if value == float64(int64(value)) {
					*target = types.Int64Value(int64(value))
				} else {
					*target = types.Int64Null()
				}
			default:
				*target = types.Int64Null()
			}
		}

		setOptionalString("title", &model.Title)
		setOptionalString("path", &model.Path)
		setOptionalString("icon", &model.Icon)
		setOptionalString("type", &model.Type)
		setOptionalString("theme", &model.Theme)
		setOptionalBool("visible", &model.Visible)
		setOptionalBool("subview", &model.Subview)
		setOptionalString("back_path", &model.BackPath)
		setOptionalInt("max_columns", &model.MaxColumns)
		setOptionalBool("dense_section_placement", &model.DenseSectionPlacement)
		setOptionalBool("top_margin", &model.TopMargin)

		if sections, ok := view["sections"]; ok {
			sectionsYAML, err := marshalYAMLString(sections)
			if err != nil {
				return nil, fmt.Errorf("view[%d].sections: %w", i, err)
			}
			model.SectionsYAML = types.StringValue(sectionsYAML)
		} else {
			model.SectionsYAML = types.StringNull()
		}
		if cards, ok := view["cards"]; ok {
			cardsYAML, err := marshalYAMLString(cards)
			if err != nil {
				return nil, fmt.Errorf("view[%d].cards: %w", i, err)
			}
			model.CardsYAML = types.StringValue(cardsYAML)
		} else {
			model.CardsYAML = types.StringNull()
		}
		if badges, ok := view["badges"]; ok {
			badgesYAML, err := marshalYAMLString(badges)
			if err != nil {
				return nil, fmt.Errorf("view[%d].badges: %w", i, err)
			}
			model.BadgesYAML = types.StringValue(badgesYAML)
		} else {
			model.BadgesYAML = types.StringNull()
		}

		raw := map[string]any{}
		known := map[string]bool{
			"title": true, "path": true, "icon": true, "type": true, "theme": true,
			"visible": true, "subview": true, "back_path": true, "max_columns": true,
			"dense_section_placement": true, "top_margin": true,
			"sections": true, "cards": true, "badges": true,
		}
		for key, value := range view {
			if !known[key] {
				raw[key] = value
			}
		}
		if len(raw) > 0 {
			rawYAML, err := marshalYAMLString(raw)
			if err != nil {
				return nil, fmt.Errorf("view[%d].raw: %w", i, err)
			}
			model.RawYAML = types.StringValue(rawYAML)
		} else {
			model.RawYAML = types.StringNull()
		}

		result = append(result, model)
	}

	return result, nil
}
