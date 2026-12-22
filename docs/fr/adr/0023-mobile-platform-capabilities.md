> **Traduction** de [`docs/en/adr/0023-mobile-platform-capabilities.md`](../../en/adr/0023-mobile-platform-capabilities.md). En cas d'écart, la version anglaise fait foi.

# ADR 0023 : Client mobile : alternatives écartées, widgets et surfaces en direct

- **Statut** : Proposé
- **Date** : 2026-12-21
- **Décideurs** : le groupe
- **Jalon** : Final Product
- **Remplace** : -
- **Remplacé par** : -

Il complète l'[ADR 0002](0002-technologie-client-mobile.md) (Expo) sans le remplacer : Expo reste.

## Contexte

L'[ADR 0002](0002-technologie-client-mobile.md) et [`choix-techno-mobile.md`](../mobile/choix-techno-mobile.md)
ont comparé trois piles avec la même preuve de concept ([`benchmark/`](../../en/mobile/benchmark/), `results.txt`) :
Expo, React Native sans Expo et SwiftUI. Kotlin avec Jetpack Compose, Flutter et Ionic/Capacitor ont été
écartés **sans prototype**, sur des raisons énoncées seulement. Kotlin Multiplatform n'est mentionné nulle part.

La passation du design ajoute des surfaces hors de l'app : des widgets d'écran d'accueil iOS et Android
(interrupteur, dernières exécutions, résumé du jour, service à reconnecter), des Live Activities iOS et des
Live Updates Android qui suivent un run en cours (`design/apps/README.md`, sections 11 à 14). Sa règle produit
([`passation/README.md`](../../../design/design-system/passation/README.md)) : le mobile suit et pilote,
le web construit ; pas de builder ni d'approbation de revue sur mobile, widgets et activités en direct compris.

Ce que contient le dépôt aujourd'hui :

- Le contrat de code § 12 ([`CODE_CONTRACT.md`](../CODE_CONTRACT.md)) cite `expo-notifications` et
  `expo-widgets`, et n'autorise le code natif que dans `mobile/modules/<name>` (Expo Modules API, Kotlin et
  Swift), avec une justification dans la pull request. [`mobile/CONVENTIONS.md`](../../../mobile/CONVENTIONS.md)
  dit « Android first; iOS-specific extras (widgets, Live Activities, App Intents) only after the MVP ».
- [`mobile/package.json`](../../../mobile/package.json) ne dépend ni de `expo-notifications` ni de
  `expo-widgets`, et `mobile/modules/` n'existe pas. Le lockfile ne cite `expo-widgets` que comme dépendance
  pair optionnelle de `babel-preset-expo` 58.0.30, dont `widgets-plugin.js` transforme en chaînes les fonctions
  marquées par une directive `'widget'`. Les plateformes couvertes par `expo-widgets`, et sa capacité à
  dessiner une Live Activity ou une Live Update Android, sont **à vérifier** : le paquet n'est pas installé.
- [`openapi.yaml`](../../../server/api/openapi.yaml) donne ce qu'un widget peut lire : `listRuns`, `getRun`
  (`status` du run parmi `queued`, `running`, `retrying`, `suspended`, `succeeded`, `failed`, `rejected`,
  `expired`), `listWorkflows`, `setWorkflowEnabled` et le `status` d'une connexion (`connected`,
  `needs_reauth`). Le serveur n'a **aucun** enregistrement de jeton push, aucun envoi de notification et aucun
  flux d'événements.
- L'APK est construit dans Docker par `mobile-builder` ([`mobile/Dockerfile`](../../../mobile/Dockerfile)) :
  `expo prebuild --platform android`, puis Gradle. Rien ne construit iOS, qui exige Xcode sur macOS.

## Pourquoi cette décision mérite un ADR

Un widget ou une surface en direct est du code natif sur chaque plateforme, hors de l'arbre React Native. Il
change le build, le contrat du serveur (push) et l'audit d'accessibilité, et rouvre la question de la pile :
si la plupart des nouveaux écrans étaient natifs, Expo perdrait son argument principal.

## Options considérées

**Pile (écartées pour ce projet, Expo reste)**

