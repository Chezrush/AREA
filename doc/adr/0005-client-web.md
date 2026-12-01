# ADR 0005 — Client web : React + Vite (SPA), Next.js à trancher par le groupe

- **Statut** : Proposé — à valider par le groupe
- **Date** : 2026-12-01
- **Décideurs** : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), à confirmer en séance
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : —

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

## Décision proposée

**React 19 + Vite 8, SPA TypeScript, react-i18next.** Session par cookie httpOnly posé par le serveur
(`credentials: 'include'`), aucun jeton dans `localStorage`. `dangerouslySetInnerHTML` est interdit par
lint (`react/no-danger`). CSP stricte servie par le conteneur web.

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
