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
| Design tokens : mêmes noms, mêmes valeurs (section 2) | Composants visibles (`<button>` sur le web, `<Pressable>` sur Android) |
| Clés et textes de traduction (section 5) | Mise en page et navigation (React Router sur le web, Expo Router sur mobile) |
| Client d'API et types (`packages/api-client`, contrat § 10) | API d'accessibilité de la plateforme (ARIA sur le web, `accessibilityLabel` sur Android) |
| Noms, props et comportement des composants (section 3) | Technique de style (Tailwind CSS sur le web, `StyleSheet` sur mobile : ADR 0019) |

Pourquoi pas des composants partagés (React Native Web, Tamagui) : ils lieraient le client web à React Native
et feraient abandonner React Aria Components, que le contrat impose sur le web (§ 11).

## 2. Design tokens

**Fait** sur le web : `web/src/styles/tokens.css`, vérifié par `web/src/styles/tokens.test.ts`.
**Fait** sur mobile : les tokens de `packages/ui-tokens`, en thème clair et sombre, à travers `@area/ui-native`.
`mobile/src/theme/theme.test.ts` échoue quand un texte passe sous 4.5:1 sur son fond. Les tableaux ci-dessous ne décrivent que les tokens web.

Les noms décrivent un **rôle**, jamais une couleur, pour qu'une valeur puisse changer sans rien renommer.

### Couleurs

Palette : <https://coolors.co/fafafa-e3f2fd-db5461-686963-8aa29e>, plus deux teintes plus sombres (`#C24A56`,
`#667774`) qui atteignent le contraste du texte.

| Web (variable CSS) | Mobile | Valeur | Rôle |
|---|---|---|---|
| `--color-background` | `colorBackground` | `#FAFAFA` | Fond de page |
| `--color-surface` | `colorSurface` | `#E3F2FD` | En-tête, cartes, lignes survolées ou ayant le focus |
| `--color-text` | `colorText` | `#686963` | Texte courant, sur n'importe quel fond |
| `--color-text-muted` | `colorTextMuted` | `#667774` | Texte secondaire sur le fond ; bordures |
| `--color-primary` | `colorPrimary` | `#C24A56` | Liens et boutons principaux |
| `--color-on-primary` | `colorOnPrimary` | `#FFFFFF` | Texte sur un bouton principal |
| `--color-accent` | `colorAccent` | `#DB5461` | Anneau de focus et bordures seulement, jamais de texte |
| `--color-decorative` | `colorDecorative` | `#8AA29E` | Décoration seulement, jamais d'information |

### Quelle couleur sur quel fond

Mesuré avec la formule WCAG 2.2 ; `tokens.test.ts` échoue si un changement de valeur casse une paire requise.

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

| Web | Mobile | Valeur | Usage |
|---|---|---|---|
| `--font-size-sm` … `--font-size-xl` | `fontSizeSm` … `fontSizeXl` | 0.875, 1, 1.25, 1.75 rem (14, 16, 20, 28) | Tailles de texte |
| `--line-height` | `lineHeight` | 1.5 | Texte courant |
| `--space-1` … `--space-8` | `space1` … `space8` | 0.25 à 2 rem (4 à 32) | Marges et espacements internes |
| `--radius-sm`, `--radius-md` | `radiusSm`, `radiusMd` | 0.25, 0.5 rem (4, 8) | Coins |
| `--target-min` | `targetMin` | 2.75 rem (44 px) sur le web ; **48 dp** sur Android | Plus petite cible tactile ou cliquable |

Sur le web, les tailles sont en `rem` pour que le texte suive le réglage du navigateur. Sur mobile, les nombres sont des
pixels indépendants de la densité, et les tailles de texte doivent suivre la taille de police du système (`allowFontScaling`
reste activé).

## 3. Composants

Un composant a **le même nom, les mêmes props et le même comportement** sur les deux clients ; seul son rendu diffère. Chaque
entrée ci-dessous indique où il est fait.

