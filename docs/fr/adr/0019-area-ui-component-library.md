> **Traduction** de [`adr/0019-area-ui-component-library.md`](../../en/adr/0019-area-ui-component-library.md). En cas d'écart, la version anglaise fait foi.

# ADR 0019 : Bibliothèque de composants d'interface AREA

- **Statut** : Proposé
- **Date** : 2026-12-19
- **Décideurs** : le groupe, à accepter une fois tranchée la question du style web ci-dessous
- **Jalon** : après le MVP
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Trois clients dessineront le même produit : `web` (React DOM, [ADR 0005](0005-client-web.md)), `mobile`
(Expo, [ADR 0002](0002-technologie-client-mobile.md)) et `back-office` ([ADR 0018](0018-back-office-separate-site.md)). Aujourd'hui :

- `web/src/components/` contient 12 composants ; 6 d'entre eux enveloppent React Aria Components
  (`react-aria-components` 1.23.0), que 11 fichiers de `web/src` importent. Le web compte 25 fichiers
  `*.module.css` (758 lignes) et aucune dépendance Tailwind dans `web/package.json`.
- `mobile/src/components/` contient 3 composants (`Alert`, `Button`, `TextField`) stylés avec `StyleSheet`.
- Les jetons existent deux fois, à la main : `web/src/styles/tokens.css` et `mobile/src/theme/tokens.ts`,
  maintenus égaux par deux tests. `packages/` ne contient que `api-client`.
- La passation de design (`design/design-system/passation/`) décrit 43 composants dans `composants.json`
  (20 pour web, iOS et Android ; 10 web seulement ; 5 back-office seulement), 246 écrans dans `ecrans.json`,
  les textes dans `i18n/`, et les jetons sous trois formes : `tokens.css`, `tokens.ts` et un thème
  Tailwind / NativeWind (`tailwind.config.ts`). Pour chaque composant, elle nomme la primitive React Aria et
  celle de React Native.
