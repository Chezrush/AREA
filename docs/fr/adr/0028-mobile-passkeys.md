# ADR 0028 : les passkeys dans l'application mobile

- **Statut** : Proposé
- **Date** : 2026-12-29
- **Décideurs** : Chezrush ; le groupe doit encore confirmer
- **Jalon** : Final Product (réalisé dans le code ; pas encore essayé sur un appareil, #513)
- **Remplace** : la partie de [0027](0027-identity-library.md) qui reportait les passkeys mobiles
- **Remplacé par** : -

## Contexte

L'[ADR 0027](0027-identity-library.md) a ajouté les passkeys comme seconde étape et laissait les
origines Android « à régler quand les passkeys mobiles seront faites ». Le client web les avait ;
l'application mobile renvoyait vers le web. Un compte n'ayant qu'une passkey ne pouvait pas utiliser
l'application sans code de secours.

Expo n'a pas d'API de passkey. Une passkey est liée à un domaine : Android (Credential Manager) et iOS
(AuthenticationServices) ne laissent une application utiliser que les passkeys d'un domaine qui la nomme.

## Options

| Module | Pour | Contre, pour ce projet |
|---|---|---|
| A. [`react-native-passkey`](https://github.com/f-23/react-native-passkey) (retenu) | Prend et rend le JSON de WebAuthn, que le serveur parle déjà ; un code par échec ; annulation ; MIT ; publié en décembre 2026 | Module React Native de l'ancien pont, exécuté par la couche de compatibilité ; un seul mainteneur |
| B. [`react-native-passkeys`](https://github.com/peterferguson/react-native-passkeys) | Module Expo, proche de `navigator.credentials` | Version 0.4, erreurs non documentées |
| C. Module à nous dans `mobile/modules/` ([ADR 0023](0023-mobile-platform-capabilities.md)) | Aucune dépendance | Du Kotlin et du Swift sur deux API de sécurité à écrire et maintenir, sans Mac pour tester Swift |

**Décision : A.** La bibliothèque est derrière un seul fichier, `mobile/src/features/auth/passkey.ts` :
en changer ne touche rien d'autre.

## Décisions

- **L'application vérifie elle-même le domaine.** Un navigateur refuse une demande pour un autre domaine
  que celui de la page. Une application n'a pas cette protection, et ici l'utilisateur saisit l'adresse
  du serveur : un serveur hostile pourrait relayer la demande du vrai, et le téléphone l'accepterait,
  l'application étant liée à ce domaine. L'application ne répond donc que si la partie de confiance de la
  demande est **exactement** l'hôte du serveur configuré, joint en `https`.
- **L'origine Android est une configuration.** Une application signe `android:apk-key-hash:<SHA-256 de
  son certificat>`. `identity` la reçoit dans `IDENTITY_WEBAUTHN_ORIGINS` ; `authkit` la compare comme
  une chaîne. Une application iOS envoie `https://<domaine>`, déjà autorisé.
- **Les fichiers d'association viennent de l'environnement.** Le conteneur web écrit au démarrage
  `/.well-known/assetlinks.json` depuis `AREA_ANDROID_CERT_SHA256` et
  `/.well-known/apple-app-site-association` depuis `AREA_APPLE_TEAM_ID`. Aucune empreinte n'est dans le
  dépôt, une seule image sert tous les hôtes, et un hôte sans ces variables répond 404.
- **Les domaines associés iOS sont un réglage de construction** (`AREA_PASSKEY_DOMAINS`, lu par
  `mobile/app.config.js`) : Apple les place dans l'application signée.
- **Les passkeys restent une seconde étape et une réauthentification**, comme sur le web. L'écran de
  sécurité de l'application gère les passkeys, pas l'application d'authentification, comme la page web
  aujourd'hui.

## Conséquences

**Positives**

- La seconde étape et la gestion des passkeys fonctionnent sans quitter l'application.
- Le serveur a peu changé : un type d'origine et deux fichiers statiques.

**Négatives et coûts acceptés**

- **Serveurs auto-hébergés** : les passkeys ne marchent que sur un hôte avec un domaine, `https` et
  l'empreinte de l'APK. Jamais avec une adresse IP ou `localhost`. Sur iOS, seulement les domaines écrits
  à la construction.
- **L'APK de `make apk` est signé avec une clé de débogage publique**, présente dans les modèles d'Expo
  et de React Native. Un hôte qui publie son empreinte laisse toute application signée avec cette clé et
  nommée `com.area.mobile` demander ses passkeys (l'utilisateur doit quand même déverrouiller). Correct
  pour un hôte de test ; la production demande une clé de publication, gardée hors du dépôt (proposition :
  un secret de CI). Changer de clé change l'origine et le fichier d'association, pas les passkeys.
- Expo Go ne peut plus lancer l'application : il faut un build de développement.
- **iOS n'est ni construit ni essayé** : il faut un Mac et un compte Apple Developer payant.

## Voir aussi

- [Configurer un hôte](../mobile/passkeys.md), [second facteur](../second-factor.md).
