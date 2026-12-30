> **Traduction** de [`security/dependencies.md`](../../en/security/dependencies.md). En cas d'écart, la version anglaise fait foi.

# Dépendances vulnérables

Comment une vulnérabilité connue dans une dépendance est trouvée, ce qu'elle bloque et qui l'apprend. Les
workflows sont décrits dans [intégration continue](../ci.md).

## Scanners et seuils

| Scanner | Lit | Bloque à partir de |
| --- | --- | --- |
| `govulncheck` | Les modules Go, et si le code atteint la fonction vulnérable | Toute vulnérabilité que le code atteint |
| `pnpm audit` | `pnpm-lock.yaml`, dépendances de développement comprises | `high` |
| Trivy | Les paquets système et les bibliothèques de chaque image | `HIGH` |

| Quand | Ce qui est scanné | Effet d'un résultat |
| --- | --- | --- |
| Pull request | Ce que la pull request touche | `CI gate` échoue : le merge est refusé |
| Push sur `main` | Tout, et chaque image avant sa publication | L'image n'est pas publiée, donc pas déployée |
| Chaque jour à 05 h 17 UTC | `main` et ses dernières images publiées ([`scheduled-scan.yml`](../../../.github/workflows/scheduled-scan.yml)) | L'exécution échoue et une issue est ouverte |

Un résultat qui ne peut pas être corrigé est accepté dans une pull request relue, avec sa raison, dans les
[résultats acceptés](accepted-findings.md). Aucun ne l'est aujourd'hui pour une dépendance.

## Le rapport actuel

[Actions > scheduled-scan](https://github.com/Chezrush/AREA/actions/workflows/scheduled-scan.yml), dernière
exécution : les artefacts `report-go`, `report-npm` et `report-images`. Le rapport npm liste toutes les
sévérités, y compris celles qui ne bloquent pas. Pour scanner à nouveau tout de suite, utiliser **Run
workflow**. En local :

```sh
make -C server check     # govulncheck compris
make -C authkit check    # la bibliothèque d'identité
pnpm audit
```

`server/` construit `authkit/` depuis le dossier voisin. Après un changement de `authkit/go.mod`, lancer
aussi `go mod tidy` dans `server/`, sinon le build du serveur le réclame.

## Exécutions qui ont bloqué

- [CI de `main`, 21 décembre 2026](https://github.com/Chezrush/AREA/actions/runs/50917503053) : `pnpm audit`
  a échoué sur deux avis de sévérité haute publiés après le dernier merge, dans `plist`
  (GHSA-rwwr-mcmf-whxp) et `parse5` (GHSA-wp8c-jm64-5g84).
  [Une pull request](https://github.com/Chezrush/AREA/actions/runs/51040763419) ouverte à ce moment a été
  bloquée aussi. Corrigé par #213 (ticket #212).
- `golang.org/x/net` (GO-2026-7051), signalé par `govulncheck` : corrigé par #119 (ticket #118).

## Le résultat ouvert le plus grave

État au 26 décembre 2026 : `govulncheck` ne trouve rien. `pnpm audit` signale sept résultats `moderate` et
rien au-dessus :

| Paquet | Résultats | Atteint par | Pourquoi ce n'est pas urgent |
| --- | --- | --- | --- |
| `minimatch`, `glob` | 4, dont un déni de service par un motif forgé (GHSA-g3hv-75wg-m249, GHSA-c859-jr93-m5j4) | Jest, dans les tests du client mobile | S'exécute sur les machines de développement et en CI, sur des motifs écrits par l'équipe. Absent de l'APK |
| `css-what` | 3 : un sélecteur forgé ou très imbriqué | `react-native-svg`, dans `packages/ui-native` et `mobile` | Il analyse les sélecteurs des fichiers SVG de l'équipe, jamais un texte d'utilisateur |

Les versions qui les corrigent sont des versions majeures que Jest et `react-native-svg` n'acceptent pas
encore.

## Comment une nouvelle vulnérabilité nous parvient

Le point 1 et les mises à jour de sécurité du point 3 sont des réglages du dépôt (Settings > Advanced
Security), pas des fichiers.

1. **Alertes Dependabot** (onglet Security) : GitHub compare les lockfiles à sa base d'avis, et notifie les
   personnes qui suivent les alertes de sécurité du dépôt.
2. **Le scan quotidien** ouvre l'issue « Scheduled dependency scan failed », ou la commente si elle est déjà
   ouverte. Toutes les personnes qui suivent le dépôt sont notifiées. Il couvre aussi les paquets système
   des images, que Dependabot ne lit pas.
3. **Pull requests de Dependabot** ([`dependabot.yml`](../../../.github/dependabot.yml)) : un groupe de mises
   à jour par semaine pour Go, npm et GitHub Actions, et une mise à jour de sécurité dès qu'un correctif
   existe. Elles passent par la même relecture et les mêmes vérifications. Pour Go et npm, un membre
   ajoute l'entrée de `CHANGELOG.md` que demande `Changelog updated`.

Ensuite : lire l'avis, vérifier que le produit utilise la partie vulnérable, mettre à jour la dépendance, ou
épingler une version corrigée dans `overrides` (`pnpm-workspace.yaml`) avec sa raison, et ajouter une entrée
dans `CHANGELOG.md`. Pour une version déployée, fusionner le correctif et publier une version de patch
([publier une version](../../../HOWTOCONTRIBUTE.md#release-a-version)).

## Le code qui ne fait pas partie du produit

`docs/` garde le code des essais et des benchmarks qui ont servi aux choix techniques. Il n'est jamais
construit ni déployé, et ses versions sont celles qui ont été mesurées. Dependabot n'y propose donc aucune
mise à jour (`ignore` dans `dependabot.yml`), et les alertes sur ces fichiers sont classées. GitHub ne lit pas
cette seconde règle dans un fichier : un administrateur la crée dans Settings > Advanced Security >
Dependabot rules, sur les chemins des manifestes de `docs/`.

## Limites

- `govulncheck` ne connaît que le code Go. `pnpm audit` ne dit pas si le code est atteint.
- Le scan quotidien lit les images de `main`, pas celles de la version en production.
- Les images nommées dans les fichiers Compose (PostgreSQL, Redis, Traefik) ne sont pas scannées.
