// SPDX-FileCopyrightText: 2026 ONTOFORCE <https://www.ontoforce.com>
// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	policy "github.com/elangelo/provider-firezone/internal/controller/namespaced/access/policy"
	actor "github.com/elangelo/provider-firezone/internal/controller/namespaced/identity/actor"
	group "github.com/elangelo/provider-firezone/internal/controller/namespaced/identity/group"
	groupmembership "github.com/elangelo/provider-firezone/internal/controller/namespaced/identity/groupmembership"
	gateway "github.com/elangelo/provider-firezone/internal/controller/namespaced/network/gateway"
	poolmember "github.com/elangelo/provider-firezone/internal/controller/namespaced/network/poolmember"
	resource "github.com/elangelo/provider-firezone/internal/controller/namespaced/network/resource"
	site "github.com/elangelo/provider-firezone/internal/controller/namespaced/network/site"
	providerconfig "github.com/elangelo/provider-firezone/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		policy.Setup,
		actor.Setup,
		group.Setup,
		groupmembership.Setup,
		gateway.Setup,
		poolmember.Setup,
		resource.Setup,
		site.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		policy.SetupGated,
		actor.SetupGated,
		group.SetupGated,
		groupmembership.SetupGated,
		gateway.SetupGated,
		poolmember.SetupGated,
		resource.SetupGated,
		site.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		policy.SetupWebhookWithManager,
		actor.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		groupmembership.SetupWebhookWithManager,
		gateway.SetupWebhookWithManager,
		poolmember.SetupWebhookWithManager,
		resource.SetupWebhookWithManager,
		site.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
