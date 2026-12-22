> **Traduction** de [`adr/0005-client-web.md`](../../en/adr/0005-client-web.md). En cas d'écart, la version anglaise fait foi.

# ADR 0005 — Client web : React + Vite (SPA)

- **Statut** : Accepté
- **Date** : 2026-12-08 (proposé le 2026-12-01)
- **Décideurs** : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), décision du groupe le 2026-12-08
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : —
- **Mis à jour** : 2026-12-14, ce qui a été construit (dernière section) ; la décision ne change pas

## Pourquoi cette décision mérite un ADR

Le framework web détermine la bibliothèque du builder (seule interface de création des workflows),
l'outillage i18n et a11y, la surface de dépendances npm du produit et une partie de la CI. En changer
après le MVP oblige à réécrire tout le client, builder compris.

## Contexte

Client mince : la logique métier est sur le serveur Go (ADR 0001), et le contrat est OpenAPI. Le sujet
décourage les frameworks full-stack. Il faut WCAG AA, deux langues, un catalogue lu depuis
`about.json`, et des jetons jamais exposés au JavaScript.

## Alternatives réelles

Trois spikes sur la même cible, avec mesures (`docs/fr/web/choix-techno-web.md`, § 3) : **React + Vite**,
**Vue 3 + Vite**, **Svelte 5 + Vite (SPA)**. Angular envisagé, non testé. **Next.js 16 (SSR + BFF)**, envisagé par le groupe, a été mesuré (395 / 500, 1 violation axe,
JS client 176 Ko gzip, conteneur Node ~108 Mio). Le sujet décourage les frameworks full-stack : s'il était retenu, le BFF
resterait un relais (session + proxy) sans règle métier. Nuxt et SvelteKit en mode serveur non testés.

## Décision

**React 19 + Vite 8, SPA TypeScript, react-i18next.** Session par cookie httpOnly posé par le serveur
(`credentials: 'include'`), aucun jeton dans `localStorage`. `dangerouslySetInnerHTML` est interdit par
lint (`react/no-danger`). CSP stricte servie par le conteneur web.

**Next.js n'est pas retenu, pour ce projet** (scénario de compromis TC-06,
[`docs/fr/plan/scenarios-qualite.md`](../plan/scenarios-qualite.md)) :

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

- `docs/fr/web/choix-techno-web.md` (matrice pondérée, sensibilité, limites).
- `docs/en/web/spikes/{react,vue,svelte}/README.md` : chaque mesure a sa commande de reproduction.

## Mise à jour du 2026-12-14 : ce qui a été construit

La décision tient et le statut reste accepté.

**Construit** dans `web/` :

- React 19, Vite 8, TypeScript, react-i18next, en anglais et en français (`web/src/i18n/`). Un plugin
  de lint refuse le texte non traduit dans un composant (`web/biome/no-untranslated-text.grit`).
- React Router, TanStack Query, React Aria Components, react-hook-form avec zod, CSS Modules. Le client
  d'API est généré à partir du contrat OpenAPI dans `packages/api-client`, que `mobile` utilise aussi.
- `gateway` pose le cookie de session `__Host-area_session`, `HttpOnly`, `Secure`, `SameSite=Lax`
  (`server/internal/gateway/httpapi/session.go`). L'API est sur la même origine sous `/api`, donc `fetch`
  envoie le cookie par défaut : le code ne définit pas `credentials: 'include'`. `localStorage` ne contient
  que la langue choisie.
- La CSP est servie par le conteneur web (`web/nginx/security-headers.conf`) : aucun script inline, et deux
  empreintes de style pour React Aria, vérifiées par `web/src/test/csp.test.tsx`. La règle de lint est
  `noDangerouslySetInnerHtml` de Biome.

**Ce qui diffère des conséquences ci-dessus**

- **Le builder est une liste d'étapes, pas un canvas** (contrat, section 11), et `@xyflow/react` n'est pas
  une dépendance. Une vue graphe en lecture seule pourra venir plus tard. L'écosystème du builder, un
  argument principal de la comparaison (poids 20 sur 100), n'a donc pas été utilisé.
- Le choix tient sans lui : retirer ce critère de la matrice de
  [la comparaison](../web/choix-techno-web.md) (section 5) donne React 370, Vue 360 et Svelte 310 sur
  400. La marge sur Vue est faible, et vient du code partagé avec `mobile`.
- **Au 14 décembre, `main` n'exécute aucun test axe ni de bout en bout sur `web/`** (#83), alors que le
  contrat (section 11) demande Playwright et axe. Le « 0 violation » ci-dessus est le résultat du spike, pas du produit.
