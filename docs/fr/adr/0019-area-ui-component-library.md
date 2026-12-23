> **Traduction** de [`adr/0019-area-ui-component-library.md`](../../en/adr/0019-area-ui-component-library.md). En cas d'écart, la version anglaise fait foi.

# ADR 0019 : Bibliothèque de composants d'interface AREA

- **Statut** : Accepté
- **Date** : 2026-12-22 (proposé le 2026-12-19)
- **Décideurs** : le groupe
- **Jalon** : après le MVP
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Trois clients dessinent le même produit : `web` (React DOM, [ADR 0005](0005-client-web.md)), `mobile`
(Expo, [ADR 0002](0002-technologie-client-mobile.md)) et `back-office` ([ADR 0018](0018-back-office-separate-site.md)). Avant cette décision :

- `web/src/components/` contenait 12 composants, dont 6 sur React Aria Components. Le web comptait 25
  fichiers `*.module.css` (758 lignes) et aucune dépendance Tailwind.
- `mobile/src/components/` contenait 3 composants stylés avec `StyleSheet`.
- Les jetons existaient deux fois, à la main (`web/src/styles/tokens.css`, `mobile/src/theme/tokens.ts`).
- La passation de design (`design/design-system/passation/`) décrit 43 composants, leurs écrans, leurs
  textes et des jetons dans la palette « Sirop », que le code n'utilise pas. Elle nomme pour chaque composant
  une primitive React Aria et une primitive React Native.

Le contrat de code 1.3.0 laissait le style web ouvert et renvoyait à cet ADR.

## Pourquoi cette décision mérite un ADR

Elle fixe la façon d'écrire chaque écran, ajoute des paquets à l'espace de travail et coûte cher à défaire
une fois les composants écrits. Elle porte aussi l'exigence WCAG AA du sujet dans chaque composant.

## Options considérées

1. **Des composants locaux à chaque client, sans bibliothèque partagée.** Écartée : les jetons étaient déjà
   copiés à la main, le back-office serait une troisième copie, et aucun catalogue ne montrait les états d'un
   composant.
2. **Une bibliothèque toute faite (MUI, Chakra et équivalents).** Écartée : son apparence doit être
   surchargée pour suivre la passation, son accessibilité dépend de son cycle de publication, et sur le web
   elle remplacerait React Aria Components.
3. **Tamagui ou React Native Web, une seule implémentation pour tous les clients.** Écartée : le web
   perdrait le HTML sémantique et les motifs ARIA de React Aria, et les clients partagent peu d'écrans
   complexes (le builder n'existe que sur le web).
4. **Des composants copiés depuis un registre au format shadcn** (la proposition précédente). Écartée : la
   bibliothèque est un paquet interne que les clients importent, donc une correction se fait une fois et
   aucun registre n'est à tenir à jour. Le code reste dans ce dépôt et nous appartient.
5. **Garder CSS Modules sur le web.** Ni migration ni plugin de build. Écartée : les variantes et les états
   seraient traduits à la main en noms de classes dans chaque composant, et l'outil n'impose pas les valeurs
   des jetons.
6. **Des jetons partagés et une bibliothèque web interne stylée avec Tailwind CSS v4** (retenue).

## Décision

- **Jetons** : `packages/ui-tokens` (`@area/ui-tokens`) est la source unique. Il génère les variables CSS
  (clair, sombre, `data-theme`, `prefers-color-scheme`, mouvement réduit) et des constantes TypeScript
  typées. Les clients l'importent ; personne ne recopie une valeur.
- **Composants web** : `packages/ui` (`@area/ui`), consommé avec `workspace:*`, sans étape de build ni
  registre. Chaque composant enveloppe une primitive React Aria Components quand elle existe, reprend les
  noms et les props de l'inventaire de la passation, et documente ses écarts.
- **Styles** : Tailwind CSS v4 avec `tailwind-variants`. La feuille de styles de la bibliothèque retire les
  couleurs, espacements, rayons, tailles de texte, ombres, flous et courbes de Tailwind : pour eux, seules
  les valeurs des jetons existent. Les graisses, l'interlignage, l'interlettrage et les largeurs gardent les
  échelles de Tailwind.
- **Catalogue** : Storybook dans `packages/ui`, construit en CI, chaque story montrée dans les deux thèmes.
- **Back-office** : il utilise `packages/ui` ; un composant reste dans le back-office tant qu'un second
  client n'en a pas besoin.
- **Mobile** : sa propre implémentation React Native, sous les mêmes noms et props, avec les jetons
  partagés. La cible est NativeWind, à une condition : un essai montre qu'une version de NativeWind qui prend
  en charge Tailwind v4 fonctionne sur Expo SDK 58. Au 2026-12-22, cette prise en charge est dans
  NativeWind 5.0.0-rc.2, une version candidate ; la branche stable, 4.2, vise Tailwind 3. D'ici l'essai, le
  mobile garde `StyleSheet`.

## Migration et coût

Le web migre un écran par pull request : d'abord le parcours principal (connexion, inscription, liste des
AREA, builder, historique, services), puis le reste. CSS Modules et Tailwind cohabitent pendant ce temps. Le
point de départ est de 25 modules et 758 lignes. La durée n'a pas été mesurée.

La version précédente de cet ADR demandait, avant acceptation, un essai écrivant un composant des deux
façons. Il n'a pas été fait : le groupe a décidé sans lui. Les premiers composants sont dans les pull
requests #338, #393, #447 et #468.

## Conséquences

- Deux implémentations de chaque composant partagé par le web et le mobile ; les noms, les props et le
  comportement font contrat.
- **Pas encore en place** : le test de contraste des nouveaux jetons et le contrôle axe des stories. Les
  couleurs de la passation sont inchangées, et certaines sont sous WCAG AA sur fond clair. Les contrôles axe
  existants des pages web restent. Les deux doivent être faits avant de considérer un écran migré comme
  terminé.
- Le build web gagne Tailwind. Il produit du CSS statique et des polices auto-hébergées ; le comportement
  sous la politique de sécurité de contenu de `nginx` reste à vérifier au branchement du web.
- Adopter la palette « Sirop » change l'apparence du web ; le
  [guide d'interface partagé](../ui/design-system.md) est mis à jour avec le premier écran migré.
- La passation indique des cibles de 44 px ; Android garde 48 dp. Les passations suivantes sont comparées
  aux paquets, pas recopiées par-dessus.

## ADR liés

- [ADR 0002](0002-technologie-client-mobile.md) : client mobile, Expo.
- [ADR 0005](0005-client-web.md) : client web ; ses CSS Modules sont remplacés par cette décision.
- [ADR 0018](0018-back-office-separate-site.md) : client back-office.
