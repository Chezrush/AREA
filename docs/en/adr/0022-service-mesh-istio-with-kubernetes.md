# ADR 0022: Service mesh: Istio, introduced with Kubernetes

- **Status**: Accepted
- **Date**: 2026-12-21
- **Deciders**: the group
- **Milestone**: Final Product (SYS-K8S)
- **Supersedes**: -
- **Superseded by**: -

This decision is **not measured**. It records a choice of the group and the conditions under which it
holds. A spike must measure it before the Kubernetes work starts (see Consequences).

## Context

[ADR 0011](0011-architecture-microservices-grpc.md) says that mutual TLS "viendra du service mesh en
Kubernetes (SYS-K8S), sans code applicatif", and its follow-up ends with "Only the service mesh
remains to be done". It names no mesh. [ADR 0017](0017-service-identity-and-webhooks.md) lists the same
idea as option E, "mTLS from a service mesh", with the drawback "Kubernetes only: Compose keeps no
protection", and proposes C (one key pair per calling service) "with E added for encryption when
Kubernetes manifests exist".

How services trust each other today:

- `gateway` signs a 60-second Ed25519 token that names the user (`server/internal/platform/authtoken`).
  Every service refuses a call without it, except the anonymous methods listed in
  `server/cmd/*/main.go`: the session methods of `identity`, and the background methods of
  `connector`, `engine` and `workflow` (table in ADR 0017).
- gRPC is not encrypted: `server/internal/platform/grpcx` dials with `insecure.NewCredentials()`,
  and its comment already points to the mTLS of the mesh. Each service listens on `:50051`
  (`GRPC_ADDR`). Only the private Compose network protects these calls: `compose.yaml` publishes
  Traefik, and binds the other published ports (PostgreSQL, Redis, Grafana, GlitchTip, Mailpit,
  engine metrics, Traefik dashboard) to `127.0.0.1`.
- Health checks run `/service -healthcheck`, which calls `grpc.health.v1` on `GRPC_ADDR`.

There is no Kubernetes manifest (no `deploy/k8s`) and no mention of a mesh product in the code or in
the documentation. Code contract invariant 9 makes Docker Compose the reference runtime; Kubernetes manifests are
an additional target. The deployment target is one VPS shared with another project, where staging and
production already share memory and disk ([ADR 0008](0008-image-publication-and-deployment.md),
[deployment](../deployment.md)). The repository does not record the memory or CPU of that host.

## Why this decision deserves an ADR

A mesh changes how every pod starts, how health checks reach a service and how traffic is traced. It
adds a control plane to operate on a host that is already shared. ADR 0011 and ADR 0017 both depend on
it without naming it.

## Options considered

| Option | For | Against, for this project |
|---|---|---|
| **No mesh**: signed token and private network only | Nothing to add; same behaviour in Compose and Kubernetes | Leaves the gap ADR 0011 names; traffic stays in clear text between nodes; nothing proves the calling service for the anonymous methods |
| **mTLS in the application** (ADR 0017 option D) | Works in Compose, the reference runtime | Our own certificate authority, issuance and renewal, in every Go service, run by one operator |
| **A lighter mesh, such as Linkerd** | Same mTLS without application code; presented as lighter | Lighter on this VPS is to be measured, not assumed; the group planned Istio and has no time to evaluate two meshes before the Final Product |
| **eBPF network policies with encryption, such as Cilium** | Network policy and encryption at the node level | Replaces the cluster network plugin, a larger change; whether it proves the caller per service as a mesh does is to be checked |
| **Istio** (chosen) | mTLS and workload identity without application code; rules by service identity and by gRPC method; two data-plane modes to fit the host | A control plane and proxies to run; memory cost unknown on this host |

The first two are rejected because they leave the gap open or move it into our code. Linkerd and
Cilium are not rejected on their merits: they are not the plan, and the spike measures Istio only.

## Decision

**Istio is the service mesh. It is introduced with the Kubernetes manifests (SYS-K8S), not before.**

- Docker Compose stays the reference runtime and gets no mesh. In Compose, the signed token and the
  private network remain the protection, as ADR 0017 states.
- In Kubernetes, Istio provides mutual TLS between the pods of the product.
- The data-plane mode, sidecar or ambient, is **left open** until the spike.
- Traefik stays the entry point (ADR 0011). How it joins the mesh is part of the Kubernetes work.

## Consequences

**Code contract**: no change until Kubernetes exists. `grpcx` keeps its plain dial: the mesh encrypts
between pods, the application does not.

**Service identity** ([ADR 0017](0017-service-identity-and-webhooks.md)): mTLS authenticates the
calling *service*, not the user. The `gateway` token still names the user and stays required; the mesh
replaces neither it nor option C. In Kubernetes, Istio rules can limit which service may call the
anonymous background methods, which closes part of option A's gap there only. Rules that match a gRPC
method need a layer 7 proxy (a sidecar, or a waypoint in ambient mode): the spike must check it.

**Observability** ([ADR 0013](0013-observabilite-otel-grafana-glitchtip.md)): the services
keep their OpenTelemetry traces. Mesh telemetry, if enabled, must not duplicate them; to be settled
with SYS-OBS.

**Health checks**: `/service -healthcheck` must keep working under strict mTLS in Kubernetes. How
probes pass the mesh depends on the mode, so the spike tests them.

**Accepted cost**: one more system to install, upgrade and debug, for a team of four with one
operator. Istio brings no catalogue point by itself; it serves SYS-K8S and the security of internal
calls.

**Next, before the Kubernetes work**: a spike on this application, sidecar mode versus ambient mode,
measuring the added latency of an internal gRPC call and the added memory per pod and per node. Its
results go in the repository. If they show Istio does not fit the VPS, a new ADR replaces this one
(Linkerd or no mesh being the first candidates).

## Related ADRs

- [ADR 0008](0008-image-publication-and-deployment.md): the shared VPS
- [ADR 0011](0011-architecture-microservices-grpc.md): trust between services, mesh announced
- [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md): traces and metrics
- [ADR 0017](0017-service-identity-and-webhooks.md): service identity, option E
