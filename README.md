# Google Workspace provider

A deliberately minimal OpenTofu (and Terraform) provider for the few Google Workspace Admin API settings that Google's
own `google` provider doesn't manage. It's a community fork of HashiCorp's now-archived
[terraform-provider-googleworkspace](https://github.com/hashicorp/terraform-provider-googleworkspace), cut down to what
[Greenfield](https://greenfield.work) uses. It isn't affiliated with or endorsed by Google or HashiCorp.

## Scope

This provider covers a small subset of the Google Workspace APIs, on purpose:

| Kind | Name | What it's for |
|---|---|---|
| Resource | `googleworkspace_group_settings` | A group's Groups Settings: who can join, post, view members and so on |
| Resource | `googleworkspace_role_assignment` | Assigning an admin role, such as Groups Admin, to a user |
| Data source | `googleworkspace_role` | Looking up a role's ID by name, such as `_GROUPS_ADMIN_ROLE` |
| Data source | `googleworkspace_user` | Looking up a user's ID by email |

That's the whole list, and we intend to keep it short:

* **Prefer Google's provider.** Anything the `google` provider manages stays there. Create groups and memberships with
  its `google_cloud_identity_group` and `google_cloud_identity_group_membership`, for example.
* **Add only what's used.** A resource is added when a real configuration needs it, and removed when nothing does.
  Upstream's users, groups, domains, org units, schemas, custom roles, Chrome policies and Gmail aliases were removed
  for that reason.
* **Not a general-purpose replacement.** If you need upstream's full coverage, this fork isn't it. Issues and pull
  requests that fix the resources above are welcome; one that adds a resource should say what needs it.
* **Retire resources as Google covers them.** [magic-modules #20526](https://github.com/GoogleCloudPlatform/magic-modules/pull/20526)
  adds `google_cloud_identity_group_settings` to the `google` provider. Once it ships, configurations should move to it
  (remove `googleworkspace_group_settings` from state and import the group into the new resource), and this provider
  will drop group settings.

## Usage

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

## Differences from upstream

* Only the resources and data sources in [Scope](#scope) exist.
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
