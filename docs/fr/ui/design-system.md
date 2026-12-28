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
| Design tokens, quand le mobile prendra ceux de `packages/ui-tokens` (section 2) | Composants visibles (`<button>` sur le web, `<Pressable>` sur Android) |
| Clés et textes de traduction (section 5) | Mise en page et navigation (React Router sur le web, Expo Router sur mobile) |
| Client d'API et types (`packages/api-client`, contrat § 10) | API d'accessibilité de la plateforme (ARIA sur le web, `accessibilityLabel` sur Android) |
| Noms, props et comportement des composants (section 3) | Technique de style (Tailwind CSS sur le web, `StyleSheet` sur mobile : ADR 0019) |

Pourquoi pas des composants partagés (React Native Web, Tamagui) : ils lieraient le client web à React Native
et feraient abandonner React Aria Components, que le contrat impose sur le web (§ 11).

## 2. Design tokens

**Fait** sur le web : les tokens de `packages/ui-tokens`, avec un thème clair et un thème sombre. `source.ts` est le
seul endroit où ils sont écrits ; `pnpm --filter @area/ui-tokens gen` produit les variables CSS et l'objet TypeScript.
`packages/ui-tokens/src/contrast.test.ts` liste les paires utilisées et échoue quand un texte passe sous 4,5:1 ou une bordure sous 3:1, dans l'un
des deux thèmes. Le web suit le thème du système ; il n'a pas encore de sélecteur de thème.

**Fait** sur mobile : une palette antérieure, dans `mobile/src/theme/tokens.ts`. Les tableaux ci-dessous la décrivent.
**Prévu** : le mobile prend les tokens de `packages/ui-tokens` (#282), et ces tableaux disparaissent.

Les noms décrivent un **rôle**, jamais une couleur, pour qu'une valeur puisse changer sans rien renommer.

### Couleurs

Palette : <https://coolors.co/fafafa-e3f2fd-db5461-686963-8aa29e>, plus deux teintes plus sombres (`#C24A56`,
`#667774`) qui atteignent le contraste du texte.

| Mobile | Valeur | Rôle |
|---|---|---|
| `colorBackground` | `#FAFAFA` | Fond de page |
| `colorSurface` | `#E3F2FD` | En-tête, cartes, lignes survolées ou ayant le focus |
| `colorText` | `#686963` | Texte courant, sur n'importe quel fond |
| `colorTextMuted` | `#667774` | Texte secondaire sur le fond ; bordures |
| `colorPrimary` | `#C24A56` | Liens et boutons principaux |
| `colorOnPrimary` | `#FFFFFF` | Texte sur un bouton principal |
| `colorAccent` | `#DB5461` | Anneau de focus et bordures seulement, jamais de texte |
| `colorDecorative` | `#8AA29E` | Décoration seulement, jamais d'information |

### Quelle couleur sur quel fond

Mesuré avec la formule WCAG 2.2 ; `mobile/src/theme/tokens.test.ts` échoue si un changement de valeur casse une paire requise.

| Premier plan | Sur | Rapport | Autorisé pour |
|---|---|---|---|
| text | background | 5.31:1 | texte |
| text | surface | 4.85:1 | texte |
| text-muted | background | 4.52:1 | texte |
| text-muted | surface | 4.13:1 | bordures seulement (sous 4.5:1) |
| primary | background | 4.56:1 | texte |
| primary | surface | 4.17:1 | bordures seulement (sous 4.5:1) |
| on-primary | primary | 4.76:1 | texte |
| accent | background | 3.69:1 | anneau de focus, bordures (au moins 3:1) |
| accent | surface | 3.37:1 | anneau de focus, bordures (au moins 3:1) |
| decorative | background | 2.60:1 | rien qui porte une information |

### Autres tokens

