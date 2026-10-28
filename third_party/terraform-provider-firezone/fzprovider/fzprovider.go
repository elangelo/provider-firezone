// Package fzprovider exports the Firezone provider for programs that serve it
// in-process instead of running the provider binary, such as Crossplane
// providers generated with upjet. The implementation stays in
// internal/provider.
package fzprovider

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"

	internal "github.com/firezone/terraform-provider-firezone/internal/provider"
)

// New returns a factory for the Firezone provider at the given version, the
// same one main serves.
func New(version string) func() provider.Provider {
	return internal.New(version)
}
