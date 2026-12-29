# Les passkeys dans l'application mobile

Ce que fait l'application, comment configurer un hôte, et ce qui n'a pas été vérifié
([ADR 0028](../adr/0028-mobile-passkeys.md), #513).

## Ce que fait l'application

- **Seconde étape** : **Utiliser ma passkey** après le mot de passe.
- **Réglages > Sécurité** : lister, ajouter, renommer et supprimer des passkeys ; un changement qui
  demande une preuve d'identité récente demande le mot de passe ou une passkey ; les codes de secours d'un
  premier facteur sont affichés une fois.
- Téléphone sans passkeys (avant Android 9 ou iOS 15), serveur non joint en `https` avec un nom de
  domaine, ou serveur sans les routes de passkey : un message le dit. Les codes restent utilisables.

## Ce qu'il faut

| Besoin | Raison |
| --- | --- |
| Un build de développement ou l'APK | Le module contient du code natif : **Expo Go ne peut pas le lancer** |
| Un hôte avec un domaine et `https` | Une passkey appartient à un domaine ; une adresse IP ou `localhost` ne marche jamais |
| Que cet hôte nomme l'application | Android et iOS lisent les fichiers d'association ci-dessous |
| Android : un service qui garde les passkeys (comme Google Password Manager) et un verrouillage d'écran | Credential Manager le sollicite |
| iOS : un compte Apple Developer payant et un Mac | Les domaines associés sont signés dans l'application |

L'adresse du serveur se choisit dans l'application, donc **tous les serveurs ne marchent pas** : chacun
doit publier le certificat de l'application utilisée avec lui, et sur iOS son domaine doit avoir été écrit
à la construction.

## Configurer un hôte pour Android

1. **Lire l'empreinte du certificat qui a signé l'APK** (`apksigner` est dans les `build-tools` du SDK
   Android) :

   ```sh
   apksigner verify --print-certs area.apk
   # Signer #1 certificate SHA-256 digest: <64 caractères hexadécimaux>
   ```

   L'APK de `make apk` est signé avec la clé de débogage publique du modèle Expo (mesurée le 2026-12-29 :
   `FA:C6:17:45:DC:09:03:78:6F:B9:ED:E6:2A:96:2B:39:9F:73:48:F0:BB:6F:89:9B:83:32:66:75:91:03:3B:9C`, la
   même à chaque construction) : à réserver à un hôte de test. Pour la production, créer une clé avec `keytool -genkeypair`, la garder hors du dépôt, re-signer
   avec `apksigner sign --ks <keystore> --out area-release.apk area.apk`, et utiliser cette empreinte.
2. **Calculer l'origine de l'application** à partir de la même empreinte :

   ```sh
   FINGERPRINT=<l'empreinte>
   echo "android:apk-key-hash:$(printf %s "$FINGERPRINT" | tr -d ':' | xxd -r -p | base64 | tr '+/' '-_' | tr -d '=')"
   ```
3. **Mettre les deux dans le `.env` de l'hôte** (`/opt/area/<environnement>/.env`, à côté de `AREA_HOST`) :

   ```sh
   AREA_ANDROID_CERT_SHA256=<l'empreinte>
   AREA_ANDROID_ORIGIN=android:apk-key-hash:<le hachage>
   ```

   Plusieurs certificats : séparer les empreintes par des virgules, les origines aussi.
4. **Redéployer** pour que `web` et `identity` redémarrent. `identity` refuse de démarrer avec une origine
   mal formée ; `web` journalise une empreinte mal formée et ne sert pas de fichier.
5. **Vérifier** :

   ```sh
   curl -i https://<hôte>/.well-known/assetlinks.json   # 200, Content-Type: application/json, sans redirection
   curl "https://digitalassetlinks.googleapis.com/v1/statements:list?source.web.site=https://<hôte>&relation=delegate_permission/common.get_login_creds"
   ```

   Android met le fichier en cache : réinstaller l'application après un changement.

La pile de développement (`make dev`) transmet `AREA_ANDROID_CERT_SHA256` à `web` et
`IDENTITY_WEBAUTHN_ORIGINS` à `identity`, mais un téléphone a besoin d'un domaine `https` public : un
tunnel à nom fixe, mis dans `IDENTITY_WEBAUTHN_RP_ID`, avec `https://<nom>` et l'origine de l'application
dans `IDENTITY_WEBAUTHN_ORIGINS`.

## Configurer iOS

1. Mettre `AREA_APPLE_TEAM_ID` (10 caractères, du compte Apple Developer) dans le `.env` de l'hôte et
   déployer : l'hôte sert `/.well-known/apple-app-site-association` pour `com.area.mobile`.
2. Construire l'application avec les domaines qu'elle peut utiliser, sur un Mac ou avec EAS :

   ```sh
   AREA_PASSKEY_DOMAINS=area.example,staging.area.example npx expo prebuild --platform ios
   ```

   Avec EAS, définir la variable dans l'environnement de build. L'identifiant `com.area.mobile` a besoin de
   la capacité Associated Domains.

Apple lit le fichier à travers son propre cache, ce qui peut prendre un jour.

## Vérifié et non vérifié

| Vérifié | Comment |
| --- | --- |
| Logique de l'application, module remplacé par un double | `pnpm --filter mobile test` |
| Origine Android acceptée, autre certificat refusé | `make -C authkit test` |
| Fichiers d'association écrits, valeurs mal formées refusées | `bash web/nginx/app-links.test.sh` |
| L'APK Android de publication se construit avec le module | `docker build -f mobile/Dockerfile .` |

**Non vérifié** : aucune passkey n'a été créée ni utilisée sur un téléphone ou un émulateur, contre
staging ou ailleurs ; iOS n'a jamais été construit ; TalkBack et VoiceOver n'ont pas été essayés. Le
« go » du ticket #513 reste à décider après un essai sur un vrai téléphone Android.
