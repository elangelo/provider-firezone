# provider-firezone

A [Crossplane](https://crossplane.io/) provider for [Firezone](https://www.firezone.dev):
manage Firezone sites, gateways, resources, policies, groups and actors as
Kubernetes objects.

It is generated with [Upjet](https://github.com/crossplane/upjet) from Firezone's
official [Terraform provider](https://github.com/firezone/terraform-provider-firezone)
(v0.3.0), which runs inside the provider process: there is no Terraform CLI at
runtime. It talks to the [Firezone REST API](https://www.firezone.dev/kb/automate/rest-api).

Developed and provided by [ONTOFORCE](https://www.ontoforce.com); see [NOTICE](NOTICE).

> **Status: prototype.** Site, Gateway, Group, Resource and Policy have been
> tested end to end; the other kinds are generated but untested. See
> [PROTOTYPE.md](PROTOTYPE.md).

## Managed resources

Each kind exists cluster-scoped (`<group>.firezone.crossplane.io`) and namespaced
(`<group>.firezone.m.crossplane.io`), all at `v1alpha1`.

| Group | Kind | Firezone object | Tested |
| --- | --- | --- | --- |
| `network` | `Site` | Site | yes |
| `network` | `Gateway` | Gateway, with its token | no |
| `network` | `Resource` | DNS, IP, CIDR or device pool resource | yes |
| `network` | `PoolMember` | Device in a device pool | no |
| `access` | `Policy` | Policy granting a group access to a resource | yes |
| `identity` | `Group` | Group | yes |
| `identity` | `Actor` | User, service account or API client | no |
| `identity` | `GroupMembership` | Actor in a group | no |

`kubectl explain` documents every field; the descriptions come from the
Terraform provider's docs. Example manifests per kind are in
[`examples-generated/`](examples-generated). They are converted from the
Terraform provider's examples, so a few still carry Terraform-only constructs
(the Gateway example uses `for_each`) and need editing before use.

## Install

The package is published to `ghcr.io/elangelo/provider-firezone`:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-firezone
spec:
  package: ghcr.io/elangelo/provider-firezone:v0.1.0
```

Requires Crossplane v2.

### Versions

Each release embeds one release of the Firezone
[Terraform provider](https://github.com/firezone/terraform-provider-firezone),
which defines the managed resources and their fields:

| provider-firezone | Terraform provider |
|---|---|
| v0.1.0 | v0.3.0 |

A release that moves to a new Terraform provider release bumps the minor
version, since the CRDs can change with it.

## Create a Firezone API client

The provider needs a token for a Firezone **API client**, not a service account:

1. In the Firezone admin portal, open **Settings > API Clients**.
2. Create an API client, then create a token for it and copy it.

A token can change everything in the account. Give it an expiry, and use an
API client that only the provider uses: Firezone's change log names the API
client as the actor, so a shared one makes it impossible to tell the provider's
changes, including its drift corrections, from anyone else's.

## Credentials secret

The secret holds JSON with the token and, optionally, the API endpoint:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: firezone-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "token": "<api-client-token>"
    }
```

| Key | Required | Default |
| --- | --- | --- |
| `token` | yes | |
| `endpoint` | no | `https://rest-api.firezone.dev` |

## ProviderConfig

Namespaced resources use a `ClusterProviderConfig` named `default` unless their
`spec.providerConfigRef` says otherwise:

```yaml
apiVersion: firezone.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: firezone-creds
      namespace: crossplane-system
      key: credentials
```

A namespaced `ProviderConfig` (`firezone.m.crossplane.io`) also works; its
secret must then live in the same namespace as the resources that use it. The
schema still asks for `secretRef.namespace`, but the provider uses the
resource's namespace.
Cluster-scoped resources use a `ProviderConfig` from `firezone.crossplane.io`
with the same `spec`. Examples: [`examples/`](examples).

## Usage

Give a group access to an internal DNS name through a site. Objects refer to
each other by Kubernetes name (`siteIdRef`, `groupIdRef`, `resourceIdRef`); the
provider fills in the Firezone IDs:

```yaml
apiVersion: network.firezone.m.crossplane.io/v1alpha1
kind: Site
metadata:
  name: main
  namespace: firezone
spec:
  forProvider:
    name: main
---
apiVersion: identity.firezone.m.crossplane.io/v1alpha1
kind: Group
metadata:
  name: engineering
  namespace: firezone
spec:
  forProvider:
    name: Engineering
---
apiVersion: network.firezone.m.crossplane.io/v1alpha1
kind: Resource
metadata:
  name: app
  namespace: firezone
spec:
  forProvider:
    name: app.example.com
    type: dns
    address: app.example.com
    siteIdRef:
      name: main
---
apiVersion: access.firezone.m.crossplane.io/v1alpha1
kind: Policy
metadata:
  name: engineering-app
  namespace: firezone
spec:
  forProvider:
    description: Engineering reaches the internal app
    groupIdRef:
      name: engineering
    resourceIdRef:
      name: app
```

Each object's `crossplane.io/external-name` annotation holds its Firezone ID
once created.

### Import existing objects

Set the external name to the object's Firezone ID (the last part of its URL in
the admin portal). Start read-only, so nothing in Firezone changes until you
have checked what the provider sees:

```yaml
apiVersion: network.firezone.m.crossplane.io/v1alpha1
kind: Resource
metadata:
  name: existing
  namespace: firezone
  annotations:
    crossplane.io/external-name: <resource-id>
spec:
  managementPolicies: ["Observe"]
  forProvider: {}
```

### Gateway tokens

A `Gateway` creates the gateway and its token in one call; Firezone returns the
token only then. It is written under the key `attribute.token` to the secret
named in `spec.writeConnectionSecretToRef`, for whatever deploys the gateway
host to read. Changing `tokenRotationTrigger` rotates it; a running gateway
keeps the old token until it restarts with the new one.

An imported gateway has no token in that secret, since Firezone never returns
it again.

### Behaviour

- Drift is checked every `--poll` interval (default 10 minutes); the provider
  puts changes made outside Kubernetes back.
- Firezone rate-limits per account (a burst of about 20 requests, then one per
  second); the provider retries rate-limited requests up to 10 times.
- A reference is resolved once. If a referenced object is recreated with a new
  ID, clear the stored ID (`siteId`, `groupId`, `resourceId`) on the objects
  pointing at it.

## Development

Code generation and builds need Go 1.27, `unzip`, `jq` and `goimports`. Without
them on the host, run them in the `golang:1.27.3` image with the repository
mounted.

```console
git submodule update --init build   # the shared Crossplane build scripts
make generate                       # schema, CRDs, types and controllers
go build ./...
```

`make generate` downloads Terraform 1.5.7 and the Firezone provider to dump its
schema, then regenerates everything under `apis/`, `internal/controller/`,
`package/crds/` and `examples-generated/`. Never edit `zz_*` files by hand;
resource settings live in [`config/`](config).

### Run against a cluster

Install the CRDs and run the provider out of cluster against the current
kubeconfig context:

```console
kubectl apply --server-side -f package/crds/
make run
```

[`examples/namespaced/live-check/`](examples/namespaced/live-check) holds the
manifests used to test against a throwaway Firezone account.

### The Terraform provider fork

The Terraform provider keeps its constructor in an `internal/` package, which no
other Go module can import. `go.mod` therefore replaces it with
[elangelo/terraform-provider-firezone](https://github.com/elangelo/terraform-provider-firezone):
the release plus one commit adding `fzprovider/`, which exports it. Exporting it
upstream is proposed in
[firezone/terraform-provider-firezone#21](https://github.com/firezone/terraform-provider-firezone/issues/21);
once released, the `replace` goes. To upgrade:

1. Rebase the `fzprovider/` commit on the new release tag in the fork, push it
   to a new branch, and point the `replace` at it:
   `go mod edit -replace=github.com/firezone/terraform-provider-firezone=github.com/elangelo/terraform-provider-firezone@<commit>`,
   then `go mod tidy`. Keep the old branches: earlier releases build from them.
2. Set `TERRAFORM_PROVIDER_VERSION` in the `Makefile` and
   `TerraformProviderVersion` in [`config/provider.go`](config/provider.go),
   and add the release to the table under [Versions](#versions).
3. Run `make generate` and check the CRD diff; the Terraform provider is below
   1.0 and has made breaking changes.

## Report a bug

Open an [issue](https://github.com/elangelo/provider-firezone/issues).
