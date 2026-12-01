# Choix de la technologie du client mobile : Expo vs React Native vs SwiftUI

> **Projet AREA, jalon Plan : choix des technologies**
> Document de décision pour le client mobile.
> Date : 2026-12-01

> **Décision proposée : Expo (React Native, TypeScript).** Justification en
> [section 8](#8-décision-et-justification), comparatif **sécurité** en [section 7](#7-sécurité-comparée).
> Preuve pratique : [`benchmark/`](benchmark/) (`./compare.sh`, quelques secondes). ADR :
> [`0002`](../adr/0002-technologie-client-mobile.md).

---

## 1. Ce que le client mobile doit faire dans AREA

Le sujet borne nettement le rôle du mobile, et ce périmètre pèse sur le choix :

- **Android obligatoire**, iOS en bonus.
- **Consulter et piloter, pas construire.** Le builder de workflows est **web uniquement**. Le mobile
  liste les workflows, les active ou les désactive, et montre ce qu'ils ont fait.
- **Parcours de compte complet** : inscription, confirmation, connexion locale **et** OIDC depuis le
  téléphone, abonnement aux Services en OAuth 2.0. Si `SEC-AUTH` est retenu, les protections du login
  (*state*, PKCE, liste blanche des redirections) doivent être **démontrées sur le mobile aussi**.
- **Adresse du serveur configurable** par l'utilisateur.
- **WCAG AA** (lecteur d'écran, cibles tactiles, taille de police système) et **deux langues au
  moins**, de l'inscription à la création d'un AREA.
- **Catalogue jamais codé en dur** : les écrans se construisent à partir de l'endpoint de découverte
  (`about.json`) et du contrat **OpenAPI**.
- **APK installable produit par la stack Docker Compose** : le build Android doit tourner dans un
  conteneur, sans service cloud obligatoire.

Le mobile d'AREA est donc une **application de formulaires, de listes et d'appels HTTP**, sans rendu
graphique intensif, ni calcul local, ni accès matériel poussé. Ce qui compte n'est pas la performance
brute, mais la **vitesse de livraison d'écrans accessibles et traduits**, la **cohérence avec le
contrat d'API** et la **reproductibilité du build**.

## 2. Candidats

| | **Expo** | **React Native** | **SwiftUI** |
|---|---|---|---|
| Plateformes | Android + iOS | Android + iOS | **iOS / Apple uniquement** |
| Langage | TypeScript | TypeScript | Swift |
| Moteur | React Native 0.88 | React Native 0.88 | Toolkit natif Apple |
| Projet natif | **Généré** depuis `app.json` (`expo prebuild`) | `android/` et `ios/` **versionnés et maintenus à la main** | Projet Xcode |
| Modules natifs | SDK Expo : modules versionnés et testés ensemble | Bibliothèques communautaires choisies et accordées une à une | Frameworks Apple |
| Montée de version | Changer de SDK, régénérer le natif | Reporter à la main le diff du template (Upgrade Helper) dans `android/` et `ios/` | Suivre Xcode |
| Accessibilité | Propriétés `accessibility*` → vues natives (TalkBack, VoiceOver) | Identique | Native (VoiceOver) |
| i18n | `expo-localization` + tables / i18next | `react-native-localize` + tables / i18next | Catalogues de chaînes Xcode |
| Client OpenAPI | `openapi-typescript`, Orval… : **types partageables avec un web TypeScript** | Identique | `swift-openapi-generator` |
| Login OIDC/OAuth | `expo-auth-session` + `expo-web-browser` (onglet système, PKCE) | `react-native-app-auth` (AppAuth) | `ASWebAuthenticationSession` |
| Boucle de dev | Fast Refresh, **Expo Go** sur le téléphone sans compiler | Fast Refresh, compilation native requise | Previews Xcode, Mac requis |
| Build dans Docker | Oui (`expo prebuild` + Gradle, image Android standard) | Oui (Gradle) | **Non** : Xcode n'existe que sur macOS |
| Outillage cloud | EAS Build, EAS Update, **Expo Simulators** (§ 2.1), tous optionnels | Aucun intégré | Xcode Cloud |

**SwiftUI est éliminé d'office** par deux contraintes bloquantes du sujet : il ne produit pas
d'application Android, et sa chaîne de build ne tourne pas dans Docker. Nous le gardons dans la
comparaison comme **référence native** : il montre ce que coûte, en taille et en code, l'abstraction
multiplateforme, et ce que serait l'app iOS si l'équipe faisait le bonus.

Écartés sans prototype, pour ce projet : **Kotlin/Jetpack Compose** (référence native Android, mais un
seul OS et un langage qui ne sert nulle part ailleurs dans le projet), **Flutter** (moteur qui dessine
ses propres widgets et passe l'accessibilité par une couche d'émulation, langage Dart isolé),
**Ionic/Capacitor** (le client web dans une WebView n'apporte rien de plus que le web).

### 2.1 Expo Simulators : des téléphones émulés dans le cloud

Expo a lancé le 12 novembre 2026 **Expo Simulators** (aussi appelé EAS Simulator). Le service démarre
un **émulateur Android** ou un **simulateur iOS** sur l'infrastructure d'Expo, qu'on pilote depuis la
CLI (`npx eas-cli@latest simulator --platform android`), une API REST, un agent de code, ou
directement dans un **onglet de navigateur** qui diffuse l'écran de l'émulateur. Une session installe
un build EAS (`--build-id`), une archive téléchargeable (`--application-archive-url`) ou ouvre le
projet dans Expo Go, et se lance depuis n'importe quelle CI, GitHub Actions compris, avec Maestro ou
Appium pour les tests de bout en bout.

Ce que cela apporterait à AREA :

- **Démo et soutenance** : le sujet demande un plan de secours pour les démonstrations qui dépendent
  de tiers. Un lien vers une session navigateur montre l'app sans téléphone ni émulateur local, et la
  session peut être enregistrée.
- **Relecture des PR mobiles** : un relecteur web ou serveur ouvre l'app dans son navigateur au lieu
  d'installer le SDK Android, ce qui rend la relecture croisée réaliste dans une équipe de trois.
- **Tests de bout en bout en CI** sur un vrai émulateur, sans en faire tourner un dans GitHub Actions.
- **iOS sans Mac** pour la quête annexe : un membre sans Mac pourrait tester la version iOS.

## 3. État des technos

- **React Native** tourne sur sa **nouvelle architecture** (JSI, rendu Fabric, TurboModules), qui
  supprime l'ancien pont asynchrone entre JS et natif, et utilise **Hermes**, un moteur JS dont le code
  est compilé en *bytecode* au build. La documentation React Native recommande de démarrer un projet
  **avec un framework**, Expo en tête ; React Native reste possible mais demande de maintenir
  soi-même les projets natifs.
- **Expo** génère les projets natifs à partir de la configuration (*Continuous Native Generation*) :
  les modifications natives passent par des *config plugins* versionnés au lieu d'éditions à la main
  dans `android/` et `ios/`.
- **SwiftUI** est le framework d'interface déclaratif d'Apple, recommandé pour toute nouvelle app sur
  ses plateformes. Il ne cible que l'écosystème Apple.

Ces affirmations décrivent des architectures documentées ; les **chiffres** de ce document viennent
uniquement de notre propre mesure (section 6).

## 4. Critères et pondération

| Critère | Poids | Pourquoi pour AREA |
|---|---|---|
| Couvre Android, build dans Docker | **Éliminatoire** | Exigé par le sujet |
| Productivité sur des écrans formulaire/liste, boucle de dev | Fort | Un membre porte le mobile seul |
| Maintenance du projet natif sur la durée du projet | Fort | Montées de version, plugins OAuth, i18n, sans expert Android/iOS dans l'équipe |
| Cohérence avec le contrat OpenAPI et le client web | Fort | Clients et serveur développés en parallèle |
| Accessibilité et i18n | Fort | Exigées sur tout le parcours principal, auditées |
| Sécurité (chaîne d'appro, login OAuth mobile) | Fort | Exigée comme critère par le sujet |
| Démonstration et relecture | Moyen | Démo en direct, relecture croisée des PR |
| Taille d'app, démarrage | Faible | Application de pilotage, pas de contrainte de diffusion |
| iOS | Bonus | Quête annexe du sujet |

démarrage ne sont pas revendiqués ici ; ils pourront être mesurés au jalon MVP sur l'app réelle.
 
## 5. Décision et justification

> ### Technologie mobile proposée : **Expo** (React Native, TypeScript)

1. **Couvre l'exigence Android**, avec iOS en bonus sans second code. SwiftUI est éliminé sur ce
   seul critère.
2. **Moins de natif à maintenir que React Native** : même moteur, même code d'écran, mais 0 fichier
   natif versionné contre 36. Pour une équipe sans spécialiste Android ou iOS, c'est le critère qui
   pèse le plus sur la durée du projet (montées de version, intégration OAuth, i18n).
3. **Les briques dont AREA a besoin sont dans le SDK** et versionnées ensemble : login OAuth/OIDC
   (`expo-auth-session`), stockage sécurisé des jetons (`expo-secure-store`), langue du système
   (`expo-localization`).
4. **TypeScript** : les types générés depuis le contrat OpenAPI pourront être partagés avec le client
   web si celui-ci est aussi en TypeScript (à confirmer par l'ADR du client web).
5. **Boucle de dev et démonstration** : Expo Go pour essayer sur un téléphone sans compiler, et
   **Expo Simulators** (§ 2.1) pour montrer l'app dans un navigateur, faire relire une PR mobile ou
   garder une démo de secours. C'est un service payant, donc un confort et pas une dépendance : l'APK
   reste produit localement par Docker Compose.

**Compromis acceptés**

- Dépendance au rythme des versions d'Expo (un SDK par version de React Native) ; on fige la version
  du SDK pour toute la durée du projet sauf faille de sécurité.
- Chaîne d'approvisionnement npm : scan de dépendances en CI sur le lockfile mobile.
- Les services cloud d'Expo (EAS, Simulators) restent optionnels : rien dans la chaîne de livraison
  n'en dépend.

## 6. Références

- Expo, *Introducing Expo Simulators: cloud simulators built for agents* (12 nov. 2026) :
  https://expo.dev/blog/introducing-expo-simulators-cloud-simulators-built-for-agents
- Documentation Expo Simulators : https://docs.expo.dev/eas/simulators/introduction/ et
  https://docs.expo.dev/eas/simulators/how-it-works/devices-compared/
- Expo, *Continuous Native Generation* et `prebuild` : https://docs.expo.dev/workflow/continuous-native-generation/
- React Native, nouvelle architecture : https://reactnative.dev/architecture/landing-page
- React Native, démarrer avec ou sans framework : https://reactnative.dev/docs/environment-setup
- React Native Upgrade Helper : https://react-native-community.github.io/upgrade-helper/
- SwiftUI : https://developer.apple.com/swiftui/
- **Nos PoC et le script de comparaison** : [`benchmark/`](benchmark/)