| Mobile | Valeur | Usage |
|---|---|---|
| `fontSizeSm` … `fontSizeXl` | 14, 16, 20, 28 | Tailles de texte |
| `lineHeight` | 1.5 | Texte courant |
| `space1` … `space8` | 4 à 32 | Marges et espacements internes |
| `radiusSm`, `radiusMd` | 4, 8 | Coins |
| `targetMin` | **48 dp** | Plus petite cible tactile ou cliquable |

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
| `Select` | `label`, `value`, `onChange`, `options`, `groups`, `placeholder`, `error`, `isRequired`, `isLabelInline` | Liste déroulante avec un libellé visible. Les groupes ont un titre, et le choix s'affiche sous la forme `group · option` ; l'option choisie porte une coche | **Fait** : `Select` de `@area/ui` | **Prévu** |
| `Checkbox` | `label`, `isSelected`, `onChange` | Case à cocher avec son libellé, pour une valeur oui ou non. Cochée : une coche, pas la couleur seule | **Fait** : `Checkbox` de `@area/ui` | **Prévu** |
| `Switch` | `label`, `isSelected`, `onChange` | Active ou désactive quelque chose. `label` dit quoi. Activé : une coche, pas la couleur seule ; un badge à côté donne l'état en mots | **Fait** : `Switch` de `@area/ui` | Pas de composant partagé : l'écran de liste utilise le `Switch` de React Native |
| `ShowMore` | `list`, `onAdded` | Ajoute la page suivante à une liste, tant qu'il y en a une, et dit pourquoi il n'a pas pu. Le focus passe au premier élément ajouté | **Fait** : `web/src/components/ShowMore.tsx` | Pas de composant partagé : l'écran de liste a son propre bouton |
| `TextField` | `label`, `hint` (web) ou `description` (mobile), `error`, `isMultiline` (web seulement pour l'instant), et les props habituelles d'un champ (`type`, `autoComplete`, `value`…) | Libellé visible, aide et erreur avec le champ, toutes deux lues avec lui. Invalide : icône, texte et bordure plus épaisse | **Fait** : `TextField` de `@area/ui` | **Fait** : `mobile/src/components/TextField.tsx` (`TextInput` ; l'erreur et l'aide sont son indice d'accessibilité) |
| `Button` | `label` (web) ou `children` (mobile), `variant` (web seulement pour l'instant), `pendingLabel`, `isPending`, `onPress`, `type` | En attente : annonce `pendingLabel`, ignore les appuis et garde le focus. Sur le web, le libellé reste, avec un indicateur ; sur mobile, `pendingLabel` le remplace | **Fait** : `Button` de `@area/ui` ; avec `href`, c'est un lien | **Fait** : `mobile/src/components/Button.tsx` (`Pressable`, au moins 48 dp ; en attente, il affiche aussi un indicateur de chargement et est annoncé comme occupé) |
| `Alert` | `children` | Erreur portant sur tout un formulaire ou toute une page, avec une icône ; les lecteurs d'écran la lisent quand elle apparaît | **Fait** : `FormMessage` et `Notice` de `@area/ui` | **Fait** : `mobile/src/components/Alert.tsx` (rôle `alert` et région live polie) |
| `RetryAlert` | `children`, `isRetrying`, `onRetry` | `Alert` sur quelque chose qui n'a pas pu être chargé, suivie d'un bouton pour réessayer | **Fait** : `web/src/components/RetryAlert.tsx` | **Prévu** |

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
- **Mouvement** : sur le web, chaque animation est sous `motion-safe:` et s'arrête donc quand le système demande
  moins de mouvement. Aucun sur mobile aujourd'hui ; une animation future vérifie `AccessibilityInfo.isReduceMotionEnabled()`
  sur Android.

## 5. Traductions

- **Mêmes clés** sur les deux clients, dans `en.json` et `fr.json` (`web/src/i18n/`, `mobile/src/i18n/`).
- Les clés suivent `screen.element.state` : `workflows.title.default`, `layout.language.default`. L'état normal
  est toujours `default` ; la même clé a le même texte sur les deux clients.
- Langue : le choix enregistré, puis la langue de l'appareil ou du navigateur, puis l'**anglais**.
- Aucun texte visible hors des fichiers de traduction. Sur le web, Biome refuse le texte écrit en JSX
  (`web/biome/no-untranslated-text.grit`). La règle doit aussi s'appliquer sur mobile, où `<Text>` est du JSX, mais `biome.json` ne l'applique qu'à `web/src`.

## 6. Changer un token

Sur le web :

1. Changer la valeur dans `packages/ui-tokens/src/source.ts`, puis lancer `pnpm --filter @area/ui-tokens gen`.
2. Lancer `pnpm --filter @area/ui-tokens test` : le test de contraste échoue si une paire requise passe sous son minimum.

Sur mobile, jusqu'à #282 : changer `mobile/src/theme/tokens.ts` et les tableaux de la section 2, puis lancer les tests mobiles.
