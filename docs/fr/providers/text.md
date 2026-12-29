> **Traduction** de [`docs/en/providers/text.md`](../../en/providers/text.md). En cas d'écart, la version anglaise fait foi.

# Text

Code : `server/internal/connector/providers/text/`.

Text compose une valeur à l'intérieur d'un workflow. Il n'a aucun compte à connecter et n'appelle aucun
service tiers : une chaîne peut donc être construite et démontrée sans service externe.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `compose` | réaction | `text` (10 000 caractères au plus) | `value` |

`value` est le texte tel qu'il a été écrit, une fois ses références remplacées : `Draft reply` reste tel
quel, et `About: {{ trigger.title }}` reçoit le titre. Une étape suivante le lit avec
`{{ node_<id>.value }}`.

## Règles

- Une référence à une clé qu'aucune étape précédente ne publie est refusée à l'enregistrement du
  workflow (422, `workflow.invalid_reference`).
- La longueur d'un texte qui contient des références n'est connue qu'à l'exécution : au-delà de la
  limite, l'étape échoue alors avec `workflow.invalid_param`.
- Un texte vide est accepté : `{{ trigger.body }}` est vide pour une issue sans description, et les étapes
  suivantes s'exécutent quand même.
- Une valeur remplacée n'est jamais relue : un `{{ … }}` venu d'un service tiers reste du texte simple.
- La réaction n'a aucun effet de bord : la réessayer est toujours sans risque.

## Ce pour quoi il ne compte pas

Text ne compte pas dans le nombre de services exigé par le sujet (S ≥ 5) : il ne répond à aucun besoin
lié à un service tiers. Il n'a pas d'action, donc il ne peut pas démarrer un workflow.
