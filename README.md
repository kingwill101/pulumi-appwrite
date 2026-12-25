# pulumi-appwrite

A [Pulumi](https://www.pulumi.com) provider for
[Appwrite](https://appwrite.io), bridged from the official
[Appwrite Terraform provider](https://github.com/appwrite/terraform-provider-appwrite)
(v2.9.0) using the Pulumi Terraform plugin framework bridge (`pfbridge`).

Source layout:

- `internal/` — the vendored Terraform provider sources (v2.9.0). The bridge
  must live inside this module tree because upstream only exposes its server
  via `internal/provider`.
- `pulumi/` — the Pulumi bridge: `provider.go` plus the `pulumi-tfgen-appwrite`
  and `pulumi-resource-appwrite` commands.
- `Makefile` — build and schema generation targets.

This package currently exposes 78 resources and 36 data sources/functions.
The generated Dart SDK lives in the
[pulumi-dart](https://github.com/kingwill101/pulumi-dart) repository at
`packages/sdks/appwrite` (package `pulumi_appwrite`).

## Build

```bash
make build_provider   # builds bin/pulumi-resource-appwrite
make schema           # regenerates pulumi/cmd/pulumi-resource-appwrite/schema.json
```

## Configuration

| Pulumi config     | Environment variable             | Description                                      |
| ----------------- | ---------------------------------- | ------------------------------------------------ |
| `appwrite:endpoint`   | `APPWRITE_ENDPOINT`            | Appwrite API endpoint (e.g. `https://cloud.appwrite.io/v1`) |
| `appwrite:projectId`  | `APPWRITE_PROJECT_ID`          | Default project ID for project-scoped resources  |
| `appwrite:apiKey`     | `APPWRITE_API_KEY`             | Project API key (secret)                         |
| `appwrite:organizationId` | `APPWRITE_ORGANIZATION_ID` | Default organization ID                          |
| `appwrite:organizationApiKey` | `APPWRITE_ORGANIZATION_API_KEY` | Organization API key (secret)          |

## Status

Private, pre-release. Not yet published to any Pulumi plugin registry.
