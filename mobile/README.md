# Client mobile

Application Android d'AREA, écrite avec **Expo** (React Native, TypeScript) et **Expo Router**. Elle liste les workflows, les active ou les désactive et montre ce qu'ils ont fait. Elle ne construit pas de workflow : le builder est sur le web.

## Prérequis

- Node.js et **pnpm**
- **Java 17** (`JAVA_HOME` défini)
- **SDK Android** avec un émulateur (`ANDROID_HOME` défini, `emulator` et `adb` dans le `PATH`)

## Commandes

Depuis `mobile/` :

| Commande | Effet |
| --- | --- |
| `pnpm install` | Installe les dépendances |
| `emulator -list-avds` | Liste les émulateurs disponibles |
| `emulator -avd <nom> &` | Démarre un émulateur |
| `pnpm android` | Compile l'app, l'installe sur l'émulateur et lance Metro |
| `pnpm start` | Lance seulement Metro, si l'app est déjà installée |
| `npx tsc --noEmit` | Vérifie les types |
| `npx expo-doctor` | Vérifie les dépendances et la configuration Expo |
| `npx expo install <paquet>` | Ajoute un paquet dans une version compatible avec le SDK |

Après l'ajout d'un paquet avec du code natif, relancer `pnpm android` pour recompiler. Le dossier `android/` est généré : on ne le modifie pas et on ne le commite pas. La configuration native passe par `app.json`.

## Organisation

| Chemin | Contenu |
| --- | --- |
| `src/app/` | Les écrans : chaque fichier est une route, `_layout.tsx` définit la navigation |
| `app.json` | Configuration Expo (nom, identifiant Android, schéma `area://`, plugins) |
| `assets/` | Icônes et écran de démarrage |
