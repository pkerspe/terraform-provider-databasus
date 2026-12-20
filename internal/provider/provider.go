// Copyright (c) KerspeP
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	_ "embed"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pkerspe/terraform-provider-databasus/internal/client"
)

// Ensure DatabasusProvider satisfies various provider interfaces.
var _ provider.Provider = &DatabasusProvider{}

// DatabasusProvider defines the provider implementation.
type DatabasusProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
	token   string
	mu      sync.Mutex
}

// DatabasusProviderModel describes the provider data model.
type DatabasusProviderModel struct {
	BaseUrl   types.String `tfsdk:"baseurl"`
	Email     types.String `tfsdk:"email"`
	Password  types.String `tfsdk:"password"`
	VerifySsl types.Bool   `tfsdk:"verify_ssl"`
}

func (p *DatabasusProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "databasus"
	resp.Version = p.version
}

//go:embed provider.md
var providerMarkdown string

func (p *DatabasusProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: providerMarkdown,
		Attributes: map[string]schema.Attribute{
			"baseurl": schema.StringAttribute{
				MarkdownDescription: "The REST API base URL from the Databasus instance e.g. https://youserver.local/api/v1",
				Required:            true,
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "The email (username) of the user to be used for executing requests against the Databasus REST API. Must be a user with admin Role.",
				Required:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "The password of the user",
				Required:            true,
			},
			"verify_ssl": schema.BoolAttribute{
				MarkdownDescription: "Whether to verify the TLS certificate of the Databasus instance. Should be set to false if using a self-signed certificate.",
				Optional:            true,
			},
		},
	}
}

func (p *DatabasusProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config DatabasusProviderModel

	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := client.NewDatabasusClient(config.BaseUrl.ValueString(), p.getToken(ctx, req, resp), config.VerifySsl.ValueBool())

	resp.DataSourceData = client
	resp.ResourceData = client
}

// a function to get a token and use provider instance specific caching to avoid multiple token requests
// during the the same terraform run and avoid invalid tokens in parallel runs
// due to re-requesting of tokens during multiple calls to the configure function of the provider.
func (p *DatabasusProvider) getToken(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) string {
	var config DatabasusProviderModel

	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return ""
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.token != "" {
		return p.token
	}

	token, err := client.GetJWT(config.BaseUrl.ValueString(), config.Email.ValueString(), config.Password.ValueString(), config.VerifySsl.ValueBool())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Authenticate",
			"Databasus rejected the configured credentials or the sign-in response could not be processed: "+err.Error(),
		)
		return ""
	}

	p.token = token
	return token
}

func (p *DatabasusProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewWorkspaceResource,
		NewUsersSettingsResource,
		NewStorageS3Resource,
		NewStorageLocalResource,
		NewDatabasePostgresqlResource,
		NewNotifierWebhookResource,
		NewBackupConfigResource,
		NewDatabaseMariaDbResource,
		NewDatabaseMySqlResource,
		NewDatabaseMongoDbResource,
		NewHealthCheckConfigResource,
	}
}

func (p *DatabasusProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewWorkspaceDataSource,
		NewWorkspaceByNameDataSource,
		NewAllWorkspacesDataSource,
		NewUsersSettingsDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &DatabasusProvider{
			version: version,
		}
	}
}
