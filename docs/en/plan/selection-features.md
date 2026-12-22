# Selection of the additional features

- **Status**: **Decided by the group** on 2026-12-01 (can be revised only once, at the MVP)
- **Detailed sheets**: [`features/fiches-sec.md`](features/fiches-sec.md) (SEC-AUTH, SEC-GDPR) and
  [`features/fiches-sys-ai-eng.md`](features/fiches-sys-ai-eng.md) (AI-PROMPT, SYS-K8S, SYS-OBS).
  **ENG-ASYNC, ENG-RETRY and AI-REVIEW do not have a sheet yet** (task to do, see the end).

## Rules (`area-project.pdf`)

M = 4, so **D ≥ 8**, S ≥ 5 of which at least half in OAuth2, A + R ≥ 10. A feature with a single
criterion that cannot be observed is worth **0**. At the MVP, at least **1/3 of the points** must be observable.

## Selection: 18 points, 4 domains

| Owner | Feature | Pts | Domain | Estimated cost (person-days) |
|---|---|---|---|---|
| raph (gigabyteZ390) | SEC-AUTH Authentication hardening | 2 | SEC | 4-6 (sheet) |
| raph (gigabyteZ390) | SEC-GDPR Personal data compliance | 2 | SEC | 4-5 (sheet) |
| gab | ENG-ASYNC Asynchronous execution | 3 | ENG | 5-8 (*estimate without a sheet*) |
| gab | ENG-RETRY Retries and idempotency | 2 | ENG | 4-6 (*estimate without a sheet*) |
| jerem (R0GW1N) | AI-PROMPT Prompt versioning | 1 | AI | 2-3 (sheet) |
| jerem (R0GW1N) | AI-REVIEW Human validation | 2 | AI | 4-6 (*estimate without a sheet*) |
| val | SYS-K8S Container orchestration | 3 | SYS | 6-9 (sheet) |
| val | SYS-OBS Observability | 3 | SYS | 6-8 (sheet) |
| | **Total** | **18** | SEC 4, ENG 5, AI 3, SYS 6 | **35-51** |

The mapping between GitHub handles and first names is established by the git history only for raph
(gigabyteZ390) and jerem (R0GW1N). The one for gab and val remains to be completed.

**Checks:**
- D = 18 ≥ 8, that is **10 points of margin**: a 3-point feature can be lost and the total stays far above the threshold.
- 4 domains, 2 features per member: each member owns an entire domain.
- **MVP: 6 observable points are needed on 14/12.** Most realistic candidates: ENG-RETRY (2, the
  failure semantics are owed by the common core), AI-PROMPT (1, deterministic implementation), SEC-AUTH (2,
  rate limiting on login), and part of SYS-OBS (logs and run history) or
  of ENG-ASYNC (separate worker). **To be confirmed by each owner.**

## Dependencies and synergies (checked against the catalogue)

- **ENG-RETRY does not depend on ENG-ASYNC** ("*Retries do not require a broker, and this requirement never
  requires ENG-ASYNC*"). But both touch the executor: gab must design them together (work
  queue, retries, dead letter store, idempotence of REActions). The last criterion of ENG-RETRY asks to
  explain how retry, persistence and idempotence depend on one another.
- **ENG-ASYNC requires "*an existing broker or job queue*"**, which contradicts the option chosen in ADR 0006
  hooks (no external queue). ADR 0006 must be revised. A PostgreSQL-backed queue (a single
  component) or a broker (Redis, NATS) are to be compared, and the choice justified.
- **AI-REVIEW**: a suspended run must survive a server restart (persistence of runs, ADR 0004).
  The **mobile** client must list the pending reviews (ADR 0002 Expo). The delay is configurable (set to 1 min
  by the evaluator). No model call, **no need for AI-NODE**.
- **AI-PROMPT**: the instructions live in a versioned artefact outside the code, and a command compares
  two versions on 10 or more inputs, **without a model**, on a deterministic implementation provided by the
  feature. No need for AI-NODE or AI-EVAL. The node that consumes the prompt is to be defined with jerem.
- **SYS-K8S and SYS-OBS**: 6 points and 12 to 17 person-days on a single member. This is the heaviest load. The
  ENG-ASYNC workers lend themselves to scaling in K8S. Multi-instance hooks require the
  `SKIP LOCKED` of ADR 0006.
- **SEC-GDPR**: the export and deletion must cover the SYS-OBS traces and the suspended runs
  of AI-REVIEW.

## Risks to take on before the jury

1. **Unbalanced load**: val 12-17 person-days, jerem 6-9 person-days. To be rebalanced through the common-core tasks.
2. **Three 3-point features** (ENG-ASYNC, SYS-K8S, SYS-OBS): a single missing criterion is enough to
   lose 3 points for each of them.
3. **Three features without a sheet** to date: their criteria are taken up above, but the
   criterion-by-criterion observability remains to be written.
4. **ENG-ADR, SEC-CRYPTO and SYS-BACKUP are not selected**: the ADRs and the encryption of tokens
   remain owed by the common core (documentation of decisions, secrets never exposed), but earn
   no points.

## Selected providers (2026-12-01)

Google, Discord, Spotify, GitHub, Twitch, Microsoft: 6 services in OAuth2, so S = 6 ≥ 5. A + R ≥ 10
remains to be defined on real needs (task T005). Group objective: a **connector library**
that makes it quick to add a provider. This overlaps ENG-EXT (2 points, not selected): a natural
candidate if the selection is revised at the MVP.

## To do after the defence

- Sheets for ENG-ASYNC, ENG-RETRY, AI-REVIEW (same format as the others).
- Realign `taches.csv` (features batch) and `questions-architecture.md` with this selection.
- Revise ADR 0006 hooks for the ENG-ASYNC work queue.
