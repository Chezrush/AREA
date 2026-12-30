# ADR 0017: Service identity for background calls, and incoming webhooks

- **Status**: Proposed
- **Date**: 2026-12-14
- **Deciders**: to be confirmed by the group
- **Milestone**: after the MVP (neither decision is implemented)
- **Supersedes**: -
- **Superseded by**: -

Both questions are about a caller that is not a signed-in user: one of our services working in the
background, or a third party sending us an event. It completes
[ADR 0011](0011-architecture-microservices-grpc.md) (trust between services) and
[ADR 0006](0006-hooks-detection-deduplication.md) (webhooks as a second way to detect events).

## Context

**Between services.** `gateway` signs a 60-second Ed25519 token that names the user, and every service
refuses a call without it (`server/internal/platform/authtoken`). Polling, running a step and updating
a hook happen outside any user request, so these methods are listed as anonymous and take `user_id`
from the request:

| Callee | Anonymous background methods | Declared in |
|---|---|---|
| `connector` | `Poll`, `Execute`, `IngestWebhook`, `Subscribe`, `Unsubscribe`, `CheckConnections` | `server/cmd/connector/main.go` |
| `engine` | `SetHook`, `RecordEvents`, `LatestRuns` | `server/cmd/engine/main.go` |
| `workflow` | `GetVersion` | `server/cmd/workflow/main.go` |

gRPC is not encrypted (`server/internal/platform/grpcx`). Only the private network protects these
calls: Compose publishes no gRPC port, and in a deployment only the proxy joins the shared network
(`compose.prod.yaml`). Anything already inside that network could run a reaction for any user. Since
[#655](https://github.com/Chezrush/AREA/issues/655) that network is `services`, which only `gateway`,
the internal services and a few development tools join ([architecture](../architecture/README.md),
section 8).
Code contract section 17 asks for the signed token, so this is a known exception to it.

**Incoming events.** Every action of the catalogue is polled (`detection: poll` in the manifests). The
contracts for webhooks exist (`IngestWebhook`, `Subscribe`, `Unsubscribe`, `RecordEvents`) and Traefik
routes `/hooks` to `gateway` (`deploy/traefik/dynamic.yml`), but `gateway` has no handler for it and
`connector` answers `UNIMPLEMENTED`. Only `RecordEvents` is implemented, with no caller. (The Discord
"webhook" is outgoing: it is how a reaction posts a message.)

## Alternatives: how a service proves who it is

| Option | For | Against, for this project |
|---|---|---|
| **A. Private network only** (today) | No code, no key | No proof of the caller; one compromised container can act for any user |
| **B. One secret shared by the services** | Very simple | Every holder can pose as every other one and nothing tells them apart |
| **C. One Ed25519 key pair per calling service** | Reuses `authtoken`; works in Compose, the reference runtime, and in Kubernetes | Three key pairs to distribute and rotate; code in every caller and callee |
| **D. mTLS in the application** | Encrypts and authenticates the caller | Our own certificate authority and renewal to operate |
| **E. mTLS from a service mesh** | No application code (planned in ADR 0011) | Kubernetes only: Compose keeps no protection |

## Alternatives: how a webhook enters

| Option | For | Against, for this project |
|---|---|---|
| **Polling only** (today) | No public address needed; the local demo just works | Delay up to the polling interval; uses the quotas of the providers |
| **`gateway` relays the raw delivery to `connector`**, which checks the signature | Keeps one public service, and provider code inside `connector` | One more internal hop; `gateway` handles unauthenticated traffic |
| **`gateway` checks the signature** | Rejects a forged call one hop earlier | Puts provider code outside `connector` (contract section 18) |
| **Traefik routes `/hooks` to `connector`** | No relay | A second exposed service (contract section 1.2), and HTTP handling in a gRPC service |

## Decision (proposed)

1. **Service identity: C**, with E added for encryption when Kubernetes manifests exist. A background
   call carries a short token in the format of `authtoken`, naming the caller, the callee (audience)
   and the user it works for. Each service lists which caller may call which method. **Until this is
   built, A stays in force**, and a new anonymous method must be justified in its `.proto` contract.
2. **Webhooks: `gateway` relays, `connector` verifies.** `gateway` passes headers, query and body
   untouched to `IngestWebhook`, with a size limit. The provider module checks the signature before
   reading the body, then `connector` calls `RecordEvents`, so a delivery and a poll share one
   deduplication rule. Polling stays the default.

## Consequences

**Positive**

- A service that holds no key can no longer call the protected methods, and `connector` can tell
  `engine` from another caller.
- A webhook never creates a second path to a run: the unique constraint on `hook_events` covers it.

**Negative and open**

- A compromised `engine` could still name any user: it works for all of them. C limits who may call,
  not for whom.
- Contract section 17 accepts a user identity only from a token issued by `gateway`. C makes other
  services issue one, so the section must be amended, with two approvals.
- `IngestWebhook` carries a provider but no hook, while `RecordEvents` needs a hook. `connector` needs
  a table that maps a subscription to its hook; it does not exist.
- `/hooks` is outside `/v1` and absent from `openapi.yaml`: contract section 7 must be amended, or the
  route moved.
- A provider can only reach a public address, so a local demo of a webhook needs a tunnel.

## How to check

Today: `gateway` answers no route under `/hooks`, and the anonymous methods are the lists in the three
`main.go` files; `server/internal/platform/authtoken/grpc_test.go` shows that other methods refuse a
call without a token. Once built, this ADR is updated with a test for a forged caller and one for a
forged and a replayed delivery.
