# E-mails (`@area/ui-email`)

Les e-mails d'AREA suivent un seul gabarit, tiré des maquettes de `design/emails/`. Le paquet
`packages/ui-email` contient ce gabarit, les 35 e-mails et leur rendu. **Le serveur ne l'utilise pas
encore** (voir [le README du paquet](../../../packages/ui-email/README.md#the-go-server), en anglais).

Pour voir les e-mails dans le navigateur : `pnpm --filter @area/ui-email preview` (`preview fr` pour le français), puis <http://localhost:3000>. L’outil envoie chaque e-mail ouvert à react.email pour un contrôle anti-spam : données d’exemple uniquement.

## Anatomie

| Partie | Composant | Règle |
|---|---|---|
| En-tête, pied, carte de 600 px | `MailLayout` | la couleur de la goutte reprend le type de l'e-mail, que le titre dit en mots |
| Logo et goutte | `MailLogo`, `MailDrop` | le logo est une image hébergée, la goutte un SVG en ligne ; `MailLayout` les place |
| Mots d'un dessin | `MailWord` | visibles seulement quand le dessin est retiré ; les lecteurs d'écran les lisent toujours |
| Titre | `MailTitle` | un par e-mail |
| Phrase d'ouverture | `MailText lead` | ce qui s'est passé, avant tout bouton |
| Encadré | `MailDataBox` | les faits que la personne va vérifier |
| Bouton | `MailButton` | `primary`, `alert` ou `ghost` ; pleine largeur sur téléphone |
| Lien en clair | `MailFallbackLink` | quand le bouton ne marche pas |
| Conseil | `MailNote` | sous un filet, à la fin |
| Code, liste, chiffres, citation | `MailCode`, `MailList`, `MailStats`, `MailQuote` | |

Tons : `alert` (sécurité), `action` (quelque chose à faire), `info`, `done` (c'est fait).

## Les e-mails

| Groupe | Fichiers de `src/emails/` | Pied |
|---|---|---|
| Compte | `welcome`, `email-change-confirm`, `email-change-warning`, `identity-linked`, `export-ready`, `account-disabled`, `account-reactivated`, `deletion-scheduled`, `account-deleted` | sécurité |
| Sécurité | `login-code`, `password-reset`, `password-changed`, `new-sign-in`, `sign-in-blocked`, `two-step-enabled`, `two-step-disabled` | sécurité |
| AREA | `service-reconnect`, `run-failed`, `automation-paused`, `review-request` | lien des réglages |
| Résumé | `weekly-summary` | liens de désabonnement et des réglages |
| Équipes | `team-invitation`, `invitation-accepted`, `role-changed`, `removed-from-team`, `ownership-offer`, `team-deleted` | équipe |
| Accès Support | `support-access-opened`, `support-access-closed` | sécurité |
| Back-office | `backoffice-invitation`, `backoffice-approval` | interne |
| Plateforme et bêta | `maintenance`, `incident-resolved`, `beta-invitation`, `beta-version` | lien de statut ou de sortie |

## Ajouter un e-mail

1. Ajouter ses textes à `src/locales/en.ts` et `fr.ts` ; les types refusent une clé française
   manquante. `{name}` est une valeur, `**texte**` du gras, `[texte]` un lien.
2. Créer `src/emails/<nom>.tsx` avec `defineMail` : propriétés typées, exemples dans les deux langues
   et un corps composé des blocs ci-dessus.
3. L'exporter depuis `src/index.ts` et l'ajouter à `templates` : les tests communs le couvrent alors.

## Règles pour l'appelant

- `run-failed`, `automation-paused`, `review-request` et `beta-version` acceptent `highlight`, une
  phrase pour l'aperçu de la boîte de réception qui remplace la phrase générale.
- Les dates, heures et lieux sont passés **déjà écrits** dans la langue et le fuseau du compte. Le
  paquet ne met en forme que les nombres, les listes et les chiffres.
- Chaque lien vient des propriétés et doit être une adresse absolue `http`, `https` ou `mailto`.
- Jamais de mot de passe, de jeton ni de lien qui connecte sans mot de passe dans un e-mail.
- Le serveur doit refuser les adresses (URL) dans les noms de personnes, d'équipes et d'AREA, ainsi
  que les noms très longs, avant de les passer ici : les messageries transforment une adresse en
  lien. Le paquet se limite à couper l'objet à 200 caractères et à en retirer les caractères de
  contrôle et bidirectionnels.
- Le résultat nomme un expéditeur (`hello`, `support`, `summary`, `beta`, `backoffice`) : le serveur
  le relie à une boîte.

## Ce que le code garantit

Vérifié par `pnpm --filter @area/ui-email check` : chaque e-mail se rend dans les deux langues avec
son texte brut, ne charge rien depuis le réseau hormis les deux images du logo, échappe les données des utilisateurs,
garde les retours à la ligne hors de l'objet et reste sous les 102 ko où Gmail coupe un message.

## Limites dans les clients de messagerie

- Le logo est un PNG chargé depuis `<assetsUrl>/brand/`, que le client web sert : `assetsUrl` est obligatoire. Quand les images sont bloquées, son texte de remplacement affiche « AREA ». Les clients qui imposent leur propre thème sombre, comme les applications Gmail, peuvent laisser le logo foncé sur une carte assombrie : limite connue. Les icônes et le reflet de la goutte sont des SVG en ligne.

  | Client | Icônes et goutte |
  |---|---|
  | Apple Mail (macOS, iOS) et les autres qui dessinent le SVG | icônes et reflet |
  | Gmail, Outlook (Windows, web), Yahoo et les autres qui retirent le SVG | goutte colorée, sans icône ; les icônes d'état deviennent des mots (« Échec : … ») |
  | Un client qui garde le SVG mais retire la feuille de style | icônes et, pour un état, le mot aussi |

  Ce tableau reprend ce que chaque client annonce prendre en charge ; seul Chromium a été essayé, en
  retirant à la main le SVG et la feuille de style.
- La police d'affiche n'est chargée que si `posterFontUrl` est fourni, et seulement dans les clients
  qui acceptent les polices web (Apple Mail, par exemple). Ailleurs les titres passent en Arial Black.
- Le thème sombre et la mise en page téléphone sont des media queries : un client qui les ignore
  montre la version claire de 600 px. Outlook sous Windows ignore aussi les coins arrondis ; un tableau conditionnel,
  ajouté par `renderMail`, y maintient la carte à 600 px.
- Les maquettes prévoient le titre en image dans les clients sans police web ; ici c'est du texte.
- Vérifié dans Chromium seulement, face aux maquettes. Aucun essai dans de vrais clients de
  messagerie n'a été fait.
