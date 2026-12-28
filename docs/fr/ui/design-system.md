> **Traduction** de [`ui/design-system.md`](../../en/ui/design-system.md). En cas d'écart, la version anglaise fait foi.

# Guide d'interface partagé : web et mobile

- **Statut** : Proposé, à relire par les responsables des deux clients
- **Date** : 2026-12-11
- **Périmètre** : le client web (`web/`) et le client Android (`mobile/`)

Chaque affirmation est marquée **Fait** (dans le dépôt, démontrable) ou **Prévu** (décidé, pas encore
écrit). Le contrat de code (`docs/en/CODE_CONTRACT.md`) l'emporte sur ce guide en cas de désaccord.

## 1. Ce qui est partagé, ce qui ne l'est pas

Les deux clients doivent avoir l'apparence et le comportement d'un seul produit, mais React DOM et React Native ne rendent pas les
mêmes éléments. Les clients partagent donc tout, sauf le code de rendu.

| Partagé entre web et mobile | Écrit une fois par plateforme |
|---|---|
| Design tokens, dans `packages/ui-tokens` (section 2) | Composants visibles (`<button>` sur le web, `<Pressable>` sur Android) |
| Clés et textes de traduction (section 5) | Mise en page et navigation (React Router sur le web, Expo Router sur mobile) |
| Client d'API et types (`packages/api-client`, contrat § 10) | API d'accessibilité de la plateforme (ARIA sur le web, `accessibilityLabel` sur Android) |
| Noms, props et comportement des composants (section 3) | Technique de style (Tailwind CSS sur le web, `StyleSheet` sur mobile : ADR 0019) |

Pourquoi pas des composants partagés (React Native Web, Tamagui) : ils lieraient le client web à React Native
et feraient abandonner React Aria Components, que le contrat impose sur le web (§ 11).

## 2. Design tokens

**Fait** sur les deux clients : les tokens de `packages/ui-tokens`, avec un thème clair et un thème sombre. `source.ts`
est le seul endroit où ils sont écrits ; `pnpm --filter @area/ui-tokens gen` produit les variables CSS et l'objet
TypeScript. `packages/ui-tokens/src/contrast.test.ts` liste les paires utilisées et échoue quand un texte passe sous
4,5:1 ou une bordure sous 3:1, dans l'un des deux thèmes.

- Sur le web, `@area/ui` les utilise. Le web suit le thème du système ; il n'a pas encore de sélecteur de thème.
- Sur mobile, `@area/ui-native` les utilise, et `mobile/src/theme/theme.test.ts` revérifie les textes des écrans.

Les noms décrivent un **rôle**, jamais une couleur, pour qu'une valeur puisse changer sans rien renommer.

Sur le web, les tailles de texte sont en `rem` et suivent donc le réglage du navigateur. Sur mobile, les nombres sont des
pixels indépendants de la densité, et les tailles de texte doivent suivre la taille de police du système (`allowFontScaling`
reste activé).

## 3. Composants

Un composant a **le même nom, les mêmes props et le même comportement** sur les deux clients ; seul son rendu diffère. Chaque
entrée ci-dessous indique où il est fait.

