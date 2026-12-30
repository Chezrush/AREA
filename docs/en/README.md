# Documentation

French translation: [README.md](../fr/README.md). This English tree is the reference: if the two differ, English wins.

## Layout

The documentation lives in two trees with the same paths and the same file names
([code contract](CODE_CONTRACT.md), section 4):

- `docs/en/` is written first and is the reference.
- `docs/fr/` is its French translation. Each page starts with a line marking it as a translation.
- A file that is not text (spike code, benchmark results, `plan/taches.csv`, images),
  or that records the output of a command (`features/ai-prompt/comparisons/`), exists once, under
  `docs/en/`. The French pages link to it there.

A pull request that changes an English page updates its French page in the same pull request.

## Where to start

| Page | What it answers |
| --- | --- |
| [Architecture overview](architecture/README.md) | What the services do, what is built and what is planned |
| [Architecture decisions](adr/README.md) | Why each technology and each structure was chosen |
| [Code contract](CODE_CONTRACT.md) | The rules every change follows, and the tool that checks each one |
| [SYS-OBS](features/sys-obs.md), [its demo](demo/sys-obs-demo.md) | Where each observability criterion can be seen, and how to show it |
| [The workflow file](server/area-file-format.md) | The format of an exported workflow, what it never holds and what its digest proves |
| [The official templates](server/official-templates.md) | How the Store works and how to add a template |
| [AI-PROMPT](features/ai-prompt.md) | Where each criterion of the versioned prompts can be seen, and how to go back to an older version |
| [Deployment](deployment.md) | Staging and production on a server |
| [Identity library](authkit.md) | How to wire `authkit` into a Go service and how to use it |
| [Platform roles](platform-roles.md) | What each role of the staff may do, and how the owner is set |
| [Second factor](second-factor.md) | Authenticator application, passkeys and recovery codes: routes, library and configuration |
| [Forgotten password](password-reset.md) | The reset link by e-mail: routes, what it closes and keeps, limits |
| [Audit log](audit-log.md) | What is recorded of the back-office actions, what protects it and the limits of that protection |
| [Backups](backups.md) | Schedule, restore and limits of the database copies |
| [Continuous integration](ci.md) | The jobs that run on every pull request |
| [Vulnerable dependencies](security/dependencies.md) | How they are found, what they block and who is told |
| [Providers](providers/github.md) | How each third-party service is connected (one page per provider) |
| [Plan documents](plan/README.md) | The planning milestone: feature selection, tasks, quality scenarios |

## History of this layout

Until 2026-12-21 the documentation lived in `doc/`, and part of it had been written in French first.
On that date `doc/` moved to `docs/en/`, and the documents that existed only in French were translated
into English. For those documents the French page is the original text, and the English page is the
translation made on that date. From then on every page is edited in English first and translated.

The file names of the ADRs written in French before 2026-12-10 (for example
`0001-technologie-serveur.md`) are kept: they are identifiers that other documents and the code refer to.
