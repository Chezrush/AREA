# Journal des décisions d'architecture (ADR)

Chaque décision d'architecture notable fait l'objet d'un **ADR** (Architecture Decision Record) :
contexte, vraies alternatives, décision, conséquences, statut et date. Une option écartée l'est
*pour ce projet*, pas parce qu'elle serait mauvaise en général. Une décision peut être remplacée
par un ADR ultérieur qui documente la raison et le coût du changement.

Format : `NNNN-titre-court.md`, numérotation croissante.

| N° | Titre | Statut | Date | Remplacé par |
|---|---|---|---|---|
| [0001](0001-technologie-serveur.md) | Technologie du serveur applicatif : Go | Accepté | 2026-11-30 | — |
| [0002](0002-technologie-persistance.md) | Technologie de persistance : PostgreSQL | Accepté | 2026-12-01 | — |

## À venir (jalon Plan)

- Technologie du **client front-end** (+ comparatif).
- **Méthode de gestion de projet** et outils.
- **CI/CD** sur `Chezrush/AREA` et resynchronisation du miroir Epitech.
- Identification, planification et **persistance des événements** des hooks (jalon MVP).
