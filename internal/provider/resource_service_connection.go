package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewPowerPlatformServiceConnectionResource() resource.Resource {
	return &powerPlatformServiceConnectionResource{}
}

type powerPlatformServiceConnectionResource struct {
	client *adoClient
}

type powerPlatformServiceConnectionModel struct {
	ID        types.String `tfsdk:"id"`
	ProjectID types.String `tfsdk:"project_id"`

	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`

	// Power Platform specifics
	EnvironmentURL types.String `tfsdk:"environment_url"` // Often required by tasks
	TenantID       types.String `tfsdk:"tenant_id"`
	ClientID       types.String `tfsdk:"client_id"`
	ClientSecret   types.String `tfsdk:"client_secret"`

	// Optional: allow overriding the service endpoint type; default is "powerplatform-spn"
	Type types.String `tfsdk:"type"`
}

func (r *powerPlatformServiceConnectionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_connection"
}

func (r *powerPlatformServiceConnectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Creates an Azure DevOps Service Connection (Service Endpoint) of type powerplatform-spn using Azure DevOps REST API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Service endpoint ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_id": schema.StringAttribute{
				Required:    true,
				Description: "Azure DevOps project ID (GUID).",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(8),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Service connection name.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Service connection description.",
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Service endpoint type. Defaults to powerplatform-spn.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"environment_url": schema.StringAttribute{
				Required:    true,
				Description: "Power Platform environment URL (e.g. https://org.crmX.dynamics.com).",
			},
			"tenant_id": schema.StringAttribute{
				Required:    true,
				Description: "Azure AD tenant ID (GUID).",
			},
			"client_id": schema.StringAttribute{
				Required:    true,
				Description: "Azure AD application (client) ID (GUID).",
			},
			"client_secret": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "Azure AD application client secret (write-only).",
				PlanModifiers: []planmodifier.String{
					// You cannot read it back from ADO; keep prior state to avoid perpetual diffs.
					stringplanmodifier.UseStateForUnknown(),
					// If you prefer: require replacement on change:
					// stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *powerPlatformServiceConnectionResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*providerData).client
}

func (r *powerPlatformServiceConnectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan powerPlatformServiceConnectionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	typ := plan.Type.ValueString()
	if typ == "" {
		typ = "powerplatform-spn"
	}

	payload := map[string]any{
		"name": plan.Name.ValueString(),
		"type": typ,
		"url":  plan.EnvironmentURL.ValueString(),
		"authorization": map[string]any{
			"scheme": "None",
			"parameters": map[string]string{
				"tenantid":      plan.TenantID.ValueString(),
				"applicationId": plan.ClientID.ValueString(),
				"clientSecret":  plan.ClientSecret.ValueString(),
			},
		},
		"serviceEndpointProjectReferences": []map[string]any{
			{
				"projectReference": map[string]any{
					"id": plan.ProjectID.ValueString(),
				},
				"description": plan.Description.ValueString(),
				"name":        plan.Name.ValueString(),
			},
		},
	}

	// Create
	b, _, err := r.client.do(ctx, "POST", "/_apis/serviceendpoint/endpoints?api-version=7.1", payload)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create service connection", err.Error())
		return
	}

	var created struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(b, &created); err != nil {
		resp.Diagnostics.AddError("Failed to parse create response", err.Error())
		return
	}

	plan.ID = types.StringValue(created.ID)
	plan.Type = types.StringValue(typ)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *powerPlatformServiceConnectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state powerPlatformServiceConnectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectID := state.ProjectID.ValueString()
	id := state.ID.ValueString()
	b, _, err := r.client.do(ctx, "GET", fmt.Sprintf("/%s/_apis/serviceendpoint/endpoints/%s?api-version=7.1", projectID, id), nil)
	if err != nil {
		// If the endpoint is gone, drop from state.
		resp.State.RemoveResource(ctx)
		return
	}

	// We only read back fields that are stable; secret is not returned.
	var got struct {
		ID                               string `json:"id"`
		Name                             string `json:"name"`
		Type                             string `json:"type"`
		URL                              string `json:"url"`
		ServiceEndpointProjectReferences []struct {
			//Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"serviceEndpointProjectReferences"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		resp.Diagnostics.AddError("Failed to parse read response", err.Error())
		return
	}

	state.ID = types.StringValue(got.ID)
	state.Name = types.StringValue(got.Name)
	state.Description = types.StringValue(got.ServiceEndpointProjectReferences[0].Description)
	state.Type = types.StringValue(got.Type)
	state.EnvironmentURL = types.StringValue(got.URL)

	// Preserve tenant/client/client_secret from state (ADO may not return them).

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *powerPlatformServiceConnectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan powerPlatformServiceConnectionModel
	var state powerPlatformServiceConnectionModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectID := state.ProjectID.ValueString()
	id := state.ID.ValueString()
	typ := plan.Type.ValueString()
	if typ == "" {
		typ = "powerplatform-spn"
	}

	// ADO update is typically PUT with full payload.
	// Since secrets are write-only, if client_secret is unknown in plan, reuse from state.
	secret := plan.ClientSecret.ValueString()
	if plan.ClientSecret.IsUnknown() || secret == "" {
		secret = state.ClientSecret.ValueString()
	}

	payload := map[string]any{
		"id":   id,
		"name": plan.Name.ValueString(),
		"type": typ,
		"url":  plan.EnvironmentURL.ValueString(),
		"authorization": map[string]any{
			"scheme": "None",
			"parameters": map[string]string{
				"tenantid":      plan.TenantID.ValueString(),
				"applicationId": plan.ClientID.ValueString(),
				"clientSecret":  plan.ClientSecret.ValueString(),
			},
		},
		"serviceEndpointProjectReferences": []map[string]any{
			{
				"projectReference": map[string]any{
					"id": plan.ProjectID.ValueString(),
				},
				"description": plan.Description.ValueString(),
				"name":        plan.Name.ValueString(),
			},
		},
	}

	_, _, err := r.client.do(ctx, "PUT", fmt.Sprintf("/%s/_apis/serviceendpoint/endpoints/%s?api-version=7.1", projectID, id), payload)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update service connection", err.Error())
		return
	}

	plan.ID = types.StringValue(id)
	plan.Type = types.StringValue(typ)
	plan.ClientSecret = types.StringValue(secret) // keep in state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *powerPlatformServiceConnectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state powerPlatformServiceConnectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectID := state.ProjectID.ValueString()
	id := state.ID.ValueString()
	_, _, err := r.client.do(ctx, "DELETE", fmt.Sprintf("/_apis/serviceendpoint/endpoints/%s?projectIds=%s&api-version=7.1", id, projectID), nil)
	if err != nil {
		// If delete fails because it's already gone, remove from state anyway.
		resp.State.RemoveResource(ctx)
		return
	}

	resp.State.RemoveResource(ctx)
}
