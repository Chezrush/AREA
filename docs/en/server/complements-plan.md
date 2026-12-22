# Additions to the back-end choice (Plan milestone)

> This file re-reads [`choix-techno-serveur.md`](choix-techno-serveur.md) and
> [ADR 0001](../adr/0001-technologie-serveur.md) against the subject (Milestone 1 - Plan) and
> completes them. It **does not change** the decision. It introduces **no new figure**: every
> value comes from the document or from `benchmark/results/*.json`.
> Checked on 2026-12-01, without re-running the benchmark.

## 1. Verification

Requirement of the subject: *"considers several technologies and evaluates them against relevant criteria
(including security!), documents the comparison performed, and concludes with a concise, justified
final choice, supported with practical evidence"*.

| Criterion of the subject | Status | Evidence |
|---|---|---|
| Several technologies compared | OK | 4 candidates (Go, Rust, Python, TypeScript): `choix-techno-serveur.md` § 2, ADR 0001 "Options considered" |
| Relevant criteria | OK | § 2 (table of 11 criteria), § 8 "Summary" (11 priorities) |
| Security criterion | OK | § 7 (memory safety, validation, dependencies, artefact, tooling) + § 7.3 verdict |
| Comparison matrix | Partial | § 8 "Summary": qualitative ranking, **unweighted**. Numerical matrix proposed in § 2 below |
| Documented comparison | OK | § 3 to § 6 (methodology, code, results, analysis) |
| Reproducible practical proof | OK, with a reservation | `benchmark/run.sh` (executable, `bash -n` OK), `benchmark/README.md` "Run", results `benchmark/results/*.json`. Reservation: `./run.sh` without an argument does not run TypeScript (see § 3) |
| Figures of the document = measured figures | OK | The 36 values of § 6.2 match the JSON files (see § 3) |
| Concise, justified conclusion | OK | § 8 "Decision" (6 reasons) + ADR 0001 "Decision" |
| Limits acknowledged | OK | § 5.3, § 6.4, `benchmark/README.md` "Limits"; completed in § 4 below |

## 2. Weighted matrix

> **Proposal to be validated by the group.** The weights below do not appear in the original
> document. The scores (1 to 5) translate only facts already written, with a reference to the
> source section.

| Criterion | Weight | Go | Rust | Python | TS | Source of the scores |
|---|---:|---:|---:|---:|---:|---|
| Performance (throughput, latency) | 10 | 2 | 5 | 2 | 4 | § 6.2: Rust 65,344 req/s > TS 47,499 > Python 23,716 ≈ Go 22,183; Go's p95 the highest (29.83 ms). Low weight: § 8 point 1, "well beyond the real needs" |
| Memory footprint | 20 | 4 | 5 | 2 | 1 | § 6.2: 15 / 46 / 513 / 2,395 MiB |
| Security | 20 | 4 | 5 | 3 | 2 | § 7.3 and § 8 "Summary": surface "Rust ≈ Go > Python > TypeScript", Rust alone memory-safe at compile time |
| Learning curve and productivity (team of 3, schedule) | 25 | 4 | 1 | 5 | 5 | § 2 (curve gentle / steep / very gentle / gentle; productivity high / low / very high / very high); § 8 "Rust's learning curve too costly for the schedule" |
| Typing, OpenAPI contract | 10 | 5 | 5 | 3 | 5 | § 8 "Summary": "Rust ≈ Go ≈ TypeScript"; Python dynamic (§ 7.1) |
| I/O concurrency at low memory | 15 | 5 | 4 | 3 | 3 | § 8 "Summary": Go in the lead; § 2: Rust native multi-core async, Python and Node single-threaded (event loop) |
| **Weighted total (/500)** | 100 | **405** | 385 | 320 | 320 | |
| **Mean (/5)** | | **4.05** | 3.85 | 3.20 | 3.20 | |

Go calculation: 10×2 + 20×4 + 20×4 + 25×4 + 10×5 + 15×5 = 405.
Rust calculation: 10×5 + 20×5 + 20×5 + 25×1 + 10×5 + 15×4 = 385.

**With these weights, the matrix does not change the decision: Go comes first.**

**Sensitivity, to know for the defence.** The Go / Rust gap rests almost entirely on the
"learning curve" criterion:

- with equal weights (1/6 each), Rust gets 25/30 and Go 24/30;
- with the proposed weights, if Rust goes from 1 to 2 on this criterion, Rust gets 410 and Go 405.

The decision therefore rests on an argument the document acknowledges: for a team of three on
a school schedule, the learning cost of Rust weighs more than its lead in performance
and security (§ 8). The group must be able to defend this weight. It is not the benchmark
figures that settle it.

## 3. Gaps found

