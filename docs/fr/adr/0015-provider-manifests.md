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
`personal: true` n'est pas standard non plus : il marque une valeur secrète ou propre au compte de
l'utilisateur, qu'un [workflow exporté](../server/area-file-format.md) laisse de côté.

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

## Mise à jour du 27/12/2026 : ce que montrent les écrans

Les écrans des services montrent ce qu'AREA peut faire chez un service, une marque et une couleur, et le
Store range par catégorie. Un manifeste les déclare désormais, pour qu'aucun client ne tienne une table
des services (#483) :

- `category` : `dev`, `streaming`, `music`, `organization` ou `communication` ;
- `display` : une marque (`mark`) de deux lettres et une couleur (`color`), le nom d'un jeton de
  `packages/ui-tokens` et non une valeur, car chaque thème a la sienne ;
- `permissions` : ce que permet chaque scope, dans les deux langues. Chaque scope de `auth` en demande au
  moins une, et le texte dit ce que le scope donne, pas seulement ce que le produit en fait.

Les trois sont obligatoires dans un manifeste et facultatifs dans `/about.json` : `schema_version` reste
à 1.

## Mise à jour du 27/12/2026 : les choix d'un paramètre

Un paramètre comme un dépôt ou une playlist se choisit dans une liste que seul le fournisseur connaît
(#485). Un manifeste déclare ses listes sous `option_sources`, et un paramètre en nomme une avec le mot-clé
`options` (`source`, et `dependsOn` quand la liste dépend d'un autre paramètre). Comme `label`, il n'est
pas du JSON Schema standard et ne change rien à la validation : une valeur saisie ou une `{{ référence }}`
reste valide, donc un client qui l'ignore, ou qui reçoit une erreur, garde son champ de texte.

Chaque source a un handler dans le module de son fournisseur, comme les composants. `connector` la lit
avec la connexion de l'utilisateur, page par page, cherche dans les pages et les garde pendant
`CONNECTOR_OPTIONS_CACHE_TTL` (60 s) dans la mémoire du processus. La connexion est lue d'abord à chaque
requête : une connexion absente ou perdue est annoncée comme telle, jamais avec des choix gardés plus tôt.
