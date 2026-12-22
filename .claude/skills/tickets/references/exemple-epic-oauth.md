# Exemple de référence : epic « Connecter les services tiers en OAuth 2.0 »

Cette epic sert de modèle à l'équipe. Pour en écrire une autre, recopier la structure (epic, puis stories) et adapter le contenu. Les numéros `T0xx` renvoient à `docs/en/plan/taches.csv`.

## Comment on découpe

1. **L'epic** décrit un résultat produit et ses critères de fin, pas des tâches.
2. **Une story par valeur livrable**, du point de vue d'un acteur. Ici : un socle commun (le flux OAuth générique), puis **une story par fournisseur**, parce que chaque fournisseur a sa propre application à déclarer, ses scopes et ses particularités, et qu'il est porté par une personne différente.
3. Ce qui touche les deux clients (liste des services connectés) est une story par client quand deux personnes s'en chargent.
4. La documentation exigée par le socle (lien identités ↔ comptes, cycle de vie des jetons) est une tâche `type:docs` sous la même epic.
5. **Hors de cette epic** : la connexion *au produit* par Google ou Microsoft en **OIDC** (epic Comptes, T047–T048). OIDC dit *qui* est l'utilisateur ; OAuth 2.0 dit *ce que* le produit peut faire pour lui chez un Service. On ne mélange pas les deux.

---

## Epic

**Titre** : `[Epic] Connecter les services tiers en OAuth 2.0`
**Labels** : `type:epic`, `area:auth`, `area:services`
**Milestone** : `Final Product` · **Responsable** : val (Chezrush) · **Priorité** : P0

```markdown
## Objectif
Un utilisateur connecte ses comptes Google, Discord, Spotify, GitHub, Twitch et Microsoft
au produit, pour que les hooks et les réactions de ses workflows agissent en son nom,
même quand aucun client n'est ouvert.

## Pourquoi
- Socle commun : « accès délégué » et S ≥ 5 services dont au moins la moitié en OAuth2.
- Sans services connectés, aucun workflow utile n'est démontrable.

## Critères de fin
- [ ] Les 6 fournisseurs se connectent depuis le web et le mobile, par un flux OAuth 2.0 générique (state vérifié).
- [ ] Les jetons sont chiffrés en base, rafraîchis avant expiration, jamais journalisés ni renvoyés aux clients.
- [ ] Un jeton révoqué ou expiré met le service en état « à reconnecter » sans bloquer les autres workflows.
- [ ] L'utilisateur voit et déconnecte ses services sur les deux clients.
- [ ] Le lien identité externe ↔ compte local et le cycle de vie des jetons sont documentés.
- [ ] Chaque fournisseur apparaît dans l'endpoint de découverte, sans catalogue codé en dur dans les clients.

## Hors périmètre
- Connexion au produit en OIDC (epic Comptes).
- Actions et REActions de chaque service (stories de l'epic Catalogue des services).

## Sous-issues
Rattachées comme sous-issues GitHub (voir la progression dans le Project).
```

---

## User stories

| # | Titre | Type | Resp. | Milestone | Est. | Bloquée par | Tâche |
|---|---|---|---|---|---|---|---|
| S1 | Connecter un service par un flux OAuth 2.0 générique | story | val | MVP | 1,5 | chiffrement des jetons (T016), abstraction connecteurs (T017) | T027 |
| S2 | Connecter mon compte Google | story | val | MVP ¹ | 0,5 | S1 | T028/T029 |
| S3 | Connecter mon compte GitHub | story | val | MVP ¹ | 0,5 | S1 | T028/T029 |
| S4 | Connecter mon compte Spotify | story | jerem | Final Product | 0,5 | S1 | T049 |
| S5 | Connecter mon compte Discord | story | gab | Final Product | 0,5 | S1 | T050 |
| S6 | Connecter mon compte Twitch | story | gab | Final Product | 0,5 | S1 | T051 |
| S7 | Connecter mon compte Microsoft | story | val | Final Product | 0,5 | S1 | T097 |
| S8 | Voir et déconnecter mes services sur le web | story | à attribuer | MVP | 1 | S1 | — |
| S9 | Voir et déconnecter mes services sur le mobile | story | à attribuer | Final Product | 1 | S1 | — |
| S10 | Être prévenu quand un service doit être reconnecté | story | val | Final Product | 1 | S1 | — |
| S11 | Documenter le lien identités ↔ comptes et le cycle de vie des jetons | docs | val | MVP | 0,5 | S1 | — |

¹ Les deux services du MVP sont choisis en T005 (raph, 02–03/12). Google et GitHub sont une **proposition** à confirmer.

Labels communs aux stories : `type:story`, `area:auth`, `area:services`, plus `area:server`, `area:web` ou `area:mobile` selon la partie touchée.

### Corps type d'une story (S2, Google)

```markdown
## Story
En tant qu'utilisateur, je veux connecter mon compte Google afin que mes workflows
puissent lire mes e-mails et agir sur mon agenda en mon nom.

## Contexte
Epic : #<epic>. S'appuie sur le flux générique (#<S1>). Fournisseur retenu dans CLAUDE.md.

## Critères d'acceptation
- [ ] Application OAuth déclarée dans Google Cloud Console ; URI de redirection du web et du mobile enregistrées.
- [ ] Scopes minimaux nécessaires aux Actions/REActions prévues, listés dans la doc du service.
- [ ] `GOOGLE_CLIENT_ID` et `GOOGLE_CLIENT_SECRET` documentés dans `.env.example` avec une valeur inoffensive ; aucun secret dans le dépôt.
- [ ] Le fournisseur apparaît dans l'endpoint de découverte avec son type d'authentification.
- [ ] Refus de consentement et `state` invalide → erreur explicite, décrite dans l'OpenAPI.
- [ ] Tests avec réponses simulées du fournisseur : succès, refus, jeton expiré.
- [ ] Aucun jeton dans les logs ni dans les réponses.

## Hors périmètre
Actions et REActions Google (epic Catalogue des services). Connexion au produit avec Google (OIDC).

## Dépendances
Bloquée par #<S1>.
```

### Corps type de la story socle (S1)

```markdown
## Story
En tant qu'utilisateur, je veux autoriser le produit à agir chez un service tiers
afin que mes workflows tournent même quand je n'ai aucun client ouvert.

## Critères d'acceptation
- [ ] `GET /services/{id}/connect` redirige vers le fournisseur avec un `state` lié à la session (et PKCE quand le fournisseur le permet).
- [ ] Le callback vérifie le `state`, échange le code et stocke les jetons **chiffrés** (T016).
- [ ] Rafraîchissement automatique avant expiration ; échec du refresh → service « à reconnecter ».
- [ ] Ajouter un fournisseur = une déclaration (client id, URL, scopes), sans toucher au flux.
- [ ] Endpoints et réponses d'erreur décrits dans l'OpenAPI, test de contrat vert.
- [ ] Tests : succès, `state` invalide, code refusé, refresh en échec.
```
