> **Traduction** de [`server/complements-plan.md`](../../en/server/complements-plan.md). En cas d'écart, la version anglaise fait foi.

# Compléments au choix back-end (jalon Plan)

> Ce fichier relit [`choix-techno-serveur.md`](choix-techno-serveur.md) et
> [ADR 0001](../adr/0001-technologie-serveur.md) au regard du sujet (Milestone 1 - Plan) et les
> complète. Il **ne modifie pas** la décision. Il n'introduit **aucun chiffre nouveau** : chaque
> valeur vient du document ou de `benchmark/results/*.json`.
> Vérification faite le 2026-12-01, sans relancer le benchmark.

## 1. Vérification

Exigence du sujet : *« considers several technologies and evaluates them against relevant criteria
(including security!), documents the comparison performed, and concludes with a concise, justified
final choice, supported with practical evidence »*.

| Critère du sujet | Statut | Preuve |
|---|---|---|
| Plusieurs technologies comparées | OK | 4 candidats (Go, Rust, Python, TypeScript) : `choix-techno-serveur.md` § 2, ADR 0001 « Options considérées » |
| Critères pertinents | OK | § 2 (tableau 11 critères), § 8 « Synthèse » (11 priorités) |
| Critère sécurité | OK | § 7 (sûreté mémoire, validation, dépendances, artefact, outillage) + § 7.3 verdict |
| Matrice de comparaison | Partiel | § 8 « Synthèse » : classement qualitatif, **non pondéré**. Matrice chiffrée proposée en § 2 ci-dessous |
| Comparaison documentée | OK | § 3 à § 6 (méthodo, code, résultats, analyse) |
| Preuve pratique reproductible | OK, avec réserve | `benchmark/run.sh` (exécutable, `bash -n` OK), `benchmark/README.md` « Lancer », résultats `benchmark/results/*.json`. Réserve : `./run.sh` sans argument n'exécute pas TypeScript (voir § 3) |
| Chiffres du doc = chiffres mesurés | OK | Les 36 valeurs du § 6.2 correspondent aux JSON (voir § 3) |
| Conclusion concise et justifiée | OK | § 8 « Décision » (6 raisons) + ADR 0001 « Décision » |
| Limites assumées | OK | § 5.3, § 6.4, `benchmark/README.md` « Limites » ; complétées en § 4 ci-dessous |

## 2. Matrice pondérée

> **Proposition à valider par le groupe.** Les poids ci-dessous ne figurent pas dans le document
> d'origine. Les notes (1 à 5) traduisent uniquement des faits déjà écrits, avec renvoi à la
> section source.

| Critère | Poids | Go | Rust | Python | TS | Source des notes |
|---|---:|---:|---:|---:|---:|---|
| Performance (débit, latence) | 10 | 2 | 5 | 2 | 4 | § 6.2 : Rust 65 344 req/s > TS 47 499 > Python 23 716 ≈ Go 22 183 ; p95 Go le plus haut (29,83 ms). Poids faible : § 8 point 1, « bien au-delà des besoins réels » |
| Empreinte mémoire | 20 | 4 | 5 | 2 | 1 | § 6.2 : 15 / 46 / 513 / 2 395 MiB |
| Sécurité | 20 | 4 | 5 | 3 | 2 | § 7.3 et § 8 « Synthèse » : surface « Rust ≈ Go > Python > TypeScript », Rust seul sûr en mémoire à la compilation |
| Courbe d'apprentissage et productivité (équipe de 3, calendrier) | 25 | 4 | 1 | 5 | 5 | § 2 (courbe douce / raide / très douce / douce ; productivité élevée / faible / très élevée / très élevée) ; § 8 « courbe de Rust trop coûteuse pour le calendrier » |
| Typage, contrat OpenAPI | 10 | 5 | 5 | 3 | 5 | § 8 « Synthèse » : « Rust ≈ Go ≈ TypeScript » ; Python dynamique (§ 7.1) |
| Concurrence I/O à faible mémoire | 15 | 5 | 4 | 3 | 3 | § 8 « Synthèse » : Go en tête ; § 2 : Rust async natif multi-cœur, Python et Node mono-thread (event loop) |
| **Total pondéré (/500)** | 100 | **405** | 385 | 320 | 320 | |
| **Moyenne (/5)** | | **4,05** | 3,85 | 3,20 | 3,20 | |

Calcul de Go : 10×2 + 20×4 + 20×4 + 25×4 + 10×5 + 15×5 = 405.
Calcul de Rust : 10×5 + 20×5 + 20×5 + 25×1 + 10×5 + 15×4 = 385.

**Avec ces poids, la matrice ne change pas la décision : Go arrive en tête.**

**Sensibilité, à connaître pour la soutenance.** L'écart Go / Rust tient presque entièrement au
critère « courbe d'apprentissage » :

- avec des poids égaux (1/6 chacun), Rust obtient 25/30 et Go 24/30 ;
- avec les poids proposés, si Rust passe de 1 à 2 sur ce critère, Rust obtient 410 et Go 405.

La décision repose donc sur un argument assumé par le document : pour une équipe de trois sur
un calendrier scolaire, le coût d'apprentissage de Rust pèse plus que son avance en performance
et en sécurité (§ 8). Le groupe doit pouvoir défendre ce poids. Ce ne sont pas les chiffres du
benchmark qui tranchent.

## 3. Écarts trouvés

