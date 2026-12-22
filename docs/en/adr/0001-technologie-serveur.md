# ADR 0001: Application server technology: Go

- **Status**: Accepted
- **Date**: 2026-11-30
- **Deciders**: gigabyteZ390, Chezrush, R0GW1N
- **Milestone**: Plan
- **Supersedes**: -
- **Superseded by**: -

## Context

AREA needs an **application server** that carries **all the business logic** (accounts, third-party
OAuth services, Actions/REActions, the workflow engine, hooks, the **OpenAPI** contract). The
constraints on the choice of language:

- A **mostly I/O-bound** runtime profile (polling of external services, webhooks, database,
  OAuth), with occasional CPU spikes.
- **Reproducible build** with Docker Compose, a **multi-container** stack (server + database
  + reverse proxy…) running on a development machine or a small VPS, so the **memory footprint**
  matters.
- An **OpenAPI** contract shared with two clients developed in parallel, so safe **typing**
  limits divergences.
- **Security** required as a selection criterion by the subject.
- A team of **three students**, a tight school calendar, so the **learning curve**
  and the **development speed** are real costs.
- No **full-stack framework** (a clear client/server boundary is required by the subject).

## Options considered

Four serious languages/frameworks, compared in detail (criteria + **reproducible benchmark** +
**security**) in [`docs/en/server/choix-techno-serveur.md`](../server/choix-techno-serveur.md). Summary:

| Option | For | Against (for *this* project) |
|---|---|---|
| **Go** (Fiber) | Goroutines (I/O concurrency at low memory), **46 MiB**, static binary, compiled typing, solid tooling and security, gentle curve | Average raw CPU throughput, **GC latency tail**, *data races* not forbidden by the compiler |
| **Rust** (Actix-web) | The fastest **and** the lightest (15 MiB), memory safety guaranteed at compile time | **Learning curve** too costly for the calendar; raw performance not needed (I/O-bound) |
| **Python** (FastAPI) | Maximum development velocity, huge ecosystem | **GIL**, so multi-process (**~513 MiB**), dynamic typing less safe for the API contract |
| **TypeScript** (Hono/Node) | ~2× the throughput of Go, typed, **language shared with the front end** | **~2.4 GB** of RAM in a cluster, higher supply-chain risk (npm), blurs the client/server boundary |

## Decision

The application server is written in **Go** (**Fiber** framework as a starting point, not fixed).

Main reasons (evidence in the comparison and the benchmark):

1. **Sufficient and reliable performance**: ~22,000 req/s, **0 failures** on a CPU-intensive task,
   well beyond the real needs of AREA.
2. **I/O-bound profile**: goroutines handle thousands of concurrent tasks with a simple
   model, without the memory cost of the multi-process approach of Python/Node.
3. **Decisive memory footprint**: **46 MiB** against 513 (Python) and 2,395 (TypeScript/Node) at
   comparable throughput, the most concrete argument for a multi-container Docker Compose stack.
4. **Compiled static typing**: makes the **OpenAPI** contract shared with the clients more reliable.
5. **Productivity and deployment**: simplicity close to Python, a **single static binary**
   (`CGO_ENABLED=0`) trivial to containerise, fast compilation, standard tooling.
6. **Solid security posture**: small dependency surface (rich standard library), `go.sum`
   integrity, official `govulncheck` scan + `gosec`, minimal image; see section 7 of the comparison.

## Consequences

**Positive**

- Low memory footprint and simple deployment (static binary, `scratch`/`distroless` image).
- Native concurrency suited to hooks/polling.
- Typing and tooling (`go test`, `go vet`, `gosec`, `govulncheck`) favourable to CI.

**Negative / accepted trade-offs**

- Raw throughput and tail latency behind Rust (**GC pauses** under heavy load);
  not blocking given the I/O-bound profile, and can be optimised (`sync.Pool`, fewer allocations) if needed.
- Go **does not forbid *data races*** at compile time (unlike Rust), so the
  **`-race`** detector must be enabled in CI.
- The team must build up skills in Go (a gentle curve nonetheless).

**Follow-up**

- This decision can be **revised** if evidence invalidates it: a new ADR then replaces this one,
  documenting the reason and the cost of the change.
- The framework (Fiber) is not frozen by this ADR; changing the Go framework does not need
  a new ADR as long as the language stays Go.

## Evidence (reproducible)

- Full comparison + security: [`docs/en/server/choix-techno-serveur.md`](../server/choix-techno-serveur.md)
- Reproducible benchmark of 4 languages (Docker + k6): [`docs/en/server/benchmark/`](../server/benchmark/)
  (`cd docs/en/server/benchmark && ./run.sh`)
