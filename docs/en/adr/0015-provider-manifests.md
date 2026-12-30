# ADR 0015: Providers declared by manifests

- **Status**: Proposed, accepted when the group approves the pull request that adds it
- **Date**: 2026-12-13
- **Deciders**: the group
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

The subject asks for services, actions and reactions that the server declares and that the clients
discover: no client hard-codes the catalogue, and adding a service must not touch the workflow engine.
Code contract section 19 sets the target: one folder, one manifest and one registration line.

The same declarations have several readers: the clients build their screens and forms from them
(`/about.json`), `workflow` checks references against the published keys, `engine` reads the polling
intervals and whether a reaction can be repeated, and `connector` needs the OAuth endpoints.

## Options considered

| Option | For | Against |
| --- | --- | --- |
| **A YAML manifest per provider, embedded in `connector`** | Declarations read and reviewed without Go; one place per provider; checked in CI and at start-up | A format to validate ourselves; a YAML library (`go.yaml.in/yaml/v3`); the manifest and the handlers can drift apart |
| Declarations as Go structures | Checked by the compiler; no parsing | Declarations mixed with code; rules such as "both languages are present" still need a check at run time |
| Rows in the database | Changed without a release | A new component needs a handler, so a release anyway; a migration for every change; nothing to review in one file |
| JSON files | Standard library only | No comments, noisy to write by hand |

## Decision

Each provider is a folder `server/internal/connector/providers/<name>/` with a `manifest.yaml`,
embedded in the binary, and one line in `providers/all.go`.

**Exception (2026-12-28): `ai`.** Its manifest is embedded like the others, but the `enum` of
`prompt_version` is the list of the prompt files found when `connector` starts, so that a new prompt
version needs no change of code. Its module therefore depends on the configuration and can fail to load:
`cmd/connector/main.go` adds it to `providers.All()`, instead of a line in `all.go`. The tests of
`providers` check it with the others. A provider whose catalogue is fixed does not use this exception.

`internal/connector/catalog` reads every registered manifest at start-up, format `manifest_version: 1`:

- an unknown key, a missing translation, a parameter without label or an unknown type is an error, and
  `connector` does not start;
- a test builds the catalogue from the registered providers, so that such an error fails the CI first;
- `catalog_version` is a SHA-256 digest of the catalogue that was built, and is the `ETag` of
  `/about.json`;
- secrets are never in a manifest: it names the environment variables that hold them.

Parameters are a small subset of JSON Schema (`type`, `required`, `properties`, and per property
`label`, `enum`, `format`, `minLength`, `maxLength`, `minimum`, `maximum`, `pattern`), the one the API
contract publishes. `label` is not standard JSON Schema: it is required, so that a client can show a
form for a new service in both languages without any change. `personal: true` is not standard either: it
marks a value that is secret or belongs to the account of the user, which an
[exported workflow](../server/area-file-format.md) leaves out.

## Consequences

- Adding a provider changes `/about.json` with no client change and no engine change.
- Changing the catalogue needs a release of `connector`.
- The `ETag` follows the catalogue of `connector`, not the body that `gateway` builds from it. A release
  that publishes a new field of the same catalogue must change the digest, or a client keeps the old
  document until a manifest changes.
- A test of `providers` checks that each declared action or reaction has a handler.
- `pattern` is checked with Go's RE2 syntax, while clients run it in JavaScript: a manifest must stay
  within what both read.
- An incompatible change of the format or of `/about.json` raises `manifest_version` or
  `schema_version`.

## Update of 2026-12-27: what the screens show

The service screens show what AREA may do at a service, a mark and a colour, and the store sorts by
category. A manifest now declares them, so that no client holds a table of the services (#483):

- `category`: one of `dev`, `streaming`, `music`, `organization`, `communication`;
- `display`: a `mark` of two letters and a `color`, the name of a token of `packages/ui-tokens` and not a
  value, since each theme has its own;
- `permissions`: what each scope allows, in both languages. Every scope of `auth` needs at least one, and
  the text says what the scope gives, not only what the product does with it.

All three are required in a manifest and optional in `/about.json`: `schema_version` stays 1.

## Update of 2026-12-27: the choices of a parameter

A parameter such as a repository or a playlist is picked in a list that only the provider knows (#485).
A manifest declares its lists under `option_sources`, and a parameter names one with the keyword
`options` (`source`, and `dependsOn` when the list depends on another parameter). Like `label`, it is
not standard JSON Schema and changes nothing to the validation: a typed value or a `{{ reference }}`
stays valid, so a client that ignores it, or that gets an error, keeps its text field.

Each source has a handler in the module of its provider, as the components have. `connector` reads it
with the connection of the user, page by page, searches in the pages, and keeps them for
`CONNECTOR_OPTIONS_CACHE_TTL` (60 s) in the memory of the process. The connection is read first at every
request: a connection that is missing or lost is answered as such, never with choices kept earlier.
