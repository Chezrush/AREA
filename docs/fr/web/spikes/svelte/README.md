> **Traduction** de [`web/spikes/svelte/README.md`](../../../../en/web/spikes/svelte/README.md). En cas d'écart, la version anglaise fait foi.

# Spike front-end web : Svelte 5 + Vite (SPA pure)

Code exploratoire, jetable, pour le comparatif front-end (futur ADR). Ce n'est **pas** le client du produit.
Option testée : Svelte 5 en SPA, gabarit `svelte-ts` de create-vite. SvelteKit est volontairement écarté, parce que le sujet décourage les frameworks full-stack.

## Versions exactes (lockfile `package-lock.json`)

| Paquet | Version |
|---|---|
| svelte | 5.59.2 |
| vite | 8.4.0 |
| @sveltejs/vite-plugin-svelte | 7.3.2 |
| typescript | 6.0.3 |
| svelte-i18n (seule dépendance runtime) | 4.0.1 |
| create-vite (échafaudage) | 9.4.0 |
| Mesure : playwright / @axe-core/playwright | 1.65.1 / 4.14.1 |
| Node / npm | v26.13.0 / 11.20.0 |

## Ce que fait le spike

- **Connexion** (`src/lib/Login.svelte`) : champs `<label>`, `POST /auth/login` avec `credentials: 'include'`. La session repose sur le cookie `sid` httpOnly posé par le serveur, et aucun jeton n'est stocké côté JS. Les erreurs sont liées au champ par `aria-describedby` et `aria-invalid`, avec une suggestion de correction. Identifiants de démo : `demo` / `demo-password`.
- **Catalogue** (`src/lib/Services.svelte`) : `GET /about.json`, puis la liste des services avec leurs actions et réactions. Rien n'est codé en dur.
- **i18n fr/en** (`src/lib/i18n.ts`, `src/locales/*.json`) avec **svelte-i18n**. Le sélecteur de langue met aussi à jour `<html lang>`. Aucun texte affiché hors des fichiers de traduction, sauf le `<title>` initial « AREA », qui est le nom du produit.
- **Adresse du serveur** (`src/lib/api.ts`, `src/lib/ServerUrl.svelte`) : `VITE_API_URL` au build (défaut `http://localhost:8080`), modifiable à l'exécution et stockée dans `localStorage` (`area.apiUrl`). L'URL n'est pas un secret.
- **Test XSS** : la chaîne `<img src=x onerror=alert(1)>` vient de `src/xss-fixture.json` et s'affiche avec `{fixture.payload}`.

## Commandes

Depuis la racine du dépôt :

```sh
# serveur factice partagé
PORT=8083 ALLOWED_ORIGIN=http://localhost:4176 node docs/en/web/spikes/mock-server/server.mjs

cd docs/en/web/spikes/svelte
npm ci
npm run dev                                   # dev (port Vite par défaut)
VITE_API_URL=http://localhost:8083 npm run build
npx vite preview --port 4176 --strictPort

# mesures a11y / XSS (preview + mock lancés)
cd a11y && npm ci && npx playwright install chromium
BASE=http://localhost:4176 API=http://localhost:8083 node measure.mjs

# test CSP : arrêter le preview, puis servir dist/ avec une CSP stricte sur le même port
PORT=4176 node csp-server.mjs   # puis relancer measure.mjs
```

## Mesures (obtenues le 2026-12-01, macOS, sur cette machine)

