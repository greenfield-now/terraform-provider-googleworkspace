# Google Workspace provider (greenfield-now fork)

An OpenTofu (and Terraform) provider for the Google Workspace settings that the Google Cloud `google` provider doesn't
manage:

| Kind | Name | What it's for |
|---|---|---|
| Resource | `googleworkspace_group_settings` | A group's Groups Settings: who can join, post, view members and so on |
| Resource | `googleworkspace_role_assignment` | Assigning an admin role, such as Groups Admin, to a user |
| Data source | `googleworkspace_role` | Looking up a role's ID by name, such as `_GROUPS_ADMIN_ROLE` |
| Data source | `googleworkspace_user` | Looking up a user's ID by email |

Create groups and memberships with the `google` provider's `google_cloud_identity_group` and
`google_cloud_identity_group_membership`; this provider only adds what they can't do.

```hcl
terraform {
  required_providers {
    googleworkspace = {
      source = "greenfield-now/googleworkspace"
    }
  }
}
```

See [docs/](docs/index.md) for authentication, scopes, and each resource's arguments.

## Why this fork exists

HashiCorp archived [terraform-provider-googleworkspace](https://github.com/hashicorp/terraform-provider-googleworkspace)
in 2026. [Greenfield](https://greenfield.work) uses a few of its resources, so this fork keeps those, and only
those, maintained. Everything else upstream had (users, groups, domains, org units, schemas, Chrome policies, Gmail
aliases, custom roles) is removed rather than left to rot. A resource is added back only when something here needs it.

This is a community fork. It isn't affiliated with or endorsed by Google or HashiCorp.

## Differences from upstream

* Only the resources and data sources above exist.
* `googleworkspace_user` (data source) returns `id`, `primary_email`, `is_admin` and `suspended`, not the full user.
* The default OAuth scopes are just the four these resources need (see [docs/index.md](docs/index.md#scopes)).
* Releases are signed with greenfield-now's key and published to the OpenTofu registry as `greenfield-now/googleworkspace`.

## Developing

You need Go (the version in `go.mod`) and OpenTofu.

```sh
go build ./...
go test ./...      # unit tests
go generate        # formats examples and regenerates docs/
```

Acceptance tests create and change real Workspace objects; see [CONTRIBUTING.md](.github/CONTRIBUTING.md).

Releases: push a `vX.Y.Z` tag. [The release workflow](.github/workflows/release.yml) builds, signs and publishes it.

## License

[MPL-2.0](LICENSE), the license of the upstream code this is forked from. MPL-2.0 applies file by file, so modified
upstream files must stay MPL-2.0; it places no obligations on configurations that use the provider.

Thanks to HashiCorp and the upstream contributors, and to
[DeviaVir/terraform-provider-gsuite](https://github.com/DeviaVir/terraform-provider-gsuite), which inspired upstream.
