package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jkaflik/terraform-provider-homeassistant/internal/homeassistant"
)

var _ provider.Provider = &HomeAssistantProvider{}

type HomeAssistantProvider struct {
	version string
}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &HomeAssistantProvider{version: version}
	}
}

func (p *HomeAssistantProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "homeassistant"
	resp.Version = p.version
}

func (p *HomeAssistantProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Home Assistant automations, scripts, dashboards and helpers with Terraform.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Home Assistant base URL, for example `https://hass.example.com`. Can also be set with `HOMEASSISTANT_ENDPOINT`.",
			},
			"token": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Home Assistant long-lived access token. Can also be set with `HOMEASSISTANT_TOKEN`.",
			},
		},
	}
}

func (p *HomeAssistantProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := os.Getenv("HOMEASSISTANT_ENDPOINT")
	if !config.Endpoint.IsNull() && !config.Endpoint.IsUnknown() {
		endpoint = config.Endpoint.ValueString()
	}
	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing Home Assistant Endpoint",
			"Set the endpoint provider attribute or HOMEASSISTANT_ENDPOINT.",
		)
	}

	token := os.Getenv("HOMEASSISTANT_TOKEN")
	if !config.Token.IsNull() && !config.Token.IsUnknown() {
		token = config.Token.ValueString()
	}
	if token == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing Home Assistant Token",
			"Set the token provider attribute or HOMEASSISTANT_TOKEN.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	client := homeassistant.NewClient(endpoint, token)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *HomeAssistantProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAutomationResource,
		NewCounterResource,
		NewHistoryStatsResource,
		NewInputBooleanResource,
		NewInputButtonResource,
		NewInputDatetimeResource,
		NewInputNumberResource,
		NewInputSelectResource,
		NewInputTextResource,
		NewLovelaceDashboardResource,
		NewScheduleResource,
		NewScriptResource,
		NewTemplateEntityResource,
		NewTimerResource,
	}
}

func (p *HomeAssistantProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return nil
}
