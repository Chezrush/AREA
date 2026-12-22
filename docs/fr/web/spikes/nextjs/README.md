> **Traduction** de [`web/spikes/nextjs/README.md`](../../../../en/web/spikes/nextjs/README.md). En cas d'écart, la version anglaise fait foi.

# Spike front-end web : Next.js 16 (App Router, SSR + BFF)

Code exploratoire et jetable. Même cible que les spikes React/Vue/Svelte voisins, mais rendu côté serveur et BFF (route handlers Node) entre le navigateur et le serveur Go (ici le mock `../mock-server/server.mjs`).

## Versions (vérifiées le 2026-12-01)

next 16.4.6 (`npm view next version`), react/react-dom 19.3.1, typescript 7.0.2, @types/react 19.3.3, @types/react-dom 19.3.0, @types/node (latest). Node v26.13.0, npm 11.20.0, macOS. i18n : **dictionnaire simple** (`app/lib/i18n.ts`, langue dans un cookie `lang` lu côté serveur), pas de next-intl, pour limiter les dépendances.

## Commandes

```sh
PORT=8084 node docs/en/web/spikes/mock-server/server.mjs      # depuis la racine
cd docs/en/web/spikes/nextjs && npm install && npm run build
AREA_API_URL=http://localhost:8084 npm start               # next start -p 4177
```

`AREA_API_URL` est une variable **serveur** (lue à l'exécution par le BFF, jamais envoyée au navigateur).

## Mesures

| Mesure | Résultat | Commande |
|---|---|---|
| Paquets | 30 | `npm ls --all --parseable \| wc -l` |
| Vulnérabilités | 0 (tout) / 0 (`--omit=dev`) | `npm audit`, `npm audit --omit=dev` |
| Temps de build | 3,98 s réel (**1 seul run**, cache `.next` absent) | `/usr/bin/time -p npm run build` |
| JS client | 572 131 o brut, 175 897 o gzip (somme fichier par fichier) | `find .next/static -name '*.js'` + `wc -c` / `gzip -c` |
| Mémoire `next start` | 110 528 Ko RSS au repos, 131 088 Ko après 1 login + 1 rendu SSR | `ps -o rss= -p <pid>` |
| Cookie `sid` relayé | oui, httpOnly ; `localStorage` vide | curl + `react/a11y/check.mjs` |
| SSR liste | HTML servi contient `<h3>github</h3>`, `<h3>timer</h3>` | `curl -b cookies localhost:4177/services` |
| axe (WCAG 2.x A/AA) | 1 violation *serious* `document-title` sur chaque écran (pas de `metadata.title` posé, non corrigé faute de temps) | `BASE_URL=http://localhost:4177 node check.mjs` dans `../react/a11y` |
| XSS | texte échappé, 0 `<img>` injectée, pas d'alerte | idem |

Non concluant / non mesuré : le script a lu `aria-describedby = null` après l'erreur de connexion alors que le composant le pose (non investigué, possiblement lu avant le re-rendu) ; le contrôle i18n a lu le `h2` en français juste après le changement de langue, car le changement passe par `router.refresh()` (aller-retour serveur) et le script n'attend pas : le basculement n'est donc **pas prouvé** par ce script. CSP non mesurée. Une seule exécution du build.

## Frontière client/serveur

- **Ce que fait le BFF** (`app/api/login/route.ts`, `app/services/page.tsx`) : relayer la requête de login vers le serveur Go et recopier son `Set-Cookie` httpOnly ; pour la page liste, transmettre le cookie `sid` à `GET /me` puis lire `/about.json` et rendre le HTML. Proxy et session uniquement.
- **Ce qu'il ne doit pas faire** : valider des workflows, appeler des Services tiers, stocker des jetons OAuth, décider d'un droit. Toute règle métier reste dans le serveur Go, seule source de vérité ; sinon on duplique la validation et la frontière se brouille.
- **Docker Compose** : un conteneur Node de plus à exécuter (≈110-130 Mo RSS mesurés ici), avec son cycle de vie, ses logs et ses mises à jour de sécurité, au lieu de fichiers statiques servis par un serveur web léger ou par le serveur Go.
- **Sujet** : il décourage explicitement les frameworks full-stack qui brouillent la frontière entre présentation et logique métier (« Pas de framework full-stack », CLAUDE.md, principes d'architecture). Next.js avec BFF est précisément ce type d'outil : utilisable seulement avec une discipline stricte, à justifier dans l'ADR. Le contrat OpenAPI devrait alors aussi couvrir ou exclure explicitement les routes du BFF.
