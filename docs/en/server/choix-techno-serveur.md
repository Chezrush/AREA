# Choice of the server technology: Go vs Rust vs Python vs TypeScript

> **AREA project — Step 1: Architecture and technology choices**
> Decision document for the application server.
> Date: 2026-11-25 (revised 2026-11-30: security comparison added, § 7)

---

## 1. Context and objective

The **AREA** project needs an **application server** exposing a REST API: management
of users, of *services* (third-party OAuth), of **Actions / REActions**, and a
*trigger engine* that regularly polls external services to fire the
reactions. This component must be:

- **performant** and able to hold a concurrent load (many workers/polling jobs in
  parallel);
- **reliable** under load (no latency collapse, no errors);
- **maintainable** by a team of students, within the time allotted to the project.

Four languages commonly used for web services were considered: **Go**,
**Rust**, **Python** and **TypeScript**. This document compares them, relies first on a
public benchmark (state of the art, Go vs Rust), then on **our own reproducible
benchmark** measured on a single machine, and finally justifies the decision.

> **Decision taken: Go.** The full justification is in [section 8](#8-decision-and-justification),
> the **security** comparison (a criterion required by the subject) in [section 7](#7-comparative-security-of-the-four-candidates).

> ⚠️ **Two sources of figures — not to be confused.**
> 1. **[Section 5] Figures from an external article** (Dmytro Misik, Medium, Dec. 2024),
>    comparing Go and Rust. They are **not produced by our team**, were measured
>    on the author's machine, and serve as the **state of the art** — to support the decision, not
>    to prove it.
> 2. **[Section 6] Our reproducible benchmark**, where we re-implemented the **same
>    service in the four languages** (Go, Rust, Python, TypeScript) and tested them
>    **on the same machine** (Apple M2 Max), via Docker + k6. This is the reproducible **practical proof (Proof of
>    Concept)** required by the subject ("a document is proof only if its claims
>    can be defended or reproduced"). Code: [`benchmark/`](benchmark/).
>
> The figures of the two sources **are not comparable with each other** (different
> machines): each is valid only internally.

---

## 2. Overview of the four candidates

| Criterion | **Go** | **Rust** | **Python** | **TypeScript** (Node) |
|---|---|---|---|---|
| Memory paradigm | Garbage Collector (GC) | Ownership / Borrow checker, no GC | GC (reference counting) | GC (V8) |
| Concurrency | Goroutines + channels (native, lightweight) | `async`/`await` (Tokio runtime) | single-core `asyncio` (**GIL**); multi-process for CPU | single-threaded *event loop*; `cluster`/`worker_threads` for CPU |
| Multi-core (CPU) | Native (goroutines) | Native (one worker per core) | **No** within 1 process (GIL) → N workers | **No** within 1 process → N workers (cluster) |
| Typing | Static (compiled) | Static (compiled, strict) | Dynamic (optional hints) | Static at write time, erased at run time (JS) |
| Learning curve | Gentle, minimal syntax | Steep (ownership, lifetimes) | Very gentle | Gentle (familiar web language) |
| Compilation speed | Very fast | Slow | Interpreted | Fast transpilation (interpreted) |
| Raw (CPU) performance | Very good | Excellent (close to C/C++) | Low per process | Average (V8 JIT), good for JS |
| Memory safety | GC + runtime | Guaranteed at compile time (zero-cost) | GC + runtime | GC + runtime |
| Web ecosystem | Mature (net/http, Fiber, Gin, Echo…) | Growing (Actix-web, Axum…) | Very mature (FastAPI, Django, Flask) | Very rich (Hono, Express, Fastify, Nest) |
| Memory footprint | Low | Very low | High (× number of workers) | High (× number of workers) |
| Team productivity | High | Lower at the start | Very high | Very high (same language as the front end) |

**Go** favours **simplicity and productivity** (cloud-native, microservices).
**Rust** favours **safety and performance** through zero-cost abstractions, with
**Actix-web**. **Python** (FastAPI) favours **development speed** but its
**GIL** forces multi-process for CPU work. **TypeScript** (here **Hono** on Node) shares
the **front-end language**, with static typing at write time; as Node is single-threaded,
it also needs a multi-process **cluster** to use several cores.

---

## 3. The reference benchmark

The numerical comparison relies on the article by **Dmytro Misik**,
*"Go vs. Rust: Web Service Performance — Which Handles Heavy Traffic Better?"*
(Medium, 6 Dec. 2024).

- Article: https://medium.com/@dmytro.misik/go-vs-rust-web-service-performance-7fb10bbf9a9f
- Full source code: https://github.com/misikdmytro/text-similarity

### 3.1 Methodology

The **same CPU-intensive web service** is implemented in both languages, then
submitted to an identical load.

- **Service under test**: similarity comparison between two texts.
- **Algorithms**: **TF-IDF** (Term Frequency-Inverse Document Frequency) to vectorise
  the texts, then **Cosine Similarity** to measure how close the two vectors are
  (1 = identical, 0 = totally different).
- **Endpoint**: `POST /similarity`, JSON body `{ "text1": "...", "text2": "..." }`,
  response `{ "similarity": <float>, "interpretation": "<label>" }`.
- **Why this choice**: the task is **CPU-hungry** (regex normalisation,
  building frequency maps, dot products), which brings out the
  raw performance differences between the two runtimes rather than I/O.
- **Load tool**: **k6**, an **8-minute** test ramping up in steps from **100 → 800
  concurrent virtual users (VUs)**, with pairs of texts drawn
  at random from a CSV.
- **Frameworks**: **Actix-web** on the Rust side, **Fiber** on the Go side.
- **Deployment**: each service is containerised (distroless image for Rust, Alpine
  for Go).

### 3.2 k6 load scenario

The k6 test of the article draws pairs of texts at random from a CSV and
sends them as `POST` to `/similarity`, with a ramp-up in steps from **100 to 800
VUs over 8 minutes** (thresholds: failure rate < 1 %, p95 < 1500 ms).

> Our adapted version of this scenario (shorter steps, data as JSON, configurable service
> URL) is in [`benchmark/load/script.js`](benchmark/load/script.js).

---

## 4. Implementations (code in `benchmark/`)

The same service (text normalisation, frequency maps, **TF-IDF** then **cosine
similarity**) is re-implemented identically in each language. **The code is not copied
here**: it is versioned in [`benchmark/services/`](benchmark/services/) and runs as is
(see [`benchmark/README.md`](benchmark/README.md)).

| Language | Framework | Source | Image |
|---|---|---|---|
| Rust | Actix-web | [`services/rust/src/main.rs`](benchmark/services/rust/src/main.rs) | [`Dockerfile`](benchmark/services/rust/Dockerfile) |
| Go | Fiber | [`services/go/main.go`](benchmark/services/go/main.go) | [`Dockerfile`](benchmark/services/go/Dockerfile) |
| Python | FastAPI + uvicorn | [`services/python/app.py`](benchmark/services/python/app.py) | [`Dockerfile`](benchmark/services/python/Dockerfile) |
| TypeScript | Hono (Node) | [`services/ts/src/index.ts`](benchmark/services/ts/src/index.ts) | [`Dockerfile`](benchmark/services/ts/Dockerfile) |

Deployment notes:

- **Rust**: `cargo --release` build, *distroless* final image.
- **Go**: `CGO_ENABLED=0` → static binary, *Alpine* image.
- **Python**: launched via **uvicorn** with **one worker per core** (the GIL prevents a single
  process from using several cores for computation).
- **TypeScript**: **Hono** on **Node**, with the **cluster** module (one worker per core —
  same reason: Node runs JS on a single thread).
### 4.1 Comparative reading of the code

- **Almost identical lines of code** in the four languages, but Rust forces you to handle
  *ownership*, *lifetimes* (`<'a>`), `HashSet`, `unwrap()` and exhaustive pattern
  matching explicitly — where Go (`map[string]int`, `for range`), Python (duck typing) and
  TypeScript remain direct.
- Body parsing: Go via `c.BodyParser`, Rust via `serde` + `web::Json`, Python via
  **Pydantic** (run-time validation), TypeScript via `c.req.json()` from **Hono**.
- **Typing**: Rust and Go check it at **compile time**; **TypeScript** is typed
  at write time but runs as untyped JS; **Python** is dynamic.
- **Binary vs interpreted**: Go and Rust produce a **native binary**; Python (uvicorn)
  and TypeScript/Node (cluster) remain interpreted and scale through multi-process.

---

## 5. Results of the article (state of the art — Go vs Rust)

> ⚠️ **Figures taken from the article by Dmytro Misik** (see [section 3](#3-the-reference-benchmark)),
> measured on his machine, 8-minute test up to 800 VUs. They are **not the result of a
> measurement by our team**. To be taken as a **state-of-the-art** reference point; our own
> reproducible measurement (the four languages) is in [section 6](#6-our-reproducible-benchmark-4-languages).

### 5.1 Raw figures

| Metric | **Rust (Actix-web)** | **Go (Fiber)** |
|---|---:|---:|
| Total requests | 1,865,618 | 960,483 |
| Failures | 13 (~0.00 %) | 0 (100 % success) |
| **Throughput (req/s)** | **3,887** | **2,001** |
| Mean latency | 90.77 ms | 177.35 ms |
| Median latency (p50) | 74.79 ms | **22.28 ms** |
| p90 | 161.71 ms | 651.66 ms |
| p95 | 219.01 ms | 905.77 ms |
| Data sent | 38 GB | 19 GB |
| Data received | 310 MB | 159 MB |

### 5.2 Analysis

- **Throughput**: Rust handles **~1.9× more requests** than Go over the same duration
  (3,887 vs 2,001 req/s).
- **Latency**: Rust is more consistent (mean and p95 tail much lower). Interestingly,
  **Go has a lower median** (22.28 ms vs 74.79 ms): most Go requests are very fast,
  but the **tail of the distribution blows up** under heavy
  load (p95 ≈ 906 ms), a sign of greater variability.
- **Reliability**: both are excellent. Go has a **perfect (100 %)** success rate,
  Rust 99.99 % (13 failures out of ~1.87 M).

### 5.3 Critical reading (limits of the benchmark)

For an honest architecture decision, these figures must be put in perspective (several
points were raised in the comments of the article, and are relevant):

1. **"Resource utilisation" is misleading.** Rust sent 2× more data
   simply because it handled 2× more requests — this is **not** a per-request
   network overhead, just a consequence of throughput.
2. **Go's GC probably explains the latency tail.** The sharp degradation of Go's
   p95 points to *Garbage Collector* pauses under load. Optimisations
   exist (reducing heap allocations, reusing buffers, `sync.Pool`) and
   would noticeably reduce this gap — the benchmarked code is not optimised.
3. **Benchmark of a purely CPU task.** AREA is mostly an **I/O-bound** service
   (network calls to third-party APIs, database, polling). On this profile, the raw
   performance gap between Go and Rust is **much less decisive**.
4. **Figures not reproduced by us.** The results come from a third-party article,
   measured on an unknown machine. The AREA subject requires proof to be
   **reproducible** → that is precisely the purpose of [section 6](#6-our-reproducible-benchmark-4-languages),
   where we replay the test **of the four languages on one and the same machine**. As
   it stands, the figures of the article
   remain a state-of-the-art reference point, useful for the decision but not practical proof.

---

## 6. Our reproducible benchmark (4 languages)

> ✅ **Practical proof produced by our team.** We re-implemented the **same
> service** (TF-IDF + cosine) in the **four languages**, then ran an **identical k6**
> load test against each, **on the same machine**, with the services running **one at a
> time** (no CPU contention → valid internal comparison). Everything is reproducible via
> [`benchmark/run.sh`](benchmark/run.sh) (`cd docs/en/server/benchmark && ./run.sh`).

### 6.1 Measurement conditions

- **Machine**: Apple **M2 Max, 12 cores**, Docker containers (OrbStack).
- **k6 load**: profile common to all four, steps 50 → 100 → 200 VUs (~2 min 45),
  deliberately **shorter** than the article (what matters is **equal conditions** across
  languages, not the duration).
- **Config**: Go (goroutines) and Rust (Actix, one worker per core) use all 12 cores by
  default; **Python = uvicorn with 12 workers** (one per core) to get around the GIL;
  **TypeScript = Node + cluster, 12 workers** (same reason: Node is single-threaded).
- **Dataset**: 80 synthetic texts, pairs drawn at random.

### 6.2 Raw results

| Metric | **Rust / Actix** | **TypeScript / Hono** (12 w.) | **Python / FastAPI** (12 w.) | **Go / Fiber** |
|---|---:|---:|---:|---:|
| Total requests | 10,782,249 | 7,837,495 | 3,913,233 | 3,660,333 |
| Failures | **0** | **0** | **0** | **0** |
| **Throughput (req/s)** | **65,344** | **47,499** | **23,716** | **22,183** |
| Mean latency | 1.00 ms | 1.62 ms | 4.69 ms | 5.04 ms |
| Median latency (p50) | 0.52 ms | 0.93 ms | 3.81 ms | 0.69 ms |
| p90 | 2.51 ms | 3.85 ms | 9.44 ms | 18.21 ms |
| p95 | 3.51 ms | 5.32 ms | 11.48 ms | 29.83 ms |
| Max latency | 30.0 ms | 157.7 ms | 69.0 ms | 201.7 ms |
| **Peak memory (container)** | **15 MiB** | 2,395 MiB | 513 MiB | 46 MiB |

*(Columns sorted by decreasing throughput.)*

### 6.3 Analysis

- **Rust dominates**: ~**65,000 req/s**, the lowest latencies at **every** percentile,
  and by far the smallest memory footprint (**15 MiB**). Confirms the ranking of
  the article (Rust > Go).
- **Surprise: TypeScript/Hono is 2nd** (**47,500 req/s**, i.e. **~2× Go**), with
  excellent latencies (p95 5.3 ms). The V8 JIT is very efficient on this kind of work
  (strings + numbers), and the **cluster** mode uses all 12 cores. **But** it costs
  **≈ 2.4 GB of RAM** (12 Node processes), i.e. **~52× the memory of Go**.
- **Go ≈ Python in raw throughput** (22.2k vs 23.7k) — to be acknowledged honestly. Go has an
  **excellent median** (0.69 ms) but a **long latency tail** (p95 **29.8 ms**,
  max **202 ms**): this is the **signature of Garbage Collector pauses** under load,
  exactly the criticism made in a comment on the article. Python is more consistent here
  but slower at the centre (p50 3.81 ms).
- **The real discriminator is memory per unit of throughput.** Go gets ~22k req/s for **46 MiB**;
  Python ~24k req/s for **513 MiB** (**~11×**); TypeScript ~47k req/s for **2,395 MiB**
  (**~52×**). Rust is unbeatable on both axes. Python and TS pay dearly for the
  multi-process approach that works around their single-threaded model.
- **Reliability**: **0 failures** for all four over several million requests.

### 6.4 Limits (to be defended)

- **CPU micro-benchmark** with short texts: a good part of the cost is HTTP/JSON, which
  favours runtimes with optimised HTTP (Hono/V8) and does not reflect AREA's real
  **I/O-bound** profile.
- Figures tied to the machine (M2 Max) and to Docker; **not comparable** with those of the article
  (section 5). They are worth **only relative to one another**.
- Python and TypeScript are measured in their **best** config (12 workers); with
  **1 worker** they would be several times slower on this CPU task.
- TypeScript is tested on **Node**; **Bun** or **Deno** would give different figures
  (often better). The result therefore also depends on the **runtime**, not only on Hono.

---

## 7. Comparative security of the four candidates

The subject makes **security** an explicit selection criterion. For a *server
language*, security is not played out at the application code level (identical whatever the
language) but on four structural axes: **memory safety**, **type safety /
input validation**, the **supply-chain surface** (dependencies) and the
**attack surface of the deployed artefact**, completed by **tooling** (vulnerability
scanning, static analysis).

### 7.1 Comparison table

| Security axis | **Go** | **Rust** | **Python** | **TypeScript** (Node) |
|---|---|---|---|---|
| Memory safety | Safe (GC + checked bounds); **data races possible** | **Guaranteed at compile time**: no *use-after-free*, no *data race* | Safe (GC), dynamic execution | Safe (V8 GC) |
| Typing / input validation | Compiled static; `go-playground/validator` | Strict static; `serde` rejects any non-conforming field | **Dynamic**; **Pydantic** (strong but at run time) | Static at write time (erased at run time); `zod` |
| Dependency surface | **Low** (rich stdlib, "few deps" culture) | Medium (*crate* trees sometimes deep) | High (PyPI, transitive deps) | **The highest** (`node_modules`, #1 target of supply-chain attacks) |
| Dependency integrity | `go.sum` (checksums) + proxy/sumdb | `Cargo.lock` + registry | `pip` + pinned hashes | `package-lock.json` (integrity) |
| Vulnerability scan | **`govulncheck`** (official Go) | **`cargo-audit`** (RustSec database) | `pip-audit` | `npm audit` |
| Static security analysis (SAST) | `gosec`, `go vet`, `staticcheck` | `clippy` | `bandit` | `eslint-plugin-security` |
| Deployed artefact | **Static binary** → `scratch`/`distroless` image, **no interpreter or shell** | **Static binary** → `distroless` image | Interpreter + libs in the image (surface ++) | Node runtime + `node_modules` (surface ++) |
| Secrets management | via environment variables (no language specificity) | same | same | same |

### 7.2 Analysis

1. **Memory safety — Rust's advantage.** Rust is the **only** one to guarantee *at compile time*
   the absence of memory corruption **and of *data races***. Go, Python and TypeScript are memory-safe
   thanks to the GC and run-time bounds checks, but **Go does not prevent
   *data races*** (a concurrency bug that can become a vulnerability) — this is compensated by the
   **`-race` detector enabled in CI**. All four escape the classes of C/C++ bugs anyway
   (buffer overflows, *use-after-free*). For AREA's threat model — a web API
   that consumes untrusted HTTP input and delegates most of the work to proven
   libraries, without parsing binary formats in *unsafe* code — this axis is **less decisive** than
   the supply chain.
2. **Input validation — "never trust the client".** This is an architecture principle
   of AREA. Static typing (Go, Rust, TS) eliminates a class of errors before
   execution; Python relies on **Pydantic** (strong validation, but at run time). All
   four allow rigorous validation; what matters is **discipline** and
   **server-side** validation, already imposed by the architecture.
3. **Supply chain — the real #1 risk.** For a web back end today, the dominant
   vector is the compromised third-party dependency. **Node/npm** has by far the largest
   surface and the worst track record (*event-stream*, *colors*, *node-ipc*…). **Python/PyPI** is
   also wide (typosquatting). **Go** covers HTTP, crypto, JSON and more in its
   **standard library** → far **fewer third-party dependencies**, with `go.sum`
   integrity and the official **`govulncheck`** tool. **Rust** sits in between.
4. **Attack surface of the artefact.** Go and Rust produce a **static binary** → a
   `scratch`/`distroless` image **with no shell, no interpreter, no package manager**: minimal
   surface. Python and Node ship an interpreter and many files.

### 7.3 Security verdict for AREA

- The safest **in absolute terms** is **Rust** (compile-time memory safety). But for
  AREA's profile, the **decisive** axes are the **dependency surface** and the **attack surface
  of the artefact**, not low-level memory bugs.
- On these axes, **Go is excellent**: centred on the stdlib (few deps), `go.sum` integrity,
  official and proven **`govulncheck`** + `gosec`, and a static binary deployable in a
  **minimal** image. Its only weakness against Rust (possible *data races*) is **covered by the
  `-race` detector in CI**.
- **Node/TS** carries the **biggest supply-chain risk** (npm), and **Python**'s **dynamic**
  typing slightly weakens the input-contract guarantees (compensated by Pydantic).
- **Conclusion:** Go's security posture is **solid and well suited to AREA**, and it does not
  contradict the choice based on performance/memory — **it reinforces it**.

---

## 8. Decision and justification

> ### ✅ Server technology chosen: **Go**

The choice is between **four** serious candidates. Our measurements (section 6) show that
**Rust is the fastest and lightest**, that **TypeScript/Hono is surprisingly fast**
but **very hungry for memory**, and that **Go and Python** hold their own in throughput — Go
clearly winning on **memory**. For *this* project, Go offers the best compromise.

### Why Go for AREA

1. **"Sufficient and reliable" performance.** In our benchmark, Go holds **22,000 req/s**
   with **0 failures** on a CPU-intensive task — well beyond the real needs of AREA,
   which has no millisecond latency constraint.
2. **I/O-bound profile.** The core of AREA (service polling, webhooks, DB, OAuth) is
   dominated by network I/O, where Rust's raw advantage fades. Go's **goroutines**
   handle thousands of concurrent connections/tasks with a simple model —
   **without** the memory cost of Python's or Node's multi-process approach.
3. **Decisive memory footprint.** 46 MiB, against **513 MiB** (Python) and **2,395 MiB**
   (TypeScript/Node) at comparable or higher throughput. For a **multi-container Docker
   Compose** stack (server + DB + reverse proxy…) running on a dev machine or a
   small VPS, this is the most concrete argument: **~11× less** than Python, **~52× less**
   than Node.
4. **Compiled static typing.** Like Rust and TypeScript (and unlike Python), Go is
   typed — an asset for an **OpenAPI API contract** shared between the server and the clients
   developed in parallel.
5. **Productivity and deployment.** Simplicity close to Python, but a **single static
   binary** (`CGO_ENABLED=0`) trivial to containerise, fast compilation, standard tooling
   (`go fmt`, `go test`, `go vet`). Rust's learning curve would cost too much time on a
   constrained school project.
6. **Solid security posture** ([section 7](#7-comparative-security-of-the-four-candidates)).
   Low dependency surface (rich stdlib), `go.sum` integrity, official `govulncheck`
   scan + `gosec`, and a static binary deployable in a minimal image — at the price of a
   single point of vigilance (*data races* not forbidden by the compiler), covered by `-race` in CI.

### Why not Rust / Python / TypeScript

- **Rust** remains unbeatable in **perf/memory** (3× faster, 3× lighter than Go), but
  that is not AREA's need (I/O-bound), and its **learning curve** (ownership,
  lifetimes, borrow checker) is too costly for the schedule.
- **TypeScript/Hono** is a **real contender**: ~2× Go's throughput, typed, and it shares
  the **front-end language** (web client in TS) — a real productivity argument. But its
  memory footprint (**~2.4 GB** in a 12-worker cluster) is prohibitive for our
  multi-container stack, and the subject **discourages blurring the client/server boundary**
  and values broadening skills — a Go back end enforces a clear separation.
- **Python/FastAPI** offers the best development velocity and an immense ecosystem, but the
  **GIL** forces multi-process (memory ~11× Go), with dynamic typing that is less safe for
  a strict API contract.

### Summary

| Priority | Ranking |
|---|---|
| Raw speed / maximum throughput | **Rust** > TypeScript > Python ≈ Go |
| Consistent latency under load | **Rust** > TypeScript > Python > Go (GC tail) |
| Memory footprint | **Rust** (15 MB) > **Go** (46) ≫ Python (513) ≫ TS (2,395) |
| Development speed | **Python** ≈ **TypeScript** ≈ **Go** |
| Language shared with the front end | **TypeScript** |
| "Out of the box" reliability | **Tie** (0 failures everywhere) |
| I/O concurrency at low memory | **Go** (goroutines) |
| Typing / robust API contract | **Rust** ≈ **Go** ≈ **TypeScript** |
| Memory safety (compile-time guarantee) | **Rust** (alone) |
| Security surface (deps + artefact) | **Rust** ≈ **Go** > Python > TypeScript |
| **Overall fit for AREA's need** | **Go** |

For AREA's profile — an **I/O-bound** service to be delivered **quickly**, **as a team**, with a
**low memory footprint** and **safe typing** — **Go is the best compromise**:
almost as simple as Python/TS, much lighter, and performant enough where Rust would be
costly tailor-made work.

> **Security.** The detailed comparison (memory safety, supply chain, attack
> surface, tooling) is in [section 7](#7-comparative-security-of-the-four-candidates). In
> summary: **Rust** is the safest in memory (guaranteed at compile time), but for AREA's threat
> model (a web API exposed to untrusted input) the decisive axes are the
> **dependency surface** and the **attack surface of the artefact**, where **Go** (rich stdlib,
> static binary, `govulncheck`/`gosec`) is excellent and **supports** the choice.

---

## 9. References

- Dmytro Misik, *Go vs. Rust: Web Service Performance* — Medium, 6 Dec. 2024:
  https://medium.com/@dmytro.misik/go-vs-rust-web-service-performance-7fb10bbf9a9f
- Source code of the article: https://github.com/misikdmytro/text-similarity
- **Our reproducible benchmark**: [`benchmark/`](benchmark/) (see `benchmark/README.md`)
- Fiber (Go web framework): https://gofiber.io
- Actix-web (Rust web framework): https://actix.rs
- FastAPI (Python web framework): https://fastapi.tiangolo.com
- Uvicorn (ASGI server): https://www.uvicorn.org
- Hono (TypeScript web framework): https://hono.dev
- Node.js `cluster`: https://nodejs.org/api/cluster.html
- k6 (load-testing tool): https://k6.io
- `govulncheck` (Go vulnerability scanner, official): https://go.dev/blog/govulncheck
- `gosec` (Go security static analysis): https://github.com/securego/gosec
- RustSec / `cargo-audit`: https://rustsec.org
- `pip-audit` (Python): https://pypi.org/project/pip-audit/
- Go *data race* detector (`-race`): https://go.dev/docs/en/articles/race_detector
- Server choice ADR: [`docs/en/adr/0001-technologie-serveur.md`](../adr/0001-technologie-serveur.md)