| Mesure | Valeur | Commande |
|---|---|---|
| Paquets installés | 80 lignes (racine comprise, donc 79 paquets) | `npm ci` puis `npm ls --all --parseable \| wc -l` |
| Vulnérabilités (total) | 2 modérées, 0 haute ou critique | `npm audit` |
| Vulnérabilités (runtime) | 2 modérées : esbuild ≤ 0.24.2 (GHSA-67mh-4wv8-2f99), tiré par svelte-i18n 4.0.1 | `npm audit --omit=dev` |
| Temps de build | 0,34 s en médiane (runs : 1,05 / 0,33 / 0,34 s) | `/usr/bin/time -p npm run build` × 3 |
| Bundle JS+CSS | 112 257 o bruts, 38 160 o gzip (JS 111 283 / 37 630, CSS 974 / 530) | `wc -c` et `gzip -c f \| wc -c` sur `dist/assets/*` |
| axe-core, page de connexion | 0 violation (tags wcag2a, wcag2aa, wcag21a, wcag21aa) | `node a11y/measure.mjs` |
| axe-core, connexion avec erreur affichée | 0 violation | idem |
| axe-core, liste des services (après login) | 0 violation | idem |
| Avertissements a11y du compilateur Svelte | 0 (ni au build, ni dans svelte-check) | `npm run build`, `npx svelte-check --tsconfig ./tsconfig.app.json` (0 erreur, 0 avertissement) |
| CSP stricte | Fonctionne : login, catalogue et changement de langue OK, 0 message CSP en console | `a11y/csp-server.mjs` (`default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' http://localhost:8083`) puis `measure.mjs` |
| Échappement XSS | Rendu comme texte : 0 `<img>` injectée, aucune `alert` | `measure.mjs` (`textContent` de `#xss-output`, compte des `img`, écoute de `dialog`) |
| Session | Cookie `sid` en `httpOnly=true`. `localStorage` ne contient que `area.locale` et `area.apiUrl` | `measure.mjs` |
| Temps passé | Environ 5 min d'horloge système (15:30:55 → ~15:36 d'après `date`), README compris | `date` |

Le seul message console est le 401 attendu du test « mauvais mot de passe ».
Limite de la mesure CSP : l'écoute des violations n'a pas été validée par un témoin négatif (une page qui viole volontairement la CSP).

## Observations

- **Ce qui a été facile** : avec les runes (`$state`, `$props`), les composants restent courts. `{#await}` couvre les états chargement, succès et erreur du catalogue sans bibliothèque. Le build est très rapide et svelte-check passe sans configuration. Le compilateur signale lui-même certains défauts a11y (label manquant, etc.) dès l'écriture : ici, 0 avertissement.
- **Échappement** : `{expr}` échappe toujours le contenu. L'API dangereuse est `{@html expr}`, qui insère du HTML brut. Il faudra l'interdire par une règle de lint (eslint-plugin-svelte `svelte/no-at-html-tags`, non installée dans ce spike) et la vérifier en revue.
- **CSP** : le build Vite produit un `<script type="module">` et une feuille CSS externes, sans script ni style inline. Ce spike n'a testé ni les transitions ni les animations Svelte face à `style-src 'self'`.
- **i18n, svelte-i18n 4.0.1** (peer `svelte ^3 || ^4 || ^5`) : la bibliothèque fonctionne avec Svelte 5 grâce aux stores (`$_`, `$locale`), avec les messages ICU (intl-messageformat). Elle a deux défauts :
  - elle embarque dans ses **dépendances runtime** son outil CLI d'extraction (esbuild 0.19.12, cli-color, es5-ext). D'où les 2 vulnérabilités modérées « runtime » de `npm audit --omit=dev` et des scripts postinstall bloqués par npm. Ce code n'arrive pas dans le bundle, mais il gonfle l'arbre et l'audit ;
  - elle pèse lourd dans le bundle de 111 ko : le poids exact de intl-messageformat n'a pas été mesuré.

  Alternative à évaluer : un petit module maison sur `$state`, ou une autre bibliothèque. Choix non tranché.
- **Écosystème pour le builder de workflows** :
  - `@xyflow/svelte` (Svelte Flow) **2.0.3**, peer `svelte ^5.25.0` : nœuds et arêtes, de la même famille que React Flow ;
  - `svelte-dnd-action` **0.9.81**, peer `svelte >=3.23.0 || ^5.0.0-next.0` : glisser-déposer de listes, avec annonces pour lecteurs d'écran d'après sa documentation.

  Aucune des deux n'a été intégrée ni testée ici, notamment pour l'usage au clavier exigé par le sujet.
- **Écosystème global** : plus petit que celui de React (moins de bibliothèques de composants et de réponses en ligne). Certaines bibliothèques restent encore sur l'API stores de Svelte 3/4, comme svelte-i18n.

## Limites du spike

- Pas de routeur (affichage conditionnel `{#if user}`), pas de tests unitaires, pas de lint ESLint, pas de vérification de session par `/me` au rechargement.
- axe-core ne couvre qu'une partie des critères WCAG AA. Aucun test manuel au clavier ni au lecteur d'écran n'a été fait.
- Mesures sur une seule machine. Le temps de build ne couvre qu'une application minuscule.
- Ni Svelte Flow ni svelte-dnd-action n'ont été prototypés.
