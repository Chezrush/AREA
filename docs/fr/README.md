> **Traduction** de [`README.md`](../en/README.md). En cas d'écart, la version anglaise fait foi.

# Documentation

## Organisation

La documentation vit dans deux arbres, avec les mêmes chemins et les mêmes noms de fichiers
([contrat de code](CODE_CONTRACT.md), section 4) :

- `docs/en/` est écrit en premier et fait référence.
- `docs/fr/` en est la traduction française. Chaque page commence par une ligne qui la marque comme traduction.
- Un fichier qui n'est pas du texte (code de spike, résultats de benchmark, `plan/taches.csv`, images),
  ou qui garde la sortie d'une commande (`features/ai-prompt/comparisons/`), n'existe qu'une fois, sous `docs/en/`. Les pages françaises y renvoient.

Une pull request qui change une page anglaise met à jour sa page française dans la même pull request.

## Par où commencer

| Page | Réponse à |
| --- | --- |
| [Vue d'ensemble de l'architecture](architecture/README.md) | Ce que font les services, ce qui est construit et ce qui est prévu |
| [Décisions d'architecture](adr/README.md) | Pourquoi chaque technologie et chaque structure ont été choisies |
| [Contrat de code](CODE_CONTRACT.md) | Les règles de chaque changement, et l'outil qui vérifie chacune |
| [SYS-OBS](features/sys-obs.md), [sa démo](demo/sys-obs-demo.md) | Où observer chaque critère d'observabilité, et comment le montrer |
| [Le fichier d'un workflow](server/area-file-format.md) | Le format d'un workflow exporté, ce qu'il ne contient jamais et ce que prouve son empreinte |
| [Les modèles officiels](server/official-templates.md) | Comment marche le Store et comment ajouter un modèle |
| [AI-PROMPT](features/ai-prompt.md) | Où observer chaque critère des prompts versionnés, et comment revenir à une version plus ancienne |
| [Déploiement](deployment.md) | Staging et production sur un serveur |
| [Bibliothèque d'identité](authkit.md) | Comment brancher `authkit` dans un service Go et comment s'en servir |
| [Rôles de la plateforme](platform-roles.md) | Ce que chaque rôle de l'équipe peut faire, et comment fixer le titulaire |
| [Second facteur](second-factor.md) | Application d'authentification, passkeys et codes de secours : routes, bibliothèque et configuration |
| [Mot de passe oublié](password-reset.md) | Le lien de réinitialisation par e-mail : routes, ce qu'il ferme et garde, limites |
| [Journal d'audit](audit-log.md) | Ce qui est gardé des actions du back-office, ce qui le protège et les limites de cette protection |
| [Sauvegardes](backups.md) | Fréquence, restauration et limites des copies de la base |
| [Intégration continue](ci.md) | Les jobs lancés à chaque pull request |
| [Dépendances vulnérables](security/dependencies.md) | Comment elles sont trouvées, ce qu'elles bloquent et qui est prévenu |
| [Fournisseurs](providers/github.md) | Comment chaque service tiers est connecté (une page par fournisseur) |
| [Documents du plan](plan/README.md) | Le jalon Plan : sélection des fonctionnalités, tâches, scénarios de qualité |

## Historique de cette organisation

Jusqu'au 2026-12-21, la documentation vivait dans `doc/`, et une partie avait d'abord été écrite en français.
À cette date, `doc/` a été déplacé vers `docs/en/`, et les documents qui n'existaient qu'en français ont été
traduits en anglais. Pour ces documents, la page française est le texte d'origine, et la page anglaise est la
traduction faite ce jour-là. Depuis, chaque page est modifiée d'abord en anglais, puis traduite.

Les noms de fichiers des ADR écrits en français avant le 2026-12-10 (par exemple
`0001-technologie-serveur.md`) sont conservés : ce sont des identifiants auxquels d'autres documents et le code renvoient.
