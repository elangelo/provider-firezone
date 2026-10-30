// SPDX-FileCopyrightText: 2026 ONTOFORCE <https://www.ontoforce.com>
//
// SPDX-License-Identifier: Apache-2.0

package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"

	fzprovider "github.com/firezone/terraform-provider-firezone/pkg/provider"

	"github.com/elangelo/provider-firezone/config/firezone"
)

const (
	// TerraformProviderVersion is the version of the Firezone Terraform provider
	// that go.mod resolves to; keep it in step with TERRAFORM_PROVIDER_VERSION.
	TerraformProviderVersion = "0.4.0"

	resourcePrefix = "firezone"
	modulePath     = "github.com/elangelo/provider-firezone"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns provider configuration
func GetProvider() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("firezone.crossplane.io"),
		ujconfig.WithIncludeList(nil),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithTerraformPluginFrameworkProvider(fzprovider.New(TerraformProviderVersion)()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		firezone.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}

// GetProviderNamespaced returns the namespaced provider configuration
func GetProviderNamespaced() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("firezone.m.crossplane.io"),
		ujconfig.WithIncludeList(nil),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithTerraformPluginFrameworkProvider(fzprovider.New(TerraformProviderVersion)()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		),
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "crossplane-system",
		}))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		firezone.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