**Chiffres : aucun écart.** Chaque valeur du tableau § 6.2 a été comparée aux JSON :
`metrics.http_reqs` (count, rate), `metrics.http_req_failed` (rate = 0 pour les quatre),
`metrics.http_req_duration` (avg, med, p(90), p(95), max), `<lang>.mem.json` (`max_mem_mib` :
46,36 / 15,09 / 512,9 / 2 395,136). Les arrondis sont corrects. Les ratios cités le sont aussi :
« ~11× » (512,9 / 46,36), « ~52× » (2 395 / 46,36), « ~2× » (TS / Go), « 3× » (Rust / Go en débit
et en mémoire). Durée : `testRunDurationMs` ≈ 165 s, soit les « ~2 min 45 » du § 6.1. Pic : 200 VUs.
Jeu de données : `load/data.json` contient bien 80 textes.

**Écarts hors chiffres (à corriger dans une PR séparée, par le propriétaire du document) :**

1. **`run.sh` n'exécute pas TypeScript par défaut.** Le défaut est `go rust python`
   (`SERVICES=("${@:-go rust python}")`) et l'en-tête parle d'un benchmark « 3-language ». Or
   `benchmark/README.md` (« `./run.sh` # les quatre langages ») et le § 6 affirment le contraire.
   Pour reproduire les quatre résultats : `./run.sh go rust python ts`.
2. **L'image Rust n'est pas distroless.** Le § 4 (« image finale *distroless* ») le dit, mais
   `services/rust/Dockerfile` termine sur `debian:bookworm-slim`. Les chiffres ne changent pas,
   la description si.
3. **Prérequis incomplets.** Le README annonce « Docker » seul, mais `run.sh` appelle aussi
   `curl` et `bc` sur l'hôte (contrôle de santé et échantillonnage mémoire).
4. **Images non épinglées.** `grafana/k6:latest`, `rust:latest`, `alpine` : une relance plus
   tard peut utiliser d'autres versions. C'est une limite de reproductibilité à mentionner.
5. **Formulation de l'ADR.** L'ADR parle de « 46 MiB contre 513 et 2 395 à débit comparable ».
   TypeScript a pourtant environ 2× le débit de Go (§ 6.2). Le § 8 dit plus justement « à débit
   comparable ou supérieur ».

## 4. Ce que la preuve ne démontre pas encore

- **Le profil d'AREA n'est pas mesuré.** Le benchmark est CPU-bound (TF-IDF). Or la décision
  s'appuie sur un profil I/O-bound (§ 8, point 2), que le document reconnaît ne pas avoir mesuré
  (§ 5.3 point 3, § 6.4). L'argument « goroutines adaptées à l'I/O » reste donc théorique ici.
- **Le pic mémoire est approximatif.** `docker stats` est échantillonné toutes les 2 s, donc un
  pic bref peut échapper à la mesure. Il n'y a eu qu'une exécution par langage : pas de
  répétition, pas de variance.
- **Aucun spike Go sur les briques réelles d'AREA** : flux OAuth 2.0 / OIDC, endpoint de
  découverte `about.json`, génération ou validation OpenAPI avec interface navigable, accès
  base de données, planification des hooks. Le choix « Go facilite le contrat OpenAPI » n'a pas
  encore été vérifié par du code.
- **Les arguments sécurité sont documentaires.** Aucune exécution de `govulncheck`, `gosec` ou
  `go test -race` n'est encore versionnée.

**Spike proposé (tâche à créer, non réalisée).** Il s'agit d'un petit service Go, dans
`docs/en/server/spike-io/`, qui :

1. expose `GET /about.json` (catalogue statique) et une spec OpenAPI servie avec interface
   navigable ;
2. expose un endpoint qui appelle N services tiers simulés en parallèle (conteneur mock avec
   latence configurable, par exemple 200 ms) avec timeout, pour montrer qu'un tiers lent ne
   bloque pas les autres ;
3. réutilise `run.sh` et k6 pour mesurer débit, latence et mémoire sous ce profil I/O ;
4. passe `govulncheck`, `gosec` et `go test -race` dans un script documenté.

Critère d'acceptation : une commande unique et des résultats JSON commités, comme le benchmark
actuel. Option : implémenter le même spike en TypeScript (Hono) pour comparer sur le profil réel.

## 5. Sous-choix restant ouverts

| Sous-choix | État actuel | Statut |
|---|---|---|
| Framework HTTP Go | Fiber « comme point de départ, non figé » (ADR 0001) ; alternatives citées au § 2 : `net/http`, Gin, Echo | À valider par le groupe |
| Génération / validation OpenAPI (spec d'abord ou code d'abord, outil, test de divergence) | Non traité dans le document | À valider par le groupe |
| Bibliothèque de validation des entrées | `go-playground/validator` cité au § 7.1 | À valider par le groupe |
| Accès à la base (driver, ORM ou SQL généré) | Dépend du choix de persistance (ADR à venir) | À valider par le groupe |
| Bibliothèque OAuth 2.0 / OIDC | Non traité | À valider par le groupe |
| Planificateur des hooks (goroutines + ticker, file de tâches…) | Non traité (ADR prévu au jalon MVP, `docs/fr/adr/README.md`) | À valider par le groupe |
| Image de production | Le § 7 annonce `scratch`/`distroless`, mais le benchmark utilise `alpine` | À valider par le groupe |
| Outillage CI (`go vet`, `-race`, `govulncheck`, `gosec`, linter) | Annoncé aux § 7 et § 8, non mis en place | À valider par le groupe |
| Version de Go | 1.23 dans le benchmark (`benchmark/README.md`) | À valider par le groupe |
