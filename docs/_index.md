---
title: Appwrite
meta_desc: Use the Pulumi Appwrite provider to manage Appwrite projects, databases, storage buckets, functions, teams, and users.
layout: package
---

The Appwrite provider for Pulumi lets you manage [Appwrite](https://appwrite.io)
resources — projects, TablesDB, DocumentsDB, MySQL, and PostgreSQL databases,
storage buckets, functions and sites, authentication, teams, users, and
messaging — as part of your Pulumi programs. It is bridged from the official
Appwrite Terraform provider.

## Installation

Generate a typed SDK for your language from the provider schema:

```bash
pulumi package add appwrite
```

Then run `pulumi install` (or your next `pulumi up`) to fetch the provider
plugin binary; you don't need to install it manually. Dart programs can
instead use the [`pulumi_appwrite`](https://pub.dev/packages/pulumi_appwrite)
package from pub.dev.

## Example Usage

```bash
pulumi config set appwrite:endpoint https://cloud.appwrite.io/v1
pulumi config set appwrite:projectId <your-project-id>
pulumi config set --secret appwrite:apiKey <your-api-key>
```

```yaml
name: appwrite-example
runtime: yaml
resources:
  exampleBucket:
    type: appwrite:index/storageBucket:StorageBucket
    properties:
      name: example-bucket
```

Running `pulumi up` with this program and configuration creates the storage
bucket in your Appwrite project.

## Configuration

| Parameter | Required | Secret | Description |
| --------- | -------- | ------ | ----------- |
| `endpoint` | No | No | The Appwrite API endpoint, for example `https://cloud.appwrite.io/v1`. Can also be set with the `APPWRITE_ENDPOINT` environment variable. |
| `projectId` | No | No | Default Appwrite project ID for project-scoped resources. Required for those resources unless set per-resource. Can also be set with the `APPWRITE_PROJECT_ID` environment variable. |
| `apiKey` | No | Yes | Project API key used for project-scoped resources. Required for those resources unless an organization API key is supplied instead. Can also be set with the `APPWRITE_API_KEY` environment variable. |
| `organizationId` | No | No | Default Appwrite organization ID for organization-scoped resources such as projects. Required for those resources unless set per-resource. Can also be set with the `APPWRITE_ORGANIZATION_ID` environment variable. |
| `organizationApiKey` | No | Yes | Organization API key used for organization-scoped resources and project API key management. Defaults to `apiKey` when unset. Can also be set with the `APPWRITE_ORGANIZATION_API_KEY` environment variable. |
| `httpTimeoutSeconds` | No | No | Timeout in seconds for a single API response. Defaults to 120. |
| `maxRetries` | No | No | Retries for requests that failed for a likely transient reason. Defaults to 5; set to 0 to disable. |
| `selfSigned` | No | No | Accept self-signed SSL certificates, useful for self-hosted Appwrite Community Edition instances. Defaults to false. |

## Authentication

Project-scoped resources (storage buckets, databases, functions, auth
configuration, and similar) are managed with a **project API key**
(`apiKey`) and a project ID (`projectId`). Organization-scoped resources
(projects and organization memberships) use an **organization API key**
(`organizationApiKey`, which defaults to `apiKey`) and an organization ID
(`organizationId`).

Create keys in the Appwrite Console under your project's or organization's
Settings → API Keys, and supply them as secrets:

```bash
pulumi config set --secret appwrite:apiKey <your-api-key>
pulumi config set --secret appwrite:organizationApiKey <your-organization-api-key>
```

Every parameter above can also be supplied through its environment variable,
which is convenient in CI.
