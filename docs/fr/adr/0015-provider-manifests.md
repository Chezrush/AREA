> **Traduction** de [`adr/0015-provider-manifests.md`](../../en/adr/0015-provider-manifests.md). En cas d'écart, la version anglaise fait foi.

# ADR 0015 : Fournisseurs déclarés par des manifestes

- **Statut** : Proposé, accepté quand le groupe approuve la pull request qui l'ajoute
- **Date** : 2026-12-13
- **Décideurs** : le groupe
- **Jalon** : MVP
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Le sujet demande des services, des actions et des réactions que le serveur déclare et que les clients
découvrent : aucun client ne code le catalogue en dur, et ajouter un service ne doit pas toucher le moteur
de workflows. La section 19 du contrat de code fixe la cible : un dossier, un manifeste et une ligne
d'enregistrement.

Les mêmes déclarations ont plusieurs lecteurs : les clients construisent leurs écrans et leurs formulaires
à partir d'elles (`/about.json`), `workflow` vérifie les références par rapport aux clés publiées,
`engine` lit les intervalles de polling et si une réaction peut être répétée, et `connector` a besoin des
points d'accès OAuth.

## Options considérées

| Option | Pour | Contre |
| --- | --- | --- |
| **Un manifeste YAML par fournisseur, embarqué dans `connector`** | Déclarations lues et relues sans Go ; un seul endroit par fournisseur ; vérifié en CI et au démarrage | Un format à valider nous-mêmes ; une bibliothèque YAML (`go.yaml.in/yaml/v3`) ; le manifeste et les handlers peuvent diverger |
| Déclarations sous forme de structures Go | Vérifiées par le compilateur ; aucun parsing | Déclarations mélangées au code ; des règles comme « les deux langues sont présentes » demandent encore une vérification à l'exécution |
| Lignes en base de données | Changées sans livraison | Un nouveau composant a besoin d'un handler, donc une livraison quand même ; une migration pour chaque changement ; rien à relire dans un seul fichier |
| Fichiers JSON | Bibliothèque standard seulement | Pas de commentaires, pénible à écrire à la main |

## Décision

Chaque fournisseur est un dossier `server/internal/connector/providers/<name>/` avec un `manifest.yaml`,
embarqué dans le binaire, et une ligne dans `providers/all.go`.

**Exception (2026-12-28) : `ai`.** Son manifeste est embarqué comme les autres, mais l'`enum` de
`prompt_version` est la liste des fichiers de prompts trouvés au démarrage de `connector`, pour qu'une
nouvelle version de prompt ne demande aucun changement de code. Son module dépend donc de la
configuration, et son chargement peut échouer : `cmd/connector/main.go` l'ajoute à `providers.All()`, au
lieu d'une ligne dans `all.go`. Les tests de `providers` le vérifient avec les autres. Un fournisseur dont
le catalogue est fixe n'utilise pas cette exception.

`internal/connector/catalog` lit au démarrage tous les manifestes enregistrés, au format
`manifest_version: 1` :

- une clé inconnue, une traduction manquante, un paramètre sans libellé ou un type inconnu est une erreur,
  et `connector` ne démarre pas ;
- un test construit le catalogue à partir des fournisseurs enregistrés, pour qu'une telle erreur fasse
  d'abord échouer la CI ;
- `catalog_version` est un condensé SHA-256 du catalogue construit, et c'est l'`ETag` de `/about.json` ;
- les secrets ne sont jamais dans un manifeste : il nomme les variables d'environnement qui les
  contiennent.

Les paramètres sont un petit sous-ensemble de JSON Schema (`type`, `required`, `properties`, et par
propriété `label`, `enum`, `format`, `minLength`, `maxLength`, `minimum`, `maximum`, `pattern`), celui que
publie le contrat de l'API. `label` n'est pas du JSON Schema standard : il est obligatoire, pour qu'un
client puisse afficher un formulaire pour un nouveau service dans les deux langues sans aucun changement.

## Conséquences

- Ajouter un fournisseur change `/about.json` sans changement de client ni de moteur.
- Changer le catalogue demande une livraison de `connector`.
- L'`ETag` suit le catalogue de `connector`, pas le corps que `gateway` construit à partir de lui. Une
  livraison qui publie un nouveau champ du même catalogue doit changer le condensé, sinon un client garde
  l'ancien document jusqu'à ce qu'un manifeste change.
- Un test de `providers` vérifie que chaque action ou réaction déclarée a un handler.
- `pattern` est vérifié avec la syntaxe RE2 de Go, alors que les clients l'exécutent en JavaScript : un
  manifeste doit rester dans ce que les deux lisent.
- Un changement incompatible du format ou de `/about.json` fait monter `manifest_version` ou
  `schema_version`.
