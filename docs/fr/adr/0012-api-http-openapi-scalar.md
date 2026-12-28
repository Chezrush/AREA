> **Traduction** de [`adr/0012-api-http-openapi-scalar.md`](../../en/adr/0012-api-http-openapi-scalar.md). En cas d'écart, la version anglaise fait foi.

# ADR 0012 : API HTTP, net/http, OpenAPI écrit d'abord et documentation Scalar

- **Statut** : Proposé, à valider par le groupe
- **Date** : 2026-12-05
- **Décideurs** : val (Chezrush), à confirmer en séance (gab porte T018, raph et jerem appellent l'API)
- **Jalon** : MVP
- **Remplace** : —
- **Remplacé par** : —

## Contexte

Le sujet impose un contrat OpenAPI servi par le serveur, avec une interface navigable, qui couvre chaque
endpoint appelé par les clients, réponses d'erreur comprises, et un test qui échoue quand
l'implémentation et la description divergent. L'ADR 0001 citait Fiber « comme point de départ, non
figé ». La gateway (ADR 0011) est la seule à servir cette API.

## Alternatives réelles

**Framework HTTP**

| Option | Contre, pour ce projet |
|---|---|
| **net/http** (stdlib, routeur avec méthodes et paramètres depuis Go 1.22) | Un peu plus de code pour les middlewares |
| Fiber | Basé sur fasthttp, non compatible net/http : oapi-codegen (mode strict), kin-openapi et l'instrumentation OpenTelemetry standard ne s'y branchent pas directement |
| chi | Bon choix, mais une dépendance de plus pour ce que la stdlib fait désormais |
| Gin, Echo | Plus lourds que chi, sans apport ici |

**Lien entre le code et le contrat**

| Option | Contre, pour ce projet |
|---|---|
| **Contrat écrit d'abord + oapi-codegen (strict server)** | Code généré à régénérer à chaque changement du contrat |
| Handlers écrits à la main + test de conformité seul | La divergence n'est détectée qu'aux tests, et seulement sur les cas testés |
| Contrat généré depuis le code (swaggo) | Swagger 2.0, annotations qui dérivent du code : contraire à « le contrat fait foi » |

**Interface navigable** : Swagger UI (prévue dans `methode-et-outils.md`), Redoc (lecture seule, sans
essai de requête) ou Scalar (essai de requêtes, exemples de code, recherche).

## Décision

- **net/http** de la bibliothèque standard pour la gateway.
- **`server/api/openapi.yaml` écrit d'abord** (OpenAPI 3.0.3, en anglais depuis #57). **oapi-codegen** en
  génère les types et une interface « strict server » : une opération ajoutée au contrat sans être
  implémentée, ou une réponse d'un type non déclaré, **empêche la compilation**.
- **Test de conformité** (`internal/gateway/httpapi/contract_test.go`) : chaque réponse réelle est
  validée par kin-openapi (statut, en-têtes, Content-Type, schéma du corps), et le contrat lui-même,
  exemples compris, est validé. Vérifié en modifiant volontairement le contrat : le test échoue.
- **Erreurs au format RFC 9457** (`application/problem+json`), un schéma `Problem` unique, avec une
  extension `errors[]` (champ, code stable, message avec suggestion) pour les erreurs de validation
  liées aux champs, comme le demande l'accessibilité des formulaires. Le détail d'une erreur 500 n'est
  jamais renvoyé au client.
- **Versionnement par préfixe `/v1`** pour les routes métier. `/health`, `/openapi.yaml` et `/docs`
  restent hors préfixe.
- **`X-Request-ID`** sur chaque réponse, repris de la requête s'il est valide, propagé aux services en
  gRPC et présent dans chaque ligne de journal.
- **Scalar** sur `GET /docs`, chargé depuis jsDelivr **en version figée avec un hash d'intégrité
  (SRI)** : un script modifié côté CDN est refusé par le navigateur. Le contrat brut est servi sur
  `GET /openapi.yaml`, embarqué dans le binaire.

## Conséquences

**Positives**

- Le contrat ne peut pas dériver du code sans casser la compilation ou la CI (job « Code généré à jour »).
- Aucune dépendance de framework HTTP ; compatibilité avec tout l'écosystème net/http.

**Négatives, compromis assumés**

- `/docs` a besoin d'un accès réseau à jsDelivr. `/openapi.yaml` fonctionne sans.
- La production répond `404` sur les deux : ils servent aux développeurs, qui ont le staging et leur machine.
  Cela ne cache rien de secret, puisque le contrat est dans le dépôt public ; les routes restent protégées par
  la session et la validation. L'interface navigable que demande le sujet se montre sur le staging ou sur la
  pile locale.
- OpenAPI 3.0 et non 3.1 : oapi-codegen ne gère pas encore complètement la 3.1.
- Chaque réponse doit redéclarer l'en-tête `X-Request-ID` et la réponse `default` dans le contrat :
  c'est verbeux, mais exact.
- Le passage de Fiber à net/http ne contredit pas l'ADR 0001 (« framework non figé ») et n'a coûté
  aucune réécriture : aucun code Fiber n'existait.