**Figures: no gap.** Each value of the § 6.2 table was compared with the JSON files:
`metrics.http_reqs` (count, rate), `metrics.http_req_failed` (rate = 0 for all four),
`metrics.http_req_duration` (avg, med, p(90), p(95), max), `<lang>.mem.json` (`max_mem_mib`:
46.36 / 15.09 / 512.9 / 2,395.136). The roundings are correct. The ratios quoted are too:
"~11×" (512.9 / 46.36), "~52×" (2,395 / 46.36), "~2×" (TS / Go), "3×" (Rust / Go in throughput
and in memory). Duration: `testRunDurationMs` ≈ 165 s, i.e. the "~2 min 45" of § 6.1. Peak: 200 VUs.
Dataset: `load/data.json` does contain 80 texts.

**Gaps other than figures (to be fixed in a separate PR, by the owner of the document):**

1. **`run.sh` does not run TypeScript by default.** The default is `go rust python`
   (`SERVICES=("${@:-go rust python}")`) and the header speaks of a "3-language" benchmark. Yet
   `benchmark/README.md` ("`./run.sh` # the four languages") and § 6 state the opposite.
   To reproduce the four results: `./run.sh go rust python ts`.
2. **The Rust image is not distroless.** § 4 ("*distroless* final image") says so, but
   `services/rust/Dockerfile` ends on `debian:bookworm-slim`. The figures do not change,
   the description does.
3. **Incomplete prerequisites.** The README announces "Docker" only, but `run.sh` also calls
   `curl` and `bc` on the host (health check and memory sampling).
4. **Unpinned images.** `grafana/k6:latest`, `rust:latest`, `alpine`: a later re-run
   may use other versions. This is a reproducibility limit to mention.
5. **Wording of the ADR.** The ADR speaks of "46 MiB against 513 and 2,395 at comparable throughput".
   TypeScript, however, has about 2× the throughput of Go (§ 6.2). § 8 more accurately says "at
   comparable or higher throughput".

## 4. What the proof does not yet demonstrate

- **AREA's profile is not measured.** The benchmark is CPU-bound (TF-IDF). Yet the decision
  relies on an I/O-bound profile (§ 8, point 2), which the document admits it has not measured
  (§ 5.3 point 3, § 6.4). The "goroutines suited to I/O" argument therefore remains theoretical here.
- **The memory peak is approximate.** `docker stats` is sampled every 2 s, so a brief
  peak may escape the measurement. There was only one run per language: no
  repetition, no variance.
- **No Go spike on AREA's real building blocks**: OAuth 2.0 / OIDC flow, `about.json`
  discovery endpoint, OpenAPI generation or validation with a browsable interface, database
  access, hook scheduling. The claim "Go makes the OpenAPI contract easier" has not
  yet been verified by code.
- **The security arguments are documentary.** No run of `govulncheck`, `gosec` or
  `go test -race` is versioned yet.

**Proposed spike (task to be created, not carried out).** It is a small Go service, in
`docs/en/server/spike-io/`, that:

1. exposes `GET /about.json` (static catalogue) and an OpenAPI spec served with a browsable
   interface;
2. exposes an endpoint that calls N simulated third-party services in parallel (mock container with
   configurable latency, for example 200 ms) with a timeout, to show that a slow third party does not
   block the others;
3. reuses `run.sh` and k6 to measure throughput, latency and memory under this I/O profile;
4. runs `govulncheck`, `gosec` and `go test -race` in a documented script.

Acceptance criterion: a single command and committed JSON results, like the current benchmark.
Option: implement the same spike in TypeScript (Hono) to compare on the real profile.

## 5. Sub-choices still open

| Sub-choice | Current state | Status |
|---|---|---|
| Go HTTP framework | Fiber "as a starting point, not fixed" (ADR 0001); alternatives cited in § 2: `net/http`, Gin, Echo | To be validated by the group |
| OpenAPI generation / validation (spec first or code first, tool, divergence test) | Not covered in the document | To be validated by the group |
| Input validation library | `go-playground/validator` cited in § 7.1 | To be validated by the group |
| Database access (driver, ORM or generated SQL) | Depends on the persistence choice (ADR to come) | To be validated by the group |
| OAuth 2.0 / OIDC library | Not covered | To be validated by the group |
| Hook scheduler (goroutines + ticker, task queue…) | Not covered (ADR planned at the MVP milestone, `docs/en/adr/README.md`) | To be validated by the group |
| Production image | § 7 announces `scratch`/`distroless`, but the benchmark uses `alpine` | To be validated by the group |
| CI tooling (`go vet`, `-race`, `govulncheck`, `gosec`, linter) | Announced in § 7 and § 8, not set up | To be validated by the group |
| Go version | 1.23 in the benchmark (`benchmark/README.md`) | To be validated by the group |