| Option | Preuve | Pourquoi pas ici |
|---|---|---|
| Flutter | Rien de mesuré ; une ligne dans `choix-techno-mobile.md` | Dart ne sert nulle part ailleurs, donc aucun type partagé avec le client web ([ADR 0005](0005-client-web.md)) par `packages/api-client` ; le comparatif note qu'il dessine ses propres widgets et passe l'accessibilité par une couche d'émulation |
| Kotlin Multiplatform | Aucune, jamais mentionné | Kotlin ne sert nulle part ailleurs dans le dépôt ; un nouveau langage et une nouvelle chaîne d'outils pour un seul responsable mobile sans spécialiste natif ; types de l'API générés une seconde fois depuis OpenAPI |
| Apps natives Swift et Kotlin | SwiftUI mesuré (92 lignes, pas d'Android, pas de build Docker) ; Kotlin écarté sans mesure | Deux apps, deux catalogues i18n et deux audits pour un membre ; l'app iOS ne se construit pas dans Docker |

Ces rejets reposent sur des raisons énoncées, pas sur une mesure, sauf SwiftUI. Les mesurer voudrait dire
refaire le même écran que le benchmark et ajouter un widget, puis comparer les lignes, les fichiers natifs à
maintenir, le build Docker et le résultat TalkBack.

**Widgets et surfaces en direct**

| Option | Pour | Contre |
|---|---|---|
| A. Bibliothèque d'abord (`expo-widgets`, `expo-notifications`), module natif dans `mobile/modules/<name>` là où elle ne suffit pas | Reste dans Expo et dans le contrat de code ; code natif limité et relu | Couverture des plateformes non vérifiée ; Swift et Kotlin à apprendre pour les parties non couvertes |
| B. Modules natifs Kotlin et Swift pour chaque surface | Accès complet à chaque plateforme | Le plus de code, aucun composant partagé, deux relectures par changement |
| C. Ni widgets ni surfaces en direct | Rien à construire ni à auditer | Les surfaces du design disparaissent ; il faut ouvrir l'app pour suivre un run |

## Décision

1. Expo reste la pile mobile (ADR 0002). Flutter, Kotlin Multiplatform et les apps natives sont écartés.
2. Le client mobile reçoit des widgets d'écran d'accueil, des Live Activities iOS et des Live Updates Android,
   par l'option A.
3. Chaque surface suit la règle de la passation : elle montre et bascule, elle ne construit jamais de workflow
   et n'approuve jamais de revue. Un run `suspended` ouvre l'app, qui renvoie l'utilisateur vers le web.
4. Aucun secret sur l'écran d'accueil ni sur l'écran verrouillé : ni jeton, ni e-mail, ni contenu d'étape ; un
   widget montre des noms, des statuts et des heures, et le jeton de session reste dans `expo-secure-store`.
5. Cet ADR passe à Accepté quand un spike par plateforme montre : un widget construit et qui tourne, une
   surface en direct mise à jour pendant un run, la partie Android construite par `mobile-builder`, et
   TalkBack et VoiceOver qui la lisent.

## Conséquences

**Positives** : les surfaces du design ont un chemin défini ; le code natif reste confiné à `mobile/modules/` ;
la question de la pile a une réponse écrite pour la soutenance.

**Négatives et coûts acceptés**

- Le serveur doit ajouter l'enregistrement des jetons push et l'envoi de notifications, décrits dans OpenAPI
  dans la même pull request. Sans push, une surface en direct ne se met à jour que pendant que l'app tourne ;
  la fréquence est à mesurer.
- Les widgets et Live Activities iOS ne peuvent pas venir du build Docker : ils exigent un Mac, ce qui rend
  seulement le bonus iOS plus difficile. Que Gradle dans `mobile-builder` compile sans changement un module de
  widget Android n'est pas vérifié.
- Les modules natifs exigent un development build au lieu d'Expo Go (`mobile/CONVENTIONS.md`).
- WCAG AA s'étend à chaque widget : libellés accessibles, contraste, taille de police du système.

**Suite** : installer et lire `expo-widgets` et `expo-notifications` pour le SDK 58 ; faire les deux spikes ;
écrire les endpoints push ; mettre à jour `mobile/CONVENTIONS.md`, qui reporte encore ces surfaces.

## ADR liés

- [ADR 0002](0002-technologie-client-mobile.md) : technologie du client mobile, Expo (complété ici).
- [ADR 0005](0005-client-web.md) : client web, React + Vite, dont le mobile partage les types TypeScript.
