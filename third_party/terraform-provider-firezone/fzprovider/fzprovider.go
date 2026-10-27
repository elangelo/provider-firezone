// Package fzprovider exports the Firezone Terraform provider constructor, which
// upstream keeps in internal/provider, so that upjet can serve it in-process.
package fzprovider

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"

	internal "github.com/firezone/terraform-provider-firezone/internal/provider"
)

// New returns the Firezone Terraform provider at the given version.
func New(version string) provider.Provider {
	return internal.New(version)()
}
