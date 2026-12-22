> **Traduction** de [`web/spikes/vue/README.md`](../../../../en/web/spikes/vue/README.md). En cas d'écart, la version anglaise fait foi.

# Spike front-end web : Vue 3 + Vite (SPA, TypeScript)

Code exploratoire pour le comparatif front-end (jalon Plan). Ce n'est pas le client du produit.

## Versions exactes utilisées

| Paquet | Version | Rôle |
|---|---|---|
| vue | 3.5.46 | runtime |
| vue-i18n | 11.4.24 | i18n (lib officielle de l'écosystème, Composition API, `legacy: false`) |
| vite | 8.4.0 | build / dev |
| @vitejs/plugin-vue | 6.1.0 | SFC `.vue` |
| typescript | 6.0.3 | typage (voir « Difficultés » : 7.0.2 incompatible avec vue-tsc) |
| vue-tsc | 3.3.14 | vérification de types des SFC |
| playwright / @axe-core/playwright | 1.65.1 / 4.14.1 | mesures (dossier `a11y/`, hors produit) |

Node v26.13.0, macOS (darwin).

## Ce que fait le spike

- `src/components/LoginForm.vue` : `<label>` sur chaque champ, `aria-invalid` + `aria-describedby` vers le message d'erreur, `POST /auth/login` avec `credentials: 'include'` (cookie httpOnly posé par le serveur, aucun jeton en JS ni en localStorage). Démo : `demo` / `demo-password`.
- `src/components/ServiceList.vue` : `GET /about.json`, liste des services avec actions et réactions (h1 > h2 > h3).
- `src/i18n.ts`, `src/locales/{fr,en}.json` : deux langues, sélecteur, `html[lang]` mis à jour, choix mémorisé en localStorage. Aucun texte affiché hors des fichiers de traduction (hors noms de langue « Français »/« English », volontairement dans leur propre langue).
- `src/api.ts` : adresse du serveur = `VITE_API_URL` au build, surchargée par un champ enregistré en localStorage (`area.apiUrl`).
- `src/fixtures/xss.json` : chaîne `<img src=x onerror=alert(1)>` affichée par interpolation `{{ }}`.

## Commandes

```sh
cd docs/en/web/spikes/vue
npm ci
npm run dev                                   # http://localhost:5173
VITE_API_URL=http://localhost:8082 npm run build
npx vite preview --port 4175 --strictPort

# serveur factice (depuis la racine du dépôt)
PORT=8082 ALLOWED_ORIGIN=http://localhost:4175 node docs/en/web/spikes/mock-server/server.mjs

# mesures a11y / XSS / CSP
cd a11y && npm ci && npx playwright install chromium
BASE=http://localhost:4175 node check.mjs     # avec vite preview OU avec le serveur CSP :
node csp-server.mjs                           # sert ../dist sur 4175 avec la CSP stricte
```

## Mesures (2026-12-01, réellement obtenues)

| Mesure | Valeur | Commande |
|---|---|---|
| Paquets installés | 58 lignes | `npm ci` puis `npm ls --all --parseable \| wc -l` |
| Vulnérabilités (total) | 0 (critical 0, high 0, moderate 0, low 0) | `npm audit` |
| Vulnérabilités (runtime) | 0 | `npm audit --omit=dev` |
| Temps de build (inclut `vue-tsc --noEmit`) | 0,77 s / 0,97 s / 0,82 s → **médiane 0,82 s** | `/usr/bin/time -p npm run build` ×3 |
| Bundle JS | 135 360 o brut / 48 494 o gzip | `wc -c` / `gzip -c f \| wc -c` |
| Bundle CSS | 953 o brut / 528 o gzip | idem |
| **Total JS+CSS** | **136 313 o brut / 49 022 o gzip** | somme des deux lignes |
| axe — connexion | 0 violation | `node a11y/check.mjs` (tags wcag2a, wcag2aa, wcag21a, wcag21aa, best-practice) |
| axe — connexion avec erreurs affichées | 0 violation ; `aria-describedby="username-error"` présent | idem |
| axe — liste des services (après login) | 0 violation | idem |
| CSP stricte | 0 violation `securitypolicyviolation`, console vide, parcours complet OK (login, liste, bascule de langue) | `node a11y/csp-server.mjs` + `check.mjs` |
| `new Function` dans le bundle | 0 occurrence | `grep -c "new Function" dist/assets/*.js` |
| XSS | rendu comme texte : `textContent` = la chaîne, 0 `<img>` dans le DOM, 0 dialogue `alert` | `check.mjs` |
| Jeton côté JS après login | `document.cookie` = `""` (httpOnly), localStorage ne contient que `area.locale` | `check.mjs` |
| Adresse serveur à l'exécution | champ → `http://localhost:9999`, persiste après rechargement, login affiche « Serveur injoignable » | script Playwright ponctuel (non conservé) |
| Temps passé | ≈ 4 min selon l'horloge système (`date` : 15:30:55 au début, 15:34 avant rédaction du README), plus la rédaction | `date +%T` |

CSP utilisée : `default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' http://localhost:8082`.

## Observations

**Facile**
- Le SFC `.vue` + `<script setup lang="ts">` : peu de code pour un formulaire accessible ; `:aria-describedby` conditionnel s'écrit naturellement.
- Interpolation `{{ }}` échappée par défaut. L'API dangereuse est **`v-html`** (équivalent de `innerHTML`) : à interdire par lint (`eslint-plugin-vue`, règle `vue/no-v-html`) si on retient Vue.
- CSP stricte : le build Vite ne produit ni script inline ni style inline (CSS dans un fichier), et vue-i18n 11 utilise par défaut la compilation JIT des messages (AST, pas de `new Function`) même avec le build `esm-bundler` qui embarque le compilateur. Résultat observé : aucun `unsafe-eval` nécessaire. Le template Vue est compilé au build par `@vitejs/plugin-vue` (runtime sans compilateur).
- Build très rapide (< 1 s, vérification de types comprise).

**Difficile / points d'attention**
- **TypeScript 7.0.2 (tag `latest`) casse vue-tsc 3.3.14** : `ERR_PACKAGE_PATH_NOT_EXPORTED: './lib/tsc'` (vue-tsc dépend de l'API JS de `tsc`, absente de TS 7 natif ; sa peerDependency `typescript >=5.0.0` ne l'empêche pas). Contournement : épingler `typescript@6.0.3`. À surveiller pour la CI.
- `@axe-core/playwright` exige une page créée par `browser.newContext()` (erreur sinon) : détail d'outillage.
- Bundle de 48 Ko gzip pour un écran : vue (~runtime) + vue-i18n avec compilateur de messages. Le précompilage via `@intlify/unplugin-vue-i18n` (11.2.9) permettrait d'utiliser le build runtime-only plus léger : non testé.

**Écosystème pour le builder de workflows** (versions `npm view` du jour)
- `@vue-flow/core` 1.48.2 (peer `vue ^3.3.0`) : éditeur de graphes nœuds/arêtes, portage Vue de React Flow. Adapté au builder (déclencheur → condition → réactions). Accessibilité clavier du graphe non évaluée ici.
- `vuedraggable` : `latest` = 2.24.3 (**Vue 2**) ; la version Vue 3 est sous le tag `next` = 4.1.0. Alternative maintenue : `vue-draggable-plus` 0.6.1. Pour un builder linéaire (liste de réactions réordonnable), une liste + boutons « monter/descendre » serait plus simple à rendre accessible.
- Autres briques idiomatiques non utilisées ici : `vue-router`, `pinia`.

## Limites du spike

- Un seul écran par état (pas de routeur) ; pas de tests unitaires ni de lint configurés.
- Mesures axe automatiques uniquement : pas de test au lecteur d'écran ni de vérification manuelle du contraste (palette choisie à ≥ 4,5:1 mais non mesurée par un outil dédié hors axe).
- Le serveur est le mock Node commun, pas le serveur Go ; le cookie `SameSite=Lax` fonctionne ici car tout est sur `localhost`.
- Le test CSP repose sur l'écoute de `securitypolicyviolation` et la console Chromium (Playwright), sur un seul navigateur.
- Le temps passé mesuré n'inclut pas la rédaction de ce README.
