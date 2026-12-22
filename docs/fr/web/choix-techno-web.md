> **Traduction** de [`web/choix-techno-web.md`](../../en/web/choix-techno-web.md). En cas d'écart, la version anglaise fait foi.

# Choix de la technologie du client web : React vs Vue vs Svelte vs Next.js

- **Statut** : Proposé, à valider par le groupe
- **Date** : 2026-12-01
- **Périmètre** : client web uniquement. Le client mobile a son propre document,
  [`../mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md) (ADR 0002 : Expo, Proposé).

> **Recommandation : React 19 + Vite 8 (SPA, TypeScript).** Justification au § 6. Les trois SPA
> ont passé la même cible avec les mêmes résultats en sécurité et en accessibilité. Ce qui départage :
> l'écosystème du builder de workflows et la maturité de l'i18n.
>
> **Next.js (SSR + BFF)**, envisagé par le groupe, a été mesuré le même jour (§ 3 bis). **Décision du
> groupe le 2026-12-08 : React + Vite en SPA, Next.js écarté pour ce projet** ([ADR 0005](../adr/0005-client-web.md),
> scénario de compromis TC-06).

## 1. Contexte et contraintes (`area-project.pdf`)

- Le client web gère la présentation et l'interaction. La logique métier reste sur le serveur Go
  (ADR 0001). Les frameworks **full-stack sont fortement déconseillés** (« *Full-stack frameworks are
  strongly discouraged* »). Nuxt et SvelteKit en mode serveur n'ont pas été testés. **Next.js a été testé
  à la demande du groupe** (§ 3 bis), dans un usage limité : SSR + BFF sans logique métier.
- Le **builder** (nœuds et mapping des données) n'existe **que sur le web**, et doit être utilisable
  au clavier.
- WCAG AA, au moins **2 langues** sur tout le parcours principal, catalogue lu depuis `about.json`
  (jamais codé en dur), contrat OpenAPI.
- Sécurité : jetons jamais exposés au JavaScript, rendu de contenus tiers (titres d'issues, sujets de
  mails) sans exécution.

## 2. Options testées et protocole

Trois spikes en temps limité, **même cible, même serveur factice, même protocole de mesure** :

- une page de connexion (cookie de session **httpOnly**, aucun jeton dans `localStorage`) ;
- `GET /about.json` et la liste des services ;
- deux langues (fr, en) ;
- l'adresse du serveur configurable au build (`VITE_API_URL`) et à l'exécution.

Le serveur factice commun est [`spikes/mock-server/server.mjs`](../../en/web/spikes/mock-server/server.mjs) (Node,
sans dépendance).

| Option | Versions mesurées | Spike |
|---|---|---|
| React + Vite | react 19.3.1, vite 8.4.0, TypeScript 7.0.2, i18next 27.2.10 + react-i18next 18.0.3 | [`spikes/react/`](spikes/react/README.md) |
| Vue + Vite | vue 3.5.46, vite 8.4.0, TypeScript 6.0.3, vue-i18n 11.4.24 | [`spikes/vue/`](spikes/vue/README.md) |
| Svelte + Vite (SPA, sans SvelteKit) | svelte 5.59.2, vite 8.4.0, TypeScript 6.0.3, svelte-i18n 4.0.1 | [`spikes/svelte/`](spikes/svelte/README.md) |

Les versions sont celles du registre npm au 2026-12-01 (`npm view <paquet> version`). **Angular**
(22.3.0 au registre le même jour) a été envisagé mais **pas testé**, faute de temps. Il est écarté
pour ce projet au § 7, avec une réserve explicite.

## 3. Mesures (réellement obtenues, machine Apple M2 Max, 2026-12-01)

| Mesure | React | Vue | Svelte | Commande |
|---|---|---|---|---|
| Paquets installés (lignes `npm ls`, racine comprise) | 29 | 58 | 80 | `npm ci && npm ls --all --parseable \| wc -l` |
| Vulnérabilités `npm audit` (total / runtime) | 0 / 0 | 0 / 0 | **2 modérées / 2 modérées** (esbuild 0.19.12, GHSA-67mh-4wv8-2f99, dépendance du CLI de svelte-i18n, absente du bundle) | `npm audit` ; `npm audit --omit=dev` |
| Build, médiane de 3 runs | 0,30 s | 0,82 s | 0,34 s | `/usr/bin/time -p npm run build` |
| Bundle JS + CSS, brut / gzip | 282 203 / 87 987 o | 136 313 / 49 022 o | 112 257 / 38 160 o | somme de `dist/`, `gzip -c f \| wc -c` |
| Violations axe-core (connexion, connexion en erreur, liste) | 0 | 0 | 0 (+ 0 avertissement a11y du compilateur) | `cd spikes/<option>/a11y && node <script>` (voir chaque README) |
| CSP stricte (`script-src 'self'; style-src 'self'`) | compatible | compatible (vue-i18n 11 n'exige pas `unsafe-eval`) | compatible | build servi avec l'en-tête CSP, console Playwright |
| Chaîne `<img src=x onerror=alert(1)>` affichée | rendue en texte | rendue en texte | rendue en texte | test Playwright du spike |
| API d'injection HTML à proscrire en revue | `dangerouslySetInnerHTML` | `v-html` | `{@html}` | — |
| Temps passé sur le spike | ~3 min | ~4 min | ~5 min | horodatage des agents |

**Lecture honnête des mesures :**

- **Builds non strictement comparables.** React (`tsc -b && vite build`) et Vue (`vue-tsc --noEmit &&
  vite build`) incluent la vérification de types. Le build Svelte (`vite build`) ne l'inclut pas : elle
  est dans `npm run check`, non chronométré. Les trois restent sous la seconde, le critère ne départage
  pas.
- **Bundle** : React est le plus lourd (88 Ko gzip, environ 2,3 fois Svelte). Pour une application
  authentifiée chargée une fois, l'écart est réel mais secondaire.
- **0 violation axe** ne prouve pas la conformité WCAG AA : axe couvre une partie des critères. Le
  builder, la partie la plus difficile au clavier, n'a pas été prototypé.
- **Temps de spike** : réalisés par des agents IA à partir du même brief. Ils ne mesurent **pas** la
  courbe d'apprentissage du groupe.
- **TypeScript 7** casse `vue-tsc` 3.3.14 (`ERR_PACKAGE_PATH_NOT_EXPORTED`). Le spike Vue a dû épingler
  TypeScript 6.0.3. Le spike Svelte utilise des plages `^` au lieu de versions exactes : à corriger s'il
  devait être retenu.

## 3 bis. Next.js 16 (SSR + BFF), mesuré à la demande du groupe

Spike : [`spikes/nextjs/README.md`](spikes/nextjs/README.md). next 16.4.6, App Router. Route handler BFF
qui relaie le cookie `sid` httpOnly vers le serveur factice, liste rendue en SSR depuis `/about.json`,
i18n fr/en par dictionnaire simple (next-intl non testé), URL du serveur Go via `AREA_API_URL`.

| Mesure | Next.js | Rappel React + Vite |
|---|---|---|
| Paquets (`npm ls`) | 30 | 29 |
| `npm audit` (total / runtime) | 0 / 0 | 0 / 0 |
| Build | 3,98 s (**1 seul run**) | 0,30 s (médiane de 3) |
| JS client, brut / gzip | 572 131 / 175 897 o (`.next/static/**/*.js`) | 282 203 / 87 987 o |
| Mémoire du serveur `next start` | ~108 Mio au repos, ~128 Mio après login + SSR | sans objet (fichiers statiques) |
| axe-core | **1 violation serious** (`document-title`, titre de page absent) sur chaque écran, non corrigée | 0 |
| XSS | texte échappé | texte échappé |
| CSP stricte | **non mesurée** | compatible |

**Non prouvé** : CSP, `aria-describedby` après une erreur de connexion (lu à null alors que le code le
pose, non investigué), bascule en anglais (le script de mesure lit la page trop tôt).

**Ce que Next.js apporte** : du SSR (premier affichage rendu par le serveur) et un BFF qui garde le cookie
de session côté serveur Next. **Ce qu'il coûte pour AREA** : un conteneur Node de plus (~108 Mio) au lieu
de fichiers statiques, un JS client deux fois plus lourd sur ce spike, et surtout une **frontière à
défendre** : le BFF doit rester un relais (session + proxy) sans aucune règle métier, sinon on contredit le
sujet. Le SSR apporte peu à une application authentifiée sans enjeu de référencement. Le builder reste un
composant client (`@xyflow/react` fonctionne de la même façon).

**Note matrice (mêmes poids qu'au § 5)** : sécurité 4 (CSP non mesurée), a11y 4 (1 violation facile à
corriger), i18n 3 (pas de lib testée), builder 5, apprentissage 4 (hypothèse), bundle 1, build 3,
partage mobile 5 → **395 / 500**. La matrice ne note pas le risque « framework full-stack déconseillé »,
qui est **qualitatif et décisif** : c'est au groupe de l'accepter ou non.

## 4. Sécurité comparée

| Axe | React | Vue | Svelte |
|---|---|---|---|
| Échappement par défaut | Oui (JSX). Vérifié sur le spike | Oui (interpolation `{{ }}`). Vérifié | Oui. Vérifié |
| Échappatoire HTML | `dangerouslySetInnerHTML` (nom explicite, facile à interdire par lint) | `v-html` (règle `vue/no-v-html` d'eslint-plugin-vue) | `{@html}` (pas de règle par défaut connue de nous) |
| Stockage de session | Identique pour les trois : cookie httpOnly posé par le serveur, `credentials: 'include'`. **Aucun jeton accessible au JS**, vérifié par test (`document.cookie` et `localStorage`) | | |
| CSP stricte | Compatible | Compatible | Compatible |
| Surface de dépendances (spike) | **La plus faible** (29) | 58 | 80, dont 2 vulnérabilités modérées héritées de la lib i18n |

Conclusion sécurité : les trois frameworks échappent par défaut et supportent une CSP stricte. La
différence mesurée tient à la **surface de dépendances**, à l'avantage de React sur ce spike. Comme pour
le serveur (§ 7 de `docs/fr/server/choix-techno-serveur.md`), c'est l'axe qu'on juge décisif.

## 5. Matrice pondérée

Poids **proposés, à valider par le groupe**. Notes de 1 à 5, chacune justifiée par une mesure (§ 3)
ou une source datée.

| Critère | Poids | React | Vue | Svelte | Justification |
|---|---:|---:|---:|---:|---|
| Sécurité (deps, audit, échappement, CSP) | 25 | 5 | 5 | 4 | Svelte : 2 vulnérabilités modérées via svelte-i18n. Le reste est identique |
| Accessibilité (axe sur le spike) | 15 | 5 | 5 | 5 | 0 violation partout |
| i18n (maturité de la lib) | 10 | 5 | 5 | 3 | i18next et vue-i18n sans alerte. svelte-i18n traîne une vieille version d'esbuild |
| Écosystème du builder de workflows | 20 | 5 | 4 | 4 | `@xyflow/react` 13.0.3 est la bibliothèque d'origine. `@vue-flow/core` 1.48.2 et `@xyflow/svelte` 2.0.3 existent. Piège Vue : `vuedraggable@latest` cible Vue 2. **Aucune n'a été testée** |
| Courbe d'apprentissage et documentation | 15 | 4 | 4 | 3 | **Hypothèse** : la familiarité du groupe n'est pas documentée. Svelte 5 (runes) est récent, avec moins de ressources |
| Taille du bundle | 5 | 2 | 4 | 5 | 88 / 49 / 38 Ko gzip |
| Temps de build | 5 | 5 | 4 | 5 | Tous sous la seconde, non strictement comparables |
| Code partageable avec le mobile | 5 | 5 | 2 | 2 | L'ADR 0002 propose Expo (React Native) : même modèle de composants, TypeScript, et logique non visuelle partageable (client API, clés i18n). Vue et Svelte n'apportent rien ici |
| **Total (sur 500)** | 100 | **470** | **440** | **390** | |

**Sensibilité** : avec des poids égaux, le classement reste React (36) > Vue (33) > Svelte (31). Vue ne
passerait devant React que si l'on donnait beaucoup plus de poids au bundle et beaucoup moins au
builder. **L'écart React / Vue est faible** : le choix se défend sur le builder, pas sur un écart massif.

## 6. Recommandation

**React 19 + Vite 8, SPA en TypeScript**, avec react-i18next. Raisons :

1. **Builder** : c'est la pièce web la plus risquée (canvas ou liste, mapping des clés, clavier). La
   bibliothèque de référence (`@xyflow/react`) est native React. C'est le critère le plus lourd après la
   sécurité.
2. **Sécurité mesurée** : 0 vulnérabilité, la plus petite surface de dépendances des trois spikes,
   cookie httpOnly vérifié, compatible CSP stricte.
3. **i18n mature** et **0 violation axe** sur le parcours testé.
4. Coût accepté : le **bundle le plus lourd** (88 Ko gzip).

## 7. Alternatives écartées *pour ce projet*

- **Vue 3 + Vite** : un choix très proche (440 / 500). Écarté parce que l'écosystème du builder est un
  portage communautaire et que le spike a rencontré une incompatibilité de chaîne d'outils (TypeScript
  7 / vue-tsc). *Avec Vue, le produit serait le même pour l'utilisateur. Le bundle serait environ 45 %
  plus léger, mais le builder reposerait sur Vue Flow et le versionnage de TypeScript devrait être
  surveillé en CI.*
- **Svelte 5 (SPA)** : le plus léger. Écarté à cause de la lib i18n (vulnérabilités héritées) et d'un
  écosystème plus petit pour le builder. *Avec Svelte, le client serait le plus rapide à charger, mais
  il faudrait probablement écrire notre propre module i18n.*
- **Angular** : non testé. Écarté parce qu'il impose davantage de structure pour un client
  volontairement mince (la logique est sur le serveur), et parce qu'il n'y avait pas de temps pour un
  spike équitable. **Réserve** : cet écart n'est pas étayé par une mesure.
- **Next.js (SSR + BFF)** : mesuré (§ 3 bis, 395 / 500). **Écarté par le groupe le 2026-12-08** *pour ce
  projet* : le sujet décourage les frameworks full-stack, le SSR n'apporte presque rien derrière une
  connexion, et il ajoute un conteneur Node. *Avec Next.js, le premier affichage serait rendu côté serveur
  et le cookie resterait dans le BFF, mais le jury pourrait demander de prouver qu'aucune règle métier n'y
  vit.* **Si le groupe le retient malgré tout**, il faut documenter la règle « BFF = relais seulement »
  dans l'ADR 0005 et la faire vérifier en revue (hypothèse non retenue).
- **Nuxt, SvelteKit en mode serveur** : non testés, mêmes réserves que Next.js.

## 8. Limites et suites

- Pas de prototype du builder : premier spike à faire au MVP (tâche dans `../plan/taches.md`).
- Spikes réalisés par des agents IA (déclaré dans la section IA du README). Chaque membre doit pouvoir
  relancer les commandes et défendre les chiffres.
- La familiarité réelle du groupe avec chaque framework reste à renseigner. Elle peut changer la note
  « courbe d'apprentissage ».
- Un ADR sera écrit une fois la recommandation validée : [`../adr/0005-client-web.md`](../adr/0005-client-web.md).