- Les jetons de la passation (palette « Sirop » : `--mandarine`, `--ground`, `--ink`, espacements en px
  jusqu'à 96) ne correspondent pas aux jetons du code (`--color-background`, `--color-primary`, espacements
  en rem jusqu'à 2 rem).

Le contrat de code 1.3.0, § 11, laisse le style web ouvert (CSS Modules aujourd'hui, Tailwind v4 possible)
et renvoie à cet ADR. Le § 12 fait suivre le web au mobile : `StyleSheet` avec les jetons partagés, ou
NativeWind avec Tailwind.

## Pourquoi cette décision mérite un ADR

Elle fixe la façon d'écrire chaque écran de trois clients, ajoute des paquets et un job de CI, et coûte cher
à défaire une fois les 43 composants écrits. Elle porte aussi l'exigence WCAG AA du sujet dans chaque
composant.

## Options considérées

1. **Garder les composants locaux à chaque client, sans bibliothèque partagée** (aujourd'hui). Écartée pour
   ce projet : les jetons sont déjà copiés à la main et divergent (la palette de la passation n'est pas dans
   le code), le back-office serait une troisième copie, et aucun catalogue ne montre les états d'un
   composant pour une revue d'accessibilité.
2. **Une bibliothèque toute faite importée comme dépendance** (MUI, Chakra et équivalents). Écartée : son
   apparence doit être surchargée pour suivre la passation, son accessibilité dépend de son cycle de
   publication et non de nos tests, et sur le web elle remplacerait React Aria Components, déjà adopté
   (§ 11). Une correction de composant attend une publication en amont, alors que le § 10 exige déjà une
   justification pour chaque dépendance.
3. **Tamagui ou un autre framework d'interface universel.** Écartée : un seul moteur de style et une seule
   API de composants pour les deux environnements, ce qui abandonne React Aria Components sur le web et
   ajoute un compilateur à Vite et à Expo. Quatre membres, dont deux responsables des clients,
   maintiendraient cette couche pour un gain dont nous n'avons pas besoin : le builder n'existe que sur le
   web, donc les clients partagent peu d'écrans complexes.
4. **Une seule implémentation multiplateforme (React Native Web).** Écartée : le web rendrait des primitives
   React Native et perdrait le HTML sémantique et les motifs ARIA que donne React Aria (gestion du focus,
   clavier sur `Select`, `Switch`, dialogues), sur lesquels s'appuie notre contrôle axe en CI. Le
   [guide d'interface partagé](../ui/design-system.md) (§ 1) consigne déjà ce choix.
5. **Jetons partagés, composants copiés, deux implémentations** (retenue ci-dessous).

## Décision (proposée)

- **Jetons** : une seule source, dans un paquet versionné de l'espace de travail. Il produit les variables
  CSS (clair, sombre, `data-theme`, `prefers-color-scheme`) et l'objet TypeScript typé, ainsi que le thème
  Tailwind / NativeWind si Tailwind est choisi. Les clients l'importent ; personne ne recopie une valeur.
  Les tests de contraste le suivent.
- **Composants** : copiés depuis un registre au format shadcn. Le code est copié dans le dépôt et nous
  appartient, il n'est pas importé d'une dépendance : une correction d'accessibilité est une pull request,
  pas une mise à jour.
- **Deux implémentations sous les mêmes noms et props** : le web sur React Aria Components, le mobile sur
  les primitives React Native, comme les liste `composants.json` (champs `ra` et `rn`). Le comportement et
  les états font contrat ; le rendu diffère.
- **Storybook** pour le web et pour React Native : une story par état listé dans `composants.json` (pour
  `Button` : repos, survol, appui, focus, désactivé, en cours), en anglais et en français.

## Point ouvert : style web, Tailwind v4 ou CSS Modules

Tranché en faveur de CSS Modules dans #30 (contrat de code 1.2.1), rouvert par le propriétaire du web le
2026-12-21. Cet ADR ne le tranche pas. Les faits :

- **CSS Modules aujourd'hui** : 25 fichiers, typés par `*.module.d.css.ts`, qui lisent tous les jetons
  `var(--…)`. Aucun coût de migration, aucun plugin de build. Le mobile reste sur `StyleSheet` (§ 12).
- **La passation propose Tailwind et des variables simples** : `tailwind.config.ts` est une configuration
  JavaScript (`content`, `darkMode`, `theme.extend`), la forme de Tailwind v3. Tailwind v4 se configure en
  CSS (`@theme`) ; une configuration JavaScript demande la directive de compatibilité `@config` ou une
  réécriture. Les couleurs lisent les variables de `tokens.css` : les variables s'utilisent sans Tailwind.
- **La tension** : les composants au format shadcn portent des classes Tailwind dans leur TSX. Avec CSS
  Modules, chaque composant copié doit être réécrit : classes déplacées dans un `.module.css`, variantes
  traduites en noms de classes, thème sombre écrit avec les variables des jetons. C'est une réécriture par
  composant, faite une fois à la copie puis à chaque mise à jour amont que nous voulons reprendre. Avec
  Tailwind, la copie est directe, mais les 25 modules existants sont migrés, `tailwindcss` entre dans le
  build web, et le mobile passe à NativeWind (§ 12), qui doit prendre en charge la version de Tailwind
  choisie sur Expo SDK 58.

Critères pour le propriétaire du web : coût de migration des 25 modules contre coût de réécriture de chaque
composant copié ; adoption ou non de NativeWind par le mobile ; lisibilité des longues chaînes de classes
en revue ; effet sur la CSP (aucun attendu dans les deux cas, les deux produisent du CSS statique, à
vérifier). **Pour passer à Accepté**, cet ADR a besoin du choix écrit ici avec son coût mesuré (un composant
copié des deux façons suffit comme spike), des § 11 et § 12 du contrat de code amendés, et de
l'emplacement des paquets ci-dessous validé.

## Conséquences

- **Paquets (proposition)** : `packages/design-tokens/` (jetons), `packages/ui-web/` et `packages/ui-native/`
  (composants copiés et stories), dans le motif `packages/*` déjà présent dans l'espace de travail,
  consommés avec `workspace:*` comme `@area/api-client`. Chacun a une `version` et une entrée de changelog
  quand il change.
- **Back-office** (ADR 0018) : il utilise `packages/ui-web/` tel quel ; ses cinq composants propres
  (`AdminShell`, `ApprovalCard`…) restent dans le back-office tant qu'un second client n'en a pas besoin.
- **Storybook en CI** : le Storybook web est construit et contrôlé avec axe à chaque pull request qui
  touche un paquet d'interface ; cela ajoute une étape et des minutes à `CI gate`. Le Storybook React
  Native tourne sur un appareil ou un émulateur : en CI, il se limite à un contrôle de build ; la revue sur
  appareil est manuelle.
- **Par composant** : une story par état, le contrôle axe (zéro violation `serious` ou `critical`, comme au
  § 11), un test clavier sur le web, un libellé accessible et une cible de 48 dp sur Android, aucun texte
  hors des clés i18n.
- **Dérive des jetons** : `design/design-system/passation/` est un instantané, pas la source. Adopter la
  palette « Sirop » est un changement à part : il relance les tests de contraste et met à jour le guide
  d'interface partagé. La passation indique des cibles de 44 px ; Android garde 48 dp. Les passations
  suivantes sont comparées au paquet, pas recopiées par-dessus.
- **Coût accepté** : deux implémentations de chaque composant partagé, et un registre à tenir à jour.

## ADR liés

- [ADR 0002](0002-technologie-client-mobile.md) : client mobile, Expo.
- [ADR 0005](0005-client-web.md) : client web, React et Vite, React Aria Components.
- ADR 0018 : client back-office.
