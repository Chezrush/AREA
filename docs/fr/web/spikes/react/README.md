> **Traduction** de [`web/spikes/react/README.md`](../../../../en/web/spikes/react/README.md). En cas d'écart, la version anglaise fait foi.

# Spike front-end web : React + Vite (SPA, TypeScript)

Code exploratoire, jetable, écrit pour comparer les options front-end avant l'ADR. Ce n'est pas le client web du produit.

Cible commune aux trois spikes : connexion (`POST /auth/login`, cookie httpOnly), liste des services de `GET /about.json`, deux langues (fr/en), adresse du serveur configurable. Le serveur visé est le mock partagé `docs/en/web/spikes/mock-server/server.mjs`.

## Versions exactes (vérifiées avec `npm view <paquet> version` le 2026-12-01)

| Paquet | Version |
|---|---|
| react, react-dom | 19.3.1 |
| vite | 8.4.0 |
| @vitejs/plugin-react | 6.3.0 |
| typescript | 7.0.2 |
| i18next / react-i18next | 27.2.10 / 18.0.3 |
| @types/react / @types/react-dom | 19.3.3 / 19.3.0 |
| playwright / @axe-core/playwright (mesure seulement, `a11y/`) | 1.65.1 / 4.14.1 |

Environnement : Node v26.13.0, npm 11.20.0, macOS.

## Commandes

Depuis la racine du dépôt :

```sh
# mock (dans un terminal à part). 4184 est le serveur statique avec CSP, voir plus bas
PORT=8081 ALLOWED_ORIGIN=http://localhost:4174,http://localhost:4184 node docs/en/web/spikes/mock-server/server.mjs

cd docs/en/web/spikes/react
npm ci
npm run dev                                   # développement (port Vite par défaut)
VITE_API_URL=http://localhost:8081 npm run build
npx vite preview --port 4174 --strictPort

# mesures a11y, XSS et CSP
cd a11y && npm ci && npx playwright install chromium
node csp-server.mjs &                         # sert ../dist sur :4184 avec une CSP stricte
BASE_URL=http://localhost:4174 node check.mjs # build servi par vite preview
BASE_URL=http://localhost:4184 node check.mjs # même build, servi avec la CSP
```

L'adresse du serveur vient de `VITE_API_URL` au build (voir `.env.example`). Le pied de page permet de la changer à l'exécution, et la nouvelle valeur est stockée dans `localStorage` (`apiUrl`). Aucun jeton n'est stocké côté client. `localStorage` ne contient que `lang` et `apiUrl`, ce que `check.mjs` vérifie.

## Mesures

| Mesure | Valeur | Commande |
|---|---|---|
| Paquets installés | 29 lignes (racine comprise, donc 28 paquets) | `npm ci` puis `npm ls --all --parseable \| wc -l` |
| Vulnérabilités (total) | 0 | `npm audit` |
| Vulnérabilités (runtime) | 0 | `npm audit --omit=dev` |
| Temps de build (`tsc -b && vite build`) | médiane 0,30 s (1,74 / 0,29 / 0,30). Le premier run était à froid côté disque. Une 2ᵉ série sans `tsconfig.tsbuildinfo` ni cache donne 0,28 / 0,30 / 0,29 | `/usr/bin/time -p npm run build` ×3 |
| Bundle JS + CSS brut | 282 203 octets (JS 281 663, CSS 540) | `wc -c dist/assets/*` |
| Bundle JS + CSS gzip | 87 987 octets (JS 87 622, CSS 365) | `gzip -c f \| wc -c` |
| axe-core, page de connexion | 0 violation (critical 0, serious 0, moderate 0, minor 0) | `check.mjs`, tags wcag2a/2aa/21a/21aa/22aa |
| axe-core, connexion avec erreur affichée | 0 violation ; `aria-describedby` des champs pointe vers le message d'erreur | idem |
| axe-core, liste des services (après login) | 0 violation | idem |
| CSP stricte (`default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' http://localhost:8081`) | Compatible : parcours complet (login, liste, changement de langue) sans aucune violation CSP dans la console | `node a11y/csp-server.mjs` + `BASE_URL=http://localhost:4184 node check.mjs` |
| Échappement XSS | `<img src=x onerror=alert(1)>` (venant de `src/xss-fixture.json`) est rendu comme texte : 0 `<img>` injecté, aucune `alert` | `check.mjs` |
| Cookie de session | `sid` httpOnly présent après login | `check.mjs` (`context.cookies()`) |
| Temps passé réel | environ 3 min d'exécution par l'agent (15:30:55 → 15:33:09 pour code, build et mesures), plus la rédaction de ce README | horodatages `date +%T` |

Le seul message console relevé est le `401` attendu du test « mauvais mot de passe ».

## Observations

- **Facile** : avec Vite et React, il n'y a quasiment rien à configurer (`vite.config.ts` tient sur 3 lignes). JSX échappe tout texte par défaut. `useId()` génère les identifiants qui relient `<label>`, champ et `aria-describedby`. Le build ne produit ni script ni style inline, donc une CSP stricte passe sans nonce ni `'unsafe-inline'`.
- **API dangereuse à interdire** : `dangerouslySetInnerHTML`, qu'une règle de lint pourra bannir (`react/no-danger` d'eslint-plugin-react). Les URL `javascript:` dans `href` restent un risque si on injecte des liens venant du catalogue.
- **i18n** : i18next + react-i18next, la combinaison la plus répandue dans l'écosystème. Ressources JSON par langue, hook `useTranslation`, interpolation `{{name}}`. Il faut mettre `escapeValue: false`, car React échappe déjà. L'attribut `<html lang>` doit être mis à jour à la main au changement de langue (fait dans `src/i18n.ts`).
- **Moins bien** : React ne fournit ni routeur, ni gestion des formulaires, ni client de données. Il faudra choisir et défendre chaque brique (par exemple un routeur, TanStack Query), ce qui fait autant de décisions à documenter. Le bundle minimal (≈ 88 Ko gzip, dont React DOM et i18next) est plus lourd que ce qu'on obtiendrait avec un framework compilé.
- **Écosystème pour le builder de workflows** : `@xyflow/react` (React Flow) **13.0.3** fournit le graphe de nœuds et d'arêtes, avec navigation clavier à vérifier. `@dnd-kit/core` **6.3.1** gère le glisser-déposer et fournit des capteurs clavier et des annonces pour lecteur d'écran. Les deux versions sont relevées avec `npm view`. Ces deux bibliothèques ont été identifiées mais **pas testées** dans ce spike.
- `npm ci` signale que `fsevents@2.3.3` (dépendance optionnelle macOS de Vite) a des scripts d'installation non approuvés. Ça n'a pas empêché le build.

## Limites

- Pas de routeur : connexion et liste sont deux états d'un même composant. Un rechargement de page perd la session côté UI (il faudrait appeler `GET /me` au démarrage).
- Pas de tests unitaires ni de lint configuré, et pas de builder testé.
- axe-core ne détecte qu'une partie des critères WCAG. Il n'y a eu ni test clavier manuel, ni test au lecteur d'écran, ni zoom 200 %.
- Les mesures viennent d'une seule machine (macOS, Node 26) et ne valent pas benchmark.
- Le mock autorise aussi l'origine `http://localhost:4184` (serveur CSP) via sa variable `ALLOWED_ORIGIN`, sans modification de son code.
