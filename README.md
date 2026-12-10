# Terraform Provider for Forgejo

![Tests](https://github.com/svalabs/terraform-provider-forgejo/actions/workflows/test.yml/badge.svg)
![Release](https://github.com/svalabs/terraform-provider-forgejo/actions/workflows/release.yml/badge.svg)
![Test Coverage](https://img.shields.io/badge/Coverage-74.8%25-brightgreen?logo=go)
![Version](https://img.shields.io/github/v/release/svalabs/terraform-provider-forgejo?logo=terraform&label=Version)
![License](https://img.shields.io/github/license/svalabs/terraform-provider-forgejo?logo=github&label=License)

This repository contains a [Terraform](https://www.terraform.io/) and [OpenTofu](https://opentofu.org/) provider for [Forgejo](https://forgejo.org/) — self-hosted lightweight software forge.
The project is based on the awesome [Forgejo SDK for Go](https://codeberg.org/mvdkleijn/forgejo-sdk) by [Martijn van der Kleijn](https://vanderkleijn.net/).
Thanks, Martijn, for the heavy lifting!

## Contents

The Forgejo Terraform/OpenTofu Provider allows managing resources and data source within Forgejo instances.
It currently provides the following...

Resources:

- `forgejo_branch_protection` ([documentation](docs/resources/branch_protection.md))
- `forgejo_collaborator` ([documentation](docs/resources/collaborator.md))
- `forgejo_deploy_key` ([documentation](docs/resources/deploy_key.md))
- `forgejo_gpg_key` ([documentation](docs/resources/gpg_key.md))
- `forgejo_organization` ([documentation](docs/resources/organization.md))
- `forgejo_organization_action_secret` ([documentation](docs/resources/organization_action_secret.md))
- `forgejo_organization_action_variable` ([documentation](docs/resources/organization_action_variable.md))
- `forgejo_personal_access_token` ([documentation](docs/resources/personal_access_token.md))
- `forgejo_repository` ([documentation](docs/resources/repository.md))
- `forgejo_repository_action_secret` ([documentation](docs/resources/repository_action_secret.md))
- `forgejo_repository_action_variable` ([documentation](docs/resources/repository_action_variable.md))
- `forgejo_repository_webhook` ([documentation](docs/resources/repository_webhook.md))
- `forgejo_ssh_key` ([documentation](docs/resources/ssh_key.md))
- `forgejo_team` ([documentation](docs/resources/team.md))
- `forgejo_team_member` ([documentation](docs/resources/team_member.md))
- `forgejo_team_repository` ([documentation](docs/resources/team_repository.md))
- `forgejo_user` ([documentation](docs/resources/user.md))

Data Sources:

- `forgejo_collaborator` ([documentation](docs/data-sources/collaborator.md))
- `forgejo_deploy_key` ([documentation](docs/data-sources/deploy_key.md))
- `forgejo_gpg_key` ([documentation](docs/data-sources/gpg_key.md))
- `forgejo_organization` ([documentation](docs/data-sources/organization.md))
- `forgejo_organization_action_variable` ([documentation](docs/data-sources/organization_action_variable.md))
- `forgejo_personal_access_token` ([documentation](docs/data-sources/personal_access_token.md))
- `forgejo_repository` ([documentation](docs/data-sources/repository.md))
- `forgejo_repository_action_variable` ([documentation](docs/data-sources/repository_action_variable.md))
- `forgejo_ssh_key` ([documentation](docs/data-sources/ssh_key.md))
- `forgejo_team` ([documentation](docs/data-sources/team.md))
- `forgejo_team_member` ([documentation](docs/data-sources/team_member.md))
- `forgejo_user` ([documentation](docs/data-sources/user.md))

## Using the Provider

Import the provider into your Terraform/OpenTofu configuration:

```terraform
terraform {
  required_providers {
    forgejo = {
      source  = "svalabs/forgejo"
      version = "~> 1.7.0"
    }
  }
}
```

There are two methods for authenticating to the Forgejo API: using an API token, or with username and password.

It is recommended to supply an **API token** to authenticate with a given Forgejo host:

```terraform
provider "forgejo" {
  host      = "http://localhost:3000"
  api_token = "<<<your_api_key>>>"
  # ...or use the FORGEJO_API_TOKEN environment variable
}
```

API tokens can be generated through the Forgejo web interface, by navigating to Settings → Applications → Access tokens → Generate new token.

The following API token permissions are required:

- `write:organization`
- `write:repository`
- `write:user`

Optionally, for administrative privileges (required to manage users, user repositories, and user SSH keys):

- `write:admin`

Alternatively, supply **username** and **password** to authenticate:

```terraform
provider "forgejo" {
  host     = "http://localhost:3000"
  username = "<<<your_username>>>"
  password = "<<<your_password>>>"
  # ...or use the FORGEJO_USERNAME / FORGEJO_PASSWORD environment variables
}
```

> **Important**: The Forgejo API client does not (currently) allow ignoring certificate errors.
> When connecting through `https://`, the Forgejo host must supply certificates trusted by the Terraform/OpenTofu host.
> Hence, self-signed certificates must be imported locally.
> This can be achieved by running the following command:
>
> ```shell
> echo quit | openssl s_client -showcerts -servername <<<forgejo_host>>> -connect <<<forgejo_host>>> > /etc/ssl/certs/cacert.pem
> ```

A **personal repository** can be created like so:

```terraform
resource "forgejo_repository" "example" {
  name        = "new_personal_repo"
  description = "Purely for testing..."
}
```

A **user repository** can be created like so (requires administrative privileges):

```terraform
resource "forgejo_user" "owner" {
  login = "new_user"
}

resource "forgejo_repository" "example" {
  owner       = forgejo_user.owner.login
  name        = "new_user_repo"
  description = "Purely for testing..."
}
```

An **organization repository** can be created like so:

```terraform
resource "forgejo_organization" "owner" {
  name = "new_org"
}

resource "forgejo_repository" "example" {
  owner       = forgejo_organization.owner.name
  name        = "new_org_repo"
  description = "Purely for testing..."
}
```

A **clone repository** can be created like so:

```terraform
resource "forgejo_repository" "clone" {
  name       = "clone_test_repo"
  clone_addr = "https://github.com/svalabs/terraform-provider-forgejo"
  mirror     = false
}
```

A **pull mirror repository** can be created like so:

```terraform
resource "forgejo_repository" "mirror" {
  name            = "mirror_test_repo"
  clone_addr      = "https://github.com/svalabs/terraform-provider-forgejo"
  mirror          = true
  mirror_interval = "12h0m0s"
}
```

These examples create repositories with most attributes set to their default values.
However, many settings can be customized:

```terraform
resource "forgejo_repository" "example" {
  owner          = forgejo_organization.owner.name
  name           = "new_org_repo"
  description    = "Purely for testing..."
  private        = true
  default_branch = "dev"
  auto_init      = true
  trust_model    = "collaborator"

  internal_tracker = {
    enable_time_tracker                   = false
    allow_only_contributors_to_track_time = false
    enable_issue_dependencies             = false
  }
}
```

Refer to the `examples/` directory for more usage examples.

### Importing Existing Resources

Some resources support import into Terraform state.
Importing is useful for bringing existing, manually created resources under Terraform management.
Each resource defines its own import identifier, which uniquely identifies the resource to be imported:

| Resource                     | Import Identifier                                   |
| ---------------------------- | --------------------------------------------------- |
| `forgejo_repository`         | `<<<repo_owner>>>/<<<repo_name>>>`                  |
| `forgejo_repository_webhook` | `<<<repo_owner>>>/<<<repo_name>>>/<<<webhook_id>>>` |
| `forgejo_branch_protection`  | `<<<repo_owner>>>/<<<repo_name>>>/<<<branch>>>`     |
| `forgejo_user`               | `<<<login>>>`                                       |
| `forgejo_team`               | `<<<org_name>>>/<<<team_name>>>`                    |
| `forgejo_organization`       | `<<<org_name>>>`                                    |
| `forgejo_team_member`        | `<<<org_name>>>/<<<team_name>>>/<<<username>>>`      |
| `forgejo_team_repository`    | `<<<org_name>>>/<<<team_name>>>/<<<repo_name>>>`    |

Team memberships can also be imported using `team_id/username`. Refer to the
`examples/` directory for more import examples.

Import and refresh only read Forgejo configuration. Match the resource configuration
to the existing server before applying. For imported organizations, omit the
create-only `repo_admin_change_team_access` attribute: the SDK cannot read it
(see [SDK issue #204](https://codeberg.org/mvdkleijn/forgejo-sdk/issues/204)), so
import leaves it null. Configuring it afterward requires replacement even when it
matches the server. Other omitted organization profile fields retain their normal
empty-string defaults; see the [organization resource documentation](docs/resources/organization.md).

When using Pulumi's standard Terraform bridge, the same import identifiers apply.
The organization resource keeps its existing numeric `id` for Terraform compatibility.
The generic bridge v1.5.1 reports a placeholder Pulumi resource ID (`missing ID`)
for that numeric attribute, even though import, refresh, and no-change previews work.
Do not pass that placeholder to numeric Forgejo attributes; use the organization
resource's `organizationId` output or the organization data source's numeric ID
instead. Memberships and assignments expose composite string IDs.

## Preventing Accidental Destruction

Once repositories contain important data, you need to protect them against accidental destruction.
Terraform will destroy and recreate a repository if any of the create-only attributes (`auto_init`, `gitignores`, `license`, etc.) are modified, resulting in permanent data loss.

To prevent this, add the `prevent_destroy` lifecycle meta-argument to critical (repository) resources:

```terraform
resource "forgejo_repository" "important" {
  ...

  lifecycle {
    prevent_destroy = true
  }
}
```

**Note**: With `prevent_destroy` enabled, Terraform will refuse to destroy the resource and return an error if destruction is attempted.
You must explicitly remove this setting before the resource can be destroyed.

## Using the Provider from Go

The provider can be embedded in other Go programs (e.g. a [Crossplane](https://www.crossplane.io/) provider) through the public `pkg/provider` package.
This is available since **v1.7.0**; earlier releases used a module path that can't be imported.

```shell
go get github.com/svalabs/terraform-provider-forgejo@latest
```

`New` returns a factory function that creates provider instances, which can be passed to [`providerserver.Serve`](https://pkg.go.dev/github.com/hashicorp/terraform-plugin-framework/providerserver#Serve), or called to obtain a provider instance (e.g. for `providerserver.NewProtocol6WithError`).
The `version` argument is the version the provider reports about itself:

```go
package main

import (
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	forgejoprovider "github.com/svalabs/terraform-provider-forgejo/pkg/provider"
)

func main() {
	newProvider := forgejoprovider.New("1.7.0")

	// For example, serve the provider in-process using Terraform protocol v6
	server, err := providerserver.NewProtocol6WithError(newProvider())()
	if err != nil {
		log.Fatal(err)
	}
	_ = server
}
```

> **Note**: The provider falls back to the `FORGEJO_HOST`, `FORGEJO_API_TOKEN`, `FORGEJO_USERNAME`, and `FORGEJO_PASSWORD` environment variables of the host process for any value not set in the provider configuration.
> When embedding the provider in a shared process, always set credentials explicitly, or make sure these variables are unset.

### API Stability

The public Go API is deliberately minimal. The following is covered by [Semantic Versioning](https://semver.org/), and won't change in a backwards-incompatible way within a major version:

- The import path `github.com/svalabs/terraform-provider-forgejo/pkg/provider`
- The signature and behavior of `New(version string) func() provider.Provider`

The following is **not** covered:

- Packages under `internal/` (not importable by Go)
- The concrete type behind the returned `provider.Provider` interface — use the interface only
- The [Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework) version required by the provider, which may be updated in any release
- The minimum Go version declared in `go.mod`, which follows current Go releases
- Log messages and diagnostic texts

Resource and data source schemas are the same as for Terraform/OpenTofu users; any breaking changes are listed under **BREAKING CHANGES** in the [CHANGELOG](CHANGELOG.md).

A new major version (v2.0.0 or later) will change the import path to `github.com/svalabs/terraform-provider-forgejo/v2`, as required by Go modules.

## Troubleshooting

### Error: failed to verify certificate: certificate signed by unknown authority

In case of the following error message:

```
Error: Unable to Create Forgejo API Client

    An unexpected error occurred when creating the Forgejo API client. If the
    error is not clear, please contact the provider developers.

    Forgejo Client Error: Get "https://.../api/v1/version":
    tls: failed to verify certificate: x509: certificate signed by unknown
    authority
```

Extract the self-signed certificate from the Forgejo host and import it locally:

```shell
echo quit | openssl s_client -showcerts -servername <<<forgejo_host>>> -connect <<<forgejo_host>>> > /etc/ssl/certs/cacert.pem
```

### Error: token does not have at least one of required scope(s)

In case of the following error message:

```
Error: Unable to get repository by id

    Unknown error: token does not have at least one of required scope(s):
    [read:repository]
```

Re-generate the API token used for authentication, and make sure to select the following permissions:

- `write:organization`
- `write:repository`
- `write:user`
- Optional, for managing users, user repositories, and user SSH keys: `write:admin`

## Developing & Contributing to the Provider

The [CONTRIBUTING.md](CONTRIBUTING.md) file is a basic outline on how to build and develop the provider.

## Copyright and License

Copyright (c) 2024 SVA System Vertrieb Alexander GmbH.

Released under the terms of the [Mozilla Public License (MPL-2.0)](LICENSE).
