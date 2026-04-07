package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type providerModel struct {
	OrgURL types.String `tfsdk:"org_service_url"`
	PAT    types.String `tfsdk:"personal_access_token"`
}

type adoPowerPlatformProvider struct {
	version string
}

func (p *adoPowerPlatformProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "azdopowerplatform"
	resp.Version = p.version
}

func (p *adoPowerPlatformProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"org_service_url": schema.StringAttribute{
				Required:    true,
				Description: "Azure DevOps organization URL, e.g. https://dev.azure.com/yourorg",
			},
			"personal_access_token": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "Azure DevOps Personal Access Token (PAT). Needs permission to manage service connections.",
			},
		},
	}
}

type providerData struct {
	client *adoClient
}

func (p *adoPowerPlatformProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.OrgURL.IsUnknown() || config.PAT.IsUnknown() || config.OrgURL.IsNull() || config.PAT.IsNull() {
		resp.Diagnostics.AddError("Invalid provider configuration", "org_service_url and personal_access_token must be set")
		return
	}

	pd := &providerData{
		client: newADOClient(config.OrgURL.ValueString(), config.PAT.ValueString()),
	}
	resp.ResourceData = pd
	resp.DataSourceData = pd
}

func (p *adoPowerPlatformProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewPowerPlatformServiceConnectionResource,
	}
}

func (p *adoPowerPlatformProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &adoPowerPlatformProvider{
			version: version,
		}
	}
}
