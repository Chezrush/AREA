# ADR 0005 — Client web : React + Vite (SPA)

- **Statut** : Accepté
- **Date** : 2026-12-08 (proposé le 2026-12-01)
- **Décideurs** : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), décision du groupe le 2026-12-08
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : —
- **Updated**: 2026-12-14, what was built (last section); the decision does not change

## Pourquoi cette décision mérite un ADR

Le framework web détermine la bibliothèque du builder (seule interface de création des workflows),
l'outillage i18n et a11y, la surface de dépendances npm du produit et une partie de la CI. En changer
après le MVP oblige à réécrire tout le client, builder compris.

## Contexte

Client mince : la logique métier est sur le serveur Go (ADR 0001), et le contrat est OpenAPI. Le sujet
décourage les frameworks full-stack. Il faut WCAG AA, deux langues, un catalogue lu depuis
`about.json`, et des jetons jamais exposés au JavaScript.

## Alternatives réelles

Trois spikes sur la même cible, avec mesures (`doc/web/choix-techno-web.md`, § 3) : **React + Vite**,
**Vue 3 + Vite**, **Svelte 5 + Vite (SPA)**. Angular envisagé, non testé. **Next.js 16 (SSR + BFF)**, envisagé par le groupe, a été mesuré (395 / 500, 1 violation axe,
JS client 176 Ko gzip, conteneur Node ~108 Mio). Le sujet décourage les frameworks full-stack : s'il était retenu, le BFF
resterait un relais (session + proxy) sans règle métier. Nuxt et SvelteKit en mode serveur non testés.

## Décision

**React 19 + Vite 8, SPA TypeScript, react-i18next.** Session par cookie httpOnly posé par le serveur
(`credentials: 'include'`), aucun jeton dans `localStorage`. `dangerouslySetInnerHTML` est interdit par
lint (`react/no-danger`). CSP stricte servie par le conteneur web.

**Next.js n'est pas retenu, pour ce projet** (scénario de compromis TC-06,
[`doc/plan/scenarios-qualite.md`](../plan/scenarios-qualite.md)) :

1. Le sujet décourage fortement les frameworks full-stack et place toute la logique métier sur le serveur Go.
   Avec Next.js, un second serveur (le BFF) s'intercale entre le navigateur et l'API, et il faudrait prouver
   en revue puis devant le jury qu'il ne porte aucune règle métier. Une SPA n'a pas de serveur à elle : la
   frontière est nette par construction.
2. Ses deux apports comptent peu pour AREA. Le SSR accélère le premier affichage et le référencement, sans
   enjeu pour une application derrière une connexion. Garder la session hors du JavaScript s'obtient aussi
   avec le cookie httpOnly posé par le serveur Go (montré par le spike React).
3. Il coûte plus sur ce qui est mesuré : JS client deux fois plus lourd (176 Ko contre 88 Ko gzip), un
   conteneur Node de plus (~108 Mio) au lieu de fichiers statiques, CSP stricte non démontrée.

Ce que l'on perd en l'écartant : pas de rendu côté serveur, donc un premier affichage qui attend le chargement
du JavaScript.

## Conséquences acceptées

- **Positives** : `@xyflow/react` disponible pour le builder. Plus petite surface de dépendances mesurée
  (29 paquets, 0 vulnérabilité). i18n mature. 0 violation axe sur le parcours testé.
- **Négatives** : le bundle le plus lourd des trois (88 Ko gzip contre 49 Ko pour Vue et 38 Ko pour
  Svelte). Le builder n'est pas encore prototypé : risque reporté au MVP.
- **Avec Vue** : produit identique pour l'utilisateur, bundle plus léger, builder sur Vue Flow
  (portage communautaire), version de TypeScript à épingler (incompatibilité TS 7 / vue-tsc observée).
- **Avec Svelte** : client le plus léger, mais lib i18n qui embarque 2 vulnérabilités modérées, ou
  module i18n maison à écrire et maintenir.

## Preuves

- `doc/web/choix-techno-web.md` (matrice pondérée, sensibilité, limites).
- `doc/web/spikes/{react,vue,svelte}/README.md` : chaque mesure a sa commande de reproduction.

## Update of 2026-12-14: what was built

The decision stands and the status stays accepted.

**Built** in `web/`:

- React 19, Vite 8, TypeScript, react-i18next, in English and French (`web/src/i18n/`). A lint plugin
  refuses untranslated text in a component (`web/biome/no-untranslated-text.grit`).
- React Router, TanStack Query, React Aria Components, react-hook-form with zod, CSS Modules. The API
  client is generated from the OpenAPI contract in `packages/api-client`, which `mobile` uses too.
- `gateway` sets the session cookie `__Host-area_session`, `HttpOnly`, `Secure`, `SameSite=Lax`
  (`server/internal/gateway/httpapi/session.go`). The API is on the same origin under `/api`, so `fetch`
  sends the cookie by default: the code does not set `credentials: 'include'`. `localStorage` only holds
  the chosen language.
- The CSP is served by the web container (`web/nginx/security-headers.conf`): no inline script, and two
  style hashes for React Aria, checked by `web/src/test/csp.test.tsx`. The lint rule is Biome's
  `noDangerouslySetInnerHtml`.

**What differs from the consequences above**

- **The builder is a list of steps, not a canvas** (contract section 11), and `@xyflow/react` is not a
  dependency. A read-only graph view may come later. The builder ecosystem, a main argument of the
  comparison (weight 20 of 100), has therefore not been used.
- The choice still holds without it: removing that criterion from the matrix of
  [the comparison](../web/choix-techno-web.md) (section 5) gives React 370, Vue 360 and Svelte 310 out
  of 400. The margin over Vue is small, and comes from the code shared with `mobile`.
- **On 14 December, `main` runs no axe or end-to-end test on `web/`** (#83), although the contract
  (section 11) asks for Playwright and axe. The "0 violation" above is the result of the spike, not of the product.
