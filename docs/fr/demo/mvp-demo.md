> **Traduction** de [`demo/mvp-demo.md`](../../en/demo/mvp-demo.md). En cas d'écart, la version anglaise fait foi.

# Démo du MVP : une issue GitHub, une condition, deux réactions

Un workflow, exécuté de bout en bout sans aucun client ouvert :

```text
GitHub: new issue
  └─ condition: the title contains "bug"
       ├─ true  → Discord: message with @here → GitHub: comment on the issue
       └─ false → Discord: plain message
```

## Avant la démo

1. Installer la pile comme dans le [README](../../../README.md#installation-and-running), avec un
   `server/cmd/connector/.env` et un `server/cmd/engine/.env` copiés depuis leur `.env.example`.
2. Créer les applications OAuth de [GitHub](../providers/github.md) et de
   [Discord](../providers/discord.md), mettre leurs client ids et secrets dans
   `server/cmd/connector/.env`, et enregistrer l'URI de redirection
   `http://127.0.0.1:8080/api/v1/oauth/callback` sur les deux.
3. Dans le même fichier, mettre `CONNECTOR_OAUTH_REDIRECT_URL` à cette URI.
4. Dans `server/cmd/engine/.env`, mettre `ENGINE_POLL_INTERVAL=15s` (la valeur par défaut est d'une minute).
5. Avoir un dépôt GitHub **public** réservé aux tests : la connexion ne peut pas lire un dépôt privé.
6. Démarrer la pile : `docker compose up --build`.

## Préparer le compte

Utiliser <http://127.0.0.1:8080> du début à la fin, pas `localhost` : le cookie de session appartient à une seule adresse.

1. S'inscrire sur `/register`, ouvrir le message dans Mailpit (<http://localhost:8025>), confirmer avec le mot de passe, se connecter.
2. Sur `/services`, connecter GitHub et accepter, puis connecter Discord et choisir le salon qui reçoit
   les messages.

## Créer le workflow

Ouvrir `/workflows/new` et remplir les étapes ci-dessous, avec votre propre dépôt à la place de
`OWNER/REPOSITORY`. Supprimer d'abord « Réaction 1 » : toutes les réactions de ce workflow sont dans une
branche. Sous un champ texte, « Insérer une donnée » écrit les références `{{ … }}` pour vous.

| Étape | Quoi choisir | Champs |
| --- | --- | --- |
| Nom du workflow | | `Demo MVP` |
| Déclencheur | GitHub : Une issue est ouverte dans un dépôt | Dépôt : `OWNER/REPOSITORY` |
| Condition (« Ajouter une condition ») | Déclencheur · title, contient | Valeur à comparer : `bug` |
| Si oui : réaction 1 | Discord : Envoyer un message dans le salon connecté | Message : `Bug: {{ trigger.title }} {{ trigger.url }}`, et cocher « Notifier @here » |
| Si oui : réaction 2 | GitHub : Commenter une issue | Dépôt : `{{ trigger.repository }}`, numéro de l'issue : `{{ trigger.issue_number }}`, commentaire : `Bug received, the team is notified.` |
| Si non : réaction 1 | Discord : Envoyer un message dans le salon connecté | Message : `New issue: {{ trigger.title }} {{ trigger.url }}` |

Appuyer sur « Enregistrer » : la liste des workflows s'ouvre et indique que le workflow est enregistré et activé.

## L'exécuter

Attendre 30 secondes : le premier poll ne fait qu'enregistrer les issues qui existent déjà. Puis ouvrir deux issues.

| Titre de l'issue | Attendu en moins de 30 secondes |
| --- | --- |
| `bug: the demo` | un message Discord avec `@here`, puis le commentaire sur l'issue |
| `question` | un message Discord simple, pas de commentaire |

Sur `/workflows`, ouvrir « Historique » à côté du workflow. La page se met à jour toute seule : chaque issue
ajoute un run, qui s'ouvre sur ses étapes et sur la branche que la condition a prise.

## Si rien ne se passe

`docker compose logs connector engine-worker --since 2m`. Un avertissement `poll refused` signifie que
GitHub ne laisse pas la connexion lire le dépôt : il est privé ou mal orthographié.
