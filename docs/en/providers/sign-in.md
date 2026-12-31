# Sign-in providers

Code: `authkit/federation/` and `authkit/providers/{google,microsoft}/`
([ADR 0027](../adr/0027-identity-library.md)). Server side: `server/internal/identity/signin.go`.

**Nobody can sign in with them yet**: the flows are still to be built (#527 to #530). Today `identity`
reads the registrations, refuses an incomplete or malformed one at start-up and logs the names of the configured providers.

This is not the connection to a Service: the Google Service of `connector` ([Google](google.md)) has its
own client and its own variables.

## Configuration

Variables of `identity`, in `server/cmd/identity/.env`:

| Variable | Value |
| --- | --- |
| `IDENTITY_GOOGLE_CLIENT_ID`, `IDENTITY_GOOGLE_CLIENT_SECRET` | OAuth client of the Google Cloud console |
| `IDENTITY_MICROSOFT_CLIENT_ID`, `IDENTITY_MICROSOFT_CLIENT_SECRET` | application registered in Microsoft Entra |
| `IDENTITY_MICROSOFT_TENANT` | `common` (default), `organizations`, `consumers`, or the ID or a domain of one directory |
| `IDENTITY_PROVIDER_TIMEOUT`, `IDENTITY_PROVIDER_MAX_RESPONSE_BYTES` | bounds of one call, `5s` and `1048576` |

A provider with neither its ID nor its secret is not offered. One without the other stops the service.

## What a provider declares

| | Google | Microsoft |
| --- | --- | --- |
| Discovery document | `https://accounts.google.com/.well-known/openid-configuration` | `https://login.microsoftonline.com/{tenant}/v2.0/.well-known/openid-configuration` |
| Accepted `iss` | `https://accounts.google.com` or `accounts.google.com`, stored as the first | `https://login.microsoftonline.com/{tid}/v2.0`, `tid` being the tenant of the token |
| Tenant | none | `tid` is a directory ID, admitted by `IDENTITY_MICROSOFT_TENANT`; `organizations` refuses personal accounts |

Sources: [Google](https://developers.google.com/identity/openid-connect/openid-connect),
[Microsoft discovery](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc),
[Microsoft issuer and tenant](https://learn.microsoft.com/en-us/entra/identity-platform/access-tokens).

Left to the flows: the authorisation request (`state`, `nonce`, PKCE), the code exchange, the signature
of the ID token and, for Microsoft, the `issuer` property of the signing key.

## Rules

- A secret is a `federation.Secret`: it prints, logs and marshals as `[redacted]`.
- An external identity is named by its issuer and its `sub`, never by its e-mail address. `federation`
  and the providers import neither the accounts nor their storage (a test checks it), so no account is
  ever linked by address.
- Calls go through `platform/egress`; `authkit` has no default HTTP client.
- Tests use `authkit/federation/federationtest` or answer the request themselves: none calls a provider.

## Adding a provider

A folder in `authkit/providers/<name>/` implementing `federation.Provider`, its variables in
`signin.go` and in `server/cmd/identity/.env.example`.
