// SPDX-FileCopyrightText: 2026 ONTOFORCE <https://www.ontoforce.com>
//
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// ExternalNameConfigs contains all external name configurations for this
// provider.
var ExternalNameConfigs = map[string]config.ExternalName{
	"firezone_site":             firezoneID(),
	"firezone_gateway":          firezoneID(),
	"firezone_resource":         firezoneID(),
	"firezone_policy":           firezoneID(),
	"firezone_group":            firezoneID(),
	"firezone_group_membership": firezoneID(),
	"firezone_actor":            firezoneID(),
	"firezone_pool_member":      firezoneID(),
}

// firezoneID names a resource by the ID the Firezone API assigns. Before the
// resource exists, the Terraform provider answers a read with an "ID must not be
// empty" error rather than an empty state, so that error means not found.
func firezoneID() config.ExternalName {
	e := config.IdentifierFromProvider
	// Upjet asks this on every read, also a successful one, so it must only
	// answer true when that error is actually there.
	e.IsNotFoundDiagnosticFn = func(diags []*tfprotov6.Diagnostic) bool {
		found := false
		for _, d := range diags {
			if d.Severity != tfprotov6.DiagnosticSeverityError {
				continue
			}
			if !strings.HasSuffix(d.Detail, "ID must not be empty") {
				return false
			}
			found = true
		}
		return found
	}
	return e
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs and sets the version of those resources to v1beta1
// assuming they will be tested.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
