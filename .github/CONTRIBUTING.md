# Contributing

This fork keeps only the resources Greenfield uses (see the [README](../README.md)). Pull requests that fix or improve
those are welcome. A pull request that adds a resource back should say what configuration needs it.

## Unit tests

```sh
go test ./...
```

CI runs these on every pull request, along with `go vet`, `gofmt`, a docs check and a GoReleaser config check.

## Acceptance tests

Acceptance tests run against a real Workspace customer and change it: they create groups, change their settings, and
assign Groups Admin to a test user while they run. Use a test customer, or at least a dedicated test user.

The credentials need the Groups Admin role for group settings and super admin for role assignments. User credentials
carry only the scopes chosen at login (see [docs/index.md](../docs/index.md#scopes)), so log in with all three. Set:

| Variable | What |
|---|---|
| One of `GOOGLEWORKSPACE_CREDENTIALS`, `GOOGLEWORKSPACE_CLOUD_KEYFILE_JSON`, `GOOGLE_CREDENTIALS`, or `GOOGLEWORKSPACE_USE_DEFAULT_CREDENTIALS=true` | Credentials for this provider. Every acceptance test fails without one. |
| `GOOGLEWORKSPACE_CUSTOMER_ID` | The customer, such as `C01234567`, which group settings tests use as their test groups' parent |
| `GOOGLEWORKSPACE_DOMAIN` | A domain of that customer, for test groups' emails |
| `GOOGLEWORKSPACE_TEST_USER_EMAIL` | An existing user to look up and assign roles to |
| `GOOGLE_PROJECT` (with user credentials) | Quota project for the `google` provider, which creates test groups |

Then:

```sh
make testacc TESTARGS='-run=TestAccResourceGroupSettings'
```

Acceptance tests run only with `TF_ACC=1`, which `make testacc` sets. Group settings tests skip without
`GOOGLEWORKSPACE_DOMAIN`, and user and role assignment tests skip without `GOOGLEWORKSPACE_TEST_USER_EMAIL`; the role
lookup test needs only credentials.
