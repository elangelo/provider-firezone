# provider-firezone: prototype status

A Crossplane provider for [Firezone](https://www.firezone.dev), generated with
[upjet](https://github.com/crossplane/upjet) from Firezone's official
[Terraform provider](https://github.com/firezone/terraform-provider-firezone)
(v0.3.0, Plugin Framework). The Terraform provider runs in-process; there is no
Terraform CLI at runtime.

## What works (tested 2026-10-27, kind + a throwaway Firezone account)

| Check | Result |
| --- | --- |
| Create a Site, Group, DNS Resource and a Policy linking them, by Kubernetes references (`app-access.yaml`) | All four Synced and Ready; IDs recorded as external names |
| Change a field in Kubernetes | In Firezone within seconds |
| Change the same field in Firezone directly | Reverted by the next drift check (55 s with `--poll=1m`) |
| Delete the objects in Kubernetes | Gone from Firezone |

Kinds, each cluster-scoped (`*.firezone.crossplane.io`) and namespaced
(`*.firezone.m.crossplane.io`):

- `network`: Site, Gateway, Resource, PoolMember
- `access`: Policy
- `identity`: Group, Actor, GroupMembership

Gateway, Actor, GroupMembership and PoolMember are generated but not tested yet.

## Deviations from the upjet template

- `go.mod` replaces the Terraform provider with `.work/terraform-provider-firezone`,
  which `make vendor` builds from the released module plus
  `hack/fzprovider.go.txt` as `fzprovider/`, exporting `internal/provider.New`.
  Upstream keeps the constructor internal, so no other module can import it;
  once firezone/terraform-provider-firezone#21 is released, drop the `replace`,
  the `fzprovider.module` make target and the file.
- Credentials (`internal/clients/firezone.go`): JSON with `token` and optional
  `endpoint`. The endpoint defaults to `https://rest-api.firezone.dev`, because
  the Terraform provider has no default. 429s are retried up to 10 times
  (account rate limit: burst of about 20, then one request per second).
- Every resource uses the Firezone ID as external name. Before an object exists,
  the Terraform provider answers a read with "ID must not be empty" instead of an
  empty state; `config/external_name.go` treats only that error as not found.
- Operations are synchronous (`UseAsync = false`); the API is fast enough.

## Known gaps before production

- A resolved reference is kept: if a referenced object is recreated with a new
  ID, objects pointing at it keep the old ID until the reference is cleared.
- No CI yet: building and pushing the package (`make build`, `publish-provider-package.yml`)
  to a registry, and an install example.
- Untested kinds above; no uptest end-to-end tests.
- Importing existing objects: start with `managementPolicies: ["Observe"]`
  and the Firezone ID as `crossplane.io/external-name`.
- The Terraform provider is below 1.0 and v0.3.0 already broke `firezone_policy`;
  each upgrade means bumping the `require` in `go.mod`,
  `TERRAFORM_PROVIDER_VERSION` and `config.TerraformProviderVersion`, then
  `make vendor generate`.

## Running it locally

Generation and builds run in the `golang:1.27.3` container (no Go on the host):
`make generate` needs `unzip`, `jq` and `goimports`. To run against a kind
cluster, install `package/crds`, build `./cmd/provider`, and start it with
`TERRAFORM_VERSION=1.5.7 TERRAFORM_PROVIDER_SOURCE=firezone/firezone
TERRAFORM_PROVIDER_VERSION=0.3.0 ./provider-firezone --debug --poll=1m`.
`examples/namespaced/live-check/` holds the manifests used for the checks above.