| Composant | Props | Comportement | Web | Mobile |
|---|---|---|---|---|
| `Layout` | aucune (entoure l'écran courant) | Sur le web, un utilisateur a le `SideNav` de `@area/ui` : une colonne, un rail d'icônes, puis des barres sur téléphone. La page courante est marquée par une pastille pleine et `aria-current`. Le bouton du compte ouvre un panneau avec l'adresse e-mail, la langue et la déconnexion ; Échap le ferme et rend le focus ; une déconnexion qui échoue le ferme, et la page dit pourquoi. Un visiteur a les liens de connexion et d'inscription, et la langue. Chaque page commence par un lien « Aller au contenu », et le focus passe au `h1` de la nouvelle page après chaque navigation | **Fait** : `web/src/components/Layout.tsx`, `AppLayout.tsx` et `AccountPanel.tsx` ; `AuthPage.tsx` pour les pages hors connexion | **Prévu** |
| `LanguageSelect` | aucune | Liste EN et FR, chacune nommée dans sa propre langue (`English`, `Français`) ; la langue choisie porte une coche ; le choix est enregistré et appliqué aussitôt | **Fait** : `web/src/components/LanguageSelect.tsx` (sur `Select`) | **Prévu** |
| `Select` | `label`, `value`, `onChange`, `options`, `placeholder`, `error`, and `groups`, `isRequired`, `isLabelInline` (web seulement) | Liste déroulante avec un libellé visible. Les groupes ont un titre, et le choix s'affiche sous la forme `group · option` ; l'option choisie porte une coche | **Fait** : `Select` de `@area/ui` | Dans `@area/ui-native`, pas encore utilisé par l'app |
| `Checkbox` | `label`, `isSelected`, `onChange` | Case à cocher avec son libellé, pour une valeur oui ou non. Cochée : une coche, pas la couleur seule | **Fait** : `Checkbox` de `@area/ui` | Dans `@area/ui-native`, pas encore utilisé par l'app |
| `Switch` | `label`, `isSelected`, `onChange` | Active ou désactive quelque chose. `label` dit quoi. Activé : une coche, pas la couleur seule ; un badge à côté donne l'état en mots | **Fait** : `Switch` de `@area/ui` | **Fait** : `Switch` de `@area/ui-native` |
| `ShowMore` | `list`, `onAdded` | Ajoute la page suivante à une liste, tant qu'il y en a une, et dit pourquoi il n'a pas pu. Le focus passe au premier élément ajouté | **Fait** : `web/src/components/ShowMore.tsx` | Pas de composant partagé : l'écran de liste a son propre bouton |
| `TextField` | `label`, `hint`, `error`, `isMultiline`, et les props habituelles d'un champ (`type`, `autoComplete`, `value`…) | Libellé visible, aide et erreur avec le champ, toutes deux lues avec lui. Invalide : icône, texte et bordure plus épaisse | **Fait** : `TextField` de `@area/ui` | **Fait** : `TextField` de `@area/ui-native` (l'erreur, sinon l'aide, est son indice d'accessibilité) |
| `Button` | `label`, `variant`, `pendingLabel`, `isPending`, `onPress`, `type` | En attente : annonce `pendingLabel`, ignore les appuis et garde le focus. Le libellé reste, avec un indicateur de chargement | **Fait** : `Button` de `@area/ui` ; avec `href`, c'est un lien | **Fait** : `Button` de `@area/ui-native` |
| `Alert` | `children` | Erreur portant sur tout un formulaire ou toute une page, avec une icône ; les lecteurs d'écran la lisent quand elle apparaît | **Fait** : `FormMessage` et `Notice` de `@area/ui` | **Fait** : `FormMessage` de `@area/ui-native` (rôle `alert` et région live assertive) |
| `RetryAlert` | `children`, `isRetrying`, `onRetry` | `Alert` sur quelque chose qui n'a pas pu être chargé, suivie d'un bouton pour réessayer | **Fait** : `web/src/components/RetryAlert.tsx` | **Fait** : `LoadError` dans `mobile/src/components/QueryStates.tsx` |

Pour ajouter un composant, ajouter une ligne ici dans la même pull request, avec ses props et les états qu'il montre
(focus, désactivé, erreur, chargement, sélectionné).

## 4. Règles d'accessibilité (WCAG AA)

Les deux clients :

- **Jamais la couleur seule** : un état se montre aussi par un texte, une icône ou une marque (la coche de
  `LanguageSelect`).
- **Focus visible** : le web dessine un anneau de 3 px de la couleur du texte avec `:focus-visible` ; Android garde un
  état de focus visible pour l'accès au clavier et par contacteur.
- **Cibles** : au moins 44 px sur le web, 48 dp sur Android.
- **Libellés** : chaque contrôle a un libellé visible ou un nom accessible (`aria-label` sur le web,
  `accessibilityLabel` sur Android) ; une icône décorative est masquée aux technologies d'assistance.
- **Taille du texte** : web en `rem`, Android suit la taille de police du système ; les mises en page se réorganisent à 200 % de texte.
- **Mouvement** : chaque animation s'arrête quand le système demande moins de mouvement. Sur le web, elle est sous
  `motion-safe:` ; sur mobile, les composants de `@area/ui-native` (interrupteur, indicateur de chargement, champ en
  erreur) le vérifient, et toute nouvelle animation vérifie `AccessibilityInfo.isReduceMotionEnabled()`.

## 5. Traductions

- **Mêmes clés** sur les deux clients, dans `en.json` et `fr.json` (`web/src/i18n/`, `mobile/src/i18n/`).
- Les clés suivent `screen.element.state` : `workflows.title.default`, `layout.language.default`. L'état normal
  est toujours `default` ; la même clé a le même texte sur les deux clients.
- Langue : le choix enregistré, puis la langue de l'appareil ou du navigateur, puis l'**anglais**.
- Aucun texte visible hors des fichiers de traduction. Sur le web, Biome refuse le texte écrit en JSX
  (`web/biome/no-untranslated-text.grit`). La règle doit aussi s'appliquer sur mobile, où `<Text>` est du JSX, mais `biome.json` ne l'applique qu'à `web/src`.

## 6. Changer un token

1. Changer la valeur dans `packages/ui-tokens/src/source.ts`, puis lancer `pnpm --filter @area/ui-tokens gen`.
2. Lancer `pnpm --filter @area/ui-tokens test` et `pnpm --filter mobile test` : les tests de contraste échouent si une
   paire requise passe sous son minimum.
