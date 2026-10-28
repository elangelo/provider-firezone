// SPDX-FileCopyrightText: 2026 ONTOFORCE <https://www.ontoforce.com>
//
// SPDX-License-Identifier: Apache-2.0

package firezone

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// Configure sets the API group and cross-resource references of the Firezone
// resources. It is shared by the cluster-scoped and namespaced providers.
func Configure(p *ujconfig.Provider) {
	// The API answers within a second, so nothing is gained by running
	// operations asynchronously, and a synchronous create sets the external
	// name in the same reconcile.
	for name := range p.Resources {
		p.AddResourceConfigurator(name, func(r *ujconfig.Resource) {
			r.UseAsync = false
		})
	}

	p.AddResourceConfigurator("firezone_site", func(r *ujconfig.Resource) {
		r.ShortGroup = "network"
		r.Kind = "Site"
	})
	p.AddResourceConfigurator("firezone_gateway", func(r *ujconfig.Resource) {
		r.ShortGroup = "network"
		r.Kind = "Gateway"
		r.References["site_id"] = ujconfig.Reference{TerraformName: "firezone_site"}
	})
	p.AddResourceConfigurator("firezone_resource", func(r *ujconfig.Resource) {
		r.ShortGroup = "network"
		r.Kind = "Resource"
		r.References["site_id"] = ujconfig.Reference{TerraformName: "firezone_site"}
	})
	p.AddResourceConfigurator("firezone_pool_member", func(r *ujconfig.Resource) {
		r.ShortGroup = "network"
		r.Kind = "PoolMember"
		r.References["resource_id"] = ujconfig.Reference{TerraformName: "firezone_resource"}
	})
	p.AddResourceConfigurator("firezone_policy", func(r *ujconfig.Resource) {
		r.ShortGroup = "access"
		r.Kind = "Policy"
		r.References["group_id"] = ujconfig.Reference{TerraformName: "firezone_group"}
		r.References["resource_id"] = ujconfig.Reference{TerraformName: "firezone_resource"}
	})
	p.AddResourceConfigurator("firezone_group", func(r *ujconfig.Resource) {
		r.ShortGroup = "identity"
		r.Kind = "Group"
	})
	p.AddResourceConfigurator("firezone_actor", func(r *ujconfig.Resource) {
		r.ShortGroup = "identity"
		r.Kind = "Actor"
	})
	p.AddResourceConfigurator("firezone_group_membership", func(r *ujconfig.Resource) {
		r.ShortGroup = "identity"
		r.Kind = "GroupMembership"
		r.References["group_id"] = ujconfig.Reference{TerraformName: "firezone_group"}
		r.References["actor_id"] = ujconfig.Reference{TerraformName: "firezone_actor"}
	})
}
