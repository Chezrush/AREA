> **Traduction** de [`adr/0002-technologie-client-mobile.md`](../../en/adr/0002-technologie-client-mobile.md). En cas d'écart, la version anglaise fait foi.

# ADR 0002 — Technologie du client mobile : Expo (React Native)

- **Statut** : Accepté
- **Date** : 2026-12-01
- **Décideurs** : gigabyteZ390, Chezrush, R0GW1N
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : —

## Contexte

AREA a besoin d'un **client mobile Android** (iOS en bonus) qui consulte et pilote les workflows :
liste, activation/désactivation, historique d'exécutions. Il ne les construit pas, car le builder est
web uniquement. Contraintes :

- parcours de compte complet sur mobile, dont la connexion **OIDC** et l'abonnement aux Services en
  **OAuth 2.0** ;
- adresse du serveur configurable, catalogue lu depuis `about.json`, appels conformes au contrat
  **OpenAPI** ;
- **WCAG AA** et deux langues sur tout le parcours principal ;
- **APK installable produit par Docker Compose**, sans service cloud obligatoire ;
- un seul membre porte le mobile, et l'équipe n'a pas de spécialiste Android ou iOS.

## Options considérées

Comparaison détaillée et PoC identiques dans [`docs/fr/mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md).

| Option | Pour | Contre (pour *ce* projet) |
|---|---|---|
| **Expo** | Android + iOS ; projet natif **généré** (0 fichier natif à maintenir dans le PoC) ; SDK qui couvre OAuth, stockage sécurisé et langue ; TypeScript ; Expo Go et Expo Simulators pour tester et démontrer | Dépendance au rythme des SDK Expo ; chaîne npm ; services cloud payants (optionnels) |
| **React Native** | Même moteur et même code d'écran qu'Expo, sans dépendre d'Expo | `android/` et `ios/` versionnés (37 fichiers dans le PoC) à maintenir et modifier à la main à chaque intégration et montée de version |
| **SwiftUI** | Référence native Apple, écran le plus court (92 lignes), aucune dépendance | **Ne produit pas d'app Android** et ne se construit pas dans Docker : éliminatoire |

## Décision

Le client mobile est écrit avec **Expo** (React Native, TypeScript).

1. Il couvre Android, exigé, et iOS en bonus avec le même code.
2. À code d'écran identique, il supprime la maintenance du projet natif par rapport à React Native
   nu, ce qui compte le plus pour une équipe sans spécialiste mobile.
3. Le SDK fournit les briques dont AREA a besoin (`expo-auth-session`, `expo-secure-store`,
   `expo-localization`), versionnées ensemble.
4. Expo Go et **Expo Simulators** (émulateurs dans le cloud, visibles dans un navigateur) facilitent
   les tests, la relecture des PR mobiles et la démonstration de secours.

## Conséquences

**Positives**

- Un seul langage pour le mobile, et potentiellement le même que le client web (types OpenAPI
  partagés), selon l'ADR du client web.
- Les intégrations natives passent par la configuration (`app.json`, *config plugins*), relisibles en
  PR.

**Négatives / compromis assumés**

- Version du SDK Expo figée pour la durée du projet, sauf correctif de sécurité.
- Chaîne d'approvisionnement npm : scan des dépendances en CI sur le lockfile mobile. La vulnérabilité
  modérée connue aujourd'hui (`minimatch`, via un outil de build) est documentée dans le comparatif.
- EAS et Expo Simulators sont payants : ils restent un confort. Le build de l'APK se fait localement
  dans Docker (`expo prebuild` + Gradle).

**Suivi**

- Au MVP, mesurer sur l'app réelle la taille de l'APK et le temps de démarrage, et vérifier le
  build dans Docker Compose.
- Si une preuve invalide ce choix, un nouvel ADR remplace celui-ci en documentant la raison et le coût.

## Preuves (reproductibles)

- Comparatif : [`docs/fr/mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md)
- PoC des trois stacks et comparaison : [`docs/en/mobile/benchmark/`](../mobile/benchmark/)
  (`cd docs/en/mobile/benchmark && ./compare.sh`)