| Composant | Props | Comportement | Web | Mobile |
|---|---|---|---|---|
| `Layout` | aucune (entoure l'écran courant) | En-tête avec le nom du produit et les liens des pages principales, la page courante marquée par un trait et un texte en gras, puis le sélecteur de langue pour un visiteur ou `AccountMenu` pour un utilisateur. Sur le web, l'en-tête reste en haut, commence par un lien « Aller au contenu », et le focus passe au `h1` de la nouvelle page après chaque navigation | **Fait** : `web/src/components/Layout.tsx` | **Prévu** |
| `LanguageSelect` | aucune | Liste EN et FR, chacune nommée dans sa propre langue (`English`, `Français`) ; la langue choisie porte une coche ; le choix est enregistré et appliqué aussitôt | **Fait** : `web/src/components/LanguageSelect.tsx` (sur `Select`) | **Prévu** |
| `AccountMenu` | `email`, `logout` | Bouton « Compte » qui ouvre un panneau avec l'adresse e-mail, la langue et le bouton de déconnexion. Échap le ferme et rend le focus au bouton. Une déconnexion qui échoue le ferme, et la page dit pourquoi | **Fait** : `web/src/components/AccountMenu.tsx` | Pas encore de composant partagé |
| `Select` | `label`, `value`, `onChange`, `options` ou `groups`, `placeholder`, `error`, `isRequired`, `canBeEmpty` (ajoute un choix « aucune valeur »), `isInline` (libellé à côté de la liste) | Liste déroulante avec un libellé visible. Les groupes ont un titre, et le choix s'affiche sous la forme `group · option` ; l'option choisie porte une coche | **Fait** : `web/src/components/Select.tsx` (React Aria `Select`) | Dans `@area/ui-native`, pas encore utilisé par l'app |
| `Checkbox` | `children`, `isSelected`, `onChange` | Case à cocher avec son libellé, pour une valeur oui ou non. Cochée : une coche, pas la couleur seule | **Fait** : `web/src/components/Checkbox.tsx` (React Aria `Checkbox`) | Dans `@area/ui-native`, pas encore utilisé par l'app |
| `Switch` | `label`, `children`, `isSelected`, `isPending`, `onChange` | Active ou désactive quelque chose. `label` dit quoi, `children` donne l'état en texte, pour que l'état ne soit jamais porté par la couleur seule. En attente, il ignore les appuis et garde le focus | **Fait** : `web/src/components/Switch.tsx` (React Aria `Switch`) | **Fait** : `Switch` de `@area/ui-native` |
| `ButtonLink` | `to`, `children` | Lien vers l'action principale d'une page, dessiné comme un bouton principal | **Fait** : `web/src/components/ButtonLink.tsx` | **Prévu** |
| `ShowMore` | `list`, `onAdded` | Ajoute la page suivante à une liste, tant qu'il y en a une, et dit pourquoi il n'a pas pu. Le focus passe au premier élément ajouté | **Fait** : `web/src/components/ShowMore.tsx` | Pas de composant partagé : l'écran de liste a son propre bouton |
| `TextField` | `label`, `description`, `error`, `isMultiline` (web seulement pour l'instant), et les props habituelles d'un champ (`type`, `autoComplete`, `value`…) | Libellé visible, aide au-dessus du champ, erreur en dessous. L'aide et l'erreur sont lues avec le champ. Invalide : icône, texte et bordure plus épaisse | **Fait** : `web/src/components/TextField.tsx` (React Aria `TextField`) | **Fait** : `TextField` de `@area/ui-native` (`hint` au lieu de `description` ; l'erreur, sinon l'aide, est son indice d'accessibilité) |
| `Button` | `children`, `variant`, `pendingLabel`, `isPending`, `onPress`, `type` | `primary` (par défaut) ou `secondary`, pour une action moins importante. En attente : affiche `pendingLabel`, ignore les appuis et garde le focus | **Fait** : `web/src/components/Button.tsx` (React Aria `Button`) | **Fait** : `Button` de `@area/ui-native` (`label` au lieu de `children` ; en attente, il montre un indicateur de chargement à côté du libellé et annonce `pendingLabel`) |
| `Alert` | `children` | Erreur portant sur tout un formulaire ou toute une page, avec une icône ; les lecteurs d'écran la lisent quand elle apparaît | **Fait** : `web/src/components/Alert.tsx` | **Fait** : `FormMessage` de `@area/ui-native` (rôle `alert` et région live assertive) |
| `RetryAlert` | `children`, `isRetrying`, `onRetry` | `Alert` sur quelque chose qui n'a pas pu être chargé, suivie d'un bouton pour réessayer | **Fait** : `web/src/components/RetryAlert.tsx` | **Fait** : `LoadError` dans `mobile/src/components/QueryStates.tsx` |

Pour ajouter un composant, ajouter une ligne ici dans la même pull request, avec ses props et les états qu'il montre
(focus, désactivé, erreur, chargement, sélectionné).

## 4. Règles d'accessibilité (WCAG AA)

Les deux clients :

- **Jamais la couleur seule** : un état se montre aussi par un texte, une icône ou une marque (la coche de
  `LanguageSelect`).
- **Focus visible** : le web utilise `--color-accent` comme anneau de 3 px avec `:focus-visible` ; Android garde un
  état de focus visible pour l'accès au clavier et par contacteur.
- **Cibles** : au moins 44 px sur le web, 48 dp sur Android.
- **Libellés** : chaque contrôle a un libellé visible ou un nom accessible (`aria-label` sur le web,
  `accessibilityLabel` sur Android) ; une icône décorative est masquée aux technologies d'assistance.
- **Taille du texte** : web en `rem`, Android suit la taille de police du système ; les mises en page se réorganisent à 200 % de texte.
- **Mouvement** : aucun sur le web aujourd'hui ; sur mobile, les composants de `@area/ui-native` bougent
  (interrupteur, indicateur de chargement, champ en erreur) et s'arrêtent quand le système demande moins de
  mouvement. Toute animation future s'écrit dans
  `@media (prefers-reduced-motion: no-preference)` sur le web et vérifie `AccessibilityInfo.isReduceMotionEnabled()`
  sur Android.

## 5. Traductions

- **Mêmes clés** sur les deux clients, dans `en.json` et `fr.json` (`web/src/i18n/`, `mobile/src/i18n/`).
- Les clés suivent `screen.element.state` : `workflows.title.default`, `layout.language.default`. L'état normal
  est toujours `default` ; la même clé a le même texte sur les deux clients.
- Langue : le choix enregistré, puis la langue de l'appareil ou du navigateur, puis l'**anglais**.
- Aucun texte visible hors des fichiers de traduction. Sur le web, Biome refuse le texte écrit en JSX
  (`web/biome/no-untranslated-text.grit`). La règle doit aussi s'appliquer sur mobile, où `<Text>` est du JSX, mais `biome.json` ne l'applique qu'à `web/src`.

## 6. Changer un token

1. Sur le web, changer la valeur dans `web/src/styles/tokens.css`. Pour le mobile, changer `packages/ui-tokens/src/source.ts`, puis lancer
   `pnpm --filter @area/ui-tokens gen` et `pnpm --filter mobile test`.
2. Lancer `pnpm --filter web test` : le test de contraste échoue si une paire requise passe sous son minimum.
3. Mettre à jour les tableaux de la section 2.
