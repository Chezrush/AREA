> **Traduction** de [`adr/0029-share-images.md`](../../en/adr/0029-share-images.md). En cas d'écart, la version anglaise fait foi.

# ADR 0029 : les images de partage dessinées par la gateway

- **Statut** : Proposé
- **Date** : 2026-12-31
- **Décideurs** : Chezrush ; le groupe doit encore confirmer
- **Jalon** : Final Product (#280, #281)
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Un lien collé dans Discord, WhatsApp ou un réseau social montre l'image que la page nomme dans ses
balises Open Graph. Le design a une carte par type de page (`OgCard` dans `packages/ui`, 1200 x 630), et
demande moins de 300 ms, une image par défaut quand le dessin échoue et une adresse par version de carte.

Certaines cartes portent des données (le titre d'un AREA, ses services) : elles ne peuvent pas toutes
être des fichiers produits à la construction. Le design propose Satori, qui transforme du JSX en SVG,
puis resvg, qui transforme le SVG en PNG.

## Options

| Moteur | Pour | Contre, pour ce projet |
|---|---|---|
| A. Go, dans `gateway`, avec [`golang.org/x/image`](https://pkg.go.dev/golang.org/x/image) (retenu) | Ni service ni environnement d'exécution à ajouter ; les données et les règles d'accès sont à un appel gRPC ; 14 ms par carte | La mise en page est écrite une seconde fois, en Go : un changement de `OgCard` se recopie à la main |
| B. Satori et resvg dans un service Node | Le plus proche du design, JSX | Un sixième service, le seul en Node côté serveur, pour une route ; Satori couvre une partie de CSS et ne pourrait pas réutiliser `OgCard`, écrit en Tailwind |
| C. Un navigateur sans interface qui ouvre la story de la carte | La carte exacte | Des centaines de mégaoctets de mémoire sur un VPS partagé, et un navigateur qui reçoit du texte écrit par des utilisateurs |
| D. Une seule image statique pour tout le site | Rien à écrire | Un AREA ou un modèle ne peut pas montrer son nom |

**Décision : A.** `golang.org/x/image` est maintenu par l'équipe de Go, sous licence BSD à 3 clauses, et
c'est le quatrième module `golang.org/x` du serveur. `govulncheck` le vérifie en CI comme les autres.

## Décisions

- **L'image du site est dessinée au démarrage de la gateway**, dans chaque langue, et gardée en mémoire.
  Elle remplace toute autre carte : elle ne peut pas dépendre d'un dessin qui pourrait échouer.
- **Les autres cartes sont dessinées à la demande et gardées par contenu**, 200 au plus : un titre qui change
  donne une autre carte, et il n'y a rien à invalider. Tout le monde peut les demander : deux au plus sont
  dessinées à la fois, et une requête qui attend plus que `GATEWAY_SHARE_IMAGE_TIMEOUT` reçoit l'image du site.
- **Une image revient toujours, avec le statut 200.** Un modèle inconnu ou dépublié donne celle du site. Une
  panne aussi, et sa réponse n'est gardée qu'une minute : un service arrêté ou lent est un avertissement dans
  le journal, toute autre panne une erreur envoyée à GlitchTip. Cette image de repli n'est jamais gardée un an.
- **`GetTemplateCard` de `workflow` ne demande pas d'utilisateur.** Il renvoie ce que la liste du Store montre
  d'un modèle publié. `GetTemplate` reste fermé : il dit quels services l'utilisateur a connectés.
- **Les adresses sont sous `/og/`, à la racine du site**, avec des noms anglais (`/og/default.png`, `/og/templates/{slug}.png`), et
  décrites dans `api/openapi.yaml` comme toute autre route. `?lang=` choisit la langue ; une langue
  inconnue donne l'anglais plutôt qu'une erreur, qu'une messagerie montrerait comme un lien sans image.
- **[CODE_CONTRACT § 7](../CODE_CONTRACT.md) est à modifier** : il liste les routes permises hors de `/v1`,
  et `/og/` n'y est pas. Un changement du contrat demande deux approbations : il n'est pas fait ici.
- **La version est le début du SHA-256 du fichier.** Avec la version courante dans `?v=`, la réponse peut
  être gardée un an ; avec une ancienne ou sans version, une heure. Une page qui oublie de changer `v` ne
  peut donc pas figer une ancienne image.
- **Un texte est une donnée** : il est limité à 300 caractères, et ce qu'aucune des deux
  polices ne sait dessiner (un emoji) est retiré. Un titre rétrécit jusqu'à tenir, et n'est coupé qu'à la
  plus petite taille.
- **Le latin, le grec et le cyrillique sont couverts ; le chinois, le japonais et l'arabe ne le sont pas.**
  Une carte dont le titre n'a plus aucun caractère n'est pas dessinée : celle du site prend sa place.
- **Les polices et les logos sont copiés sous `server/`**, car la construction du service
  ne peut pas lire `packages/`. Un test de `packages/ui-tokens` échoue quand un logo, la police de titre ou
  une couleur diffère de sa copie. Les fichiers Inter viennent de sa version publiée, sans test de comparaison.

## Écarts avec le design

- La carte d'un modèle montre son résumé, et ni auteur ni nombre d'installations : les modèles sont écrits
  par l'équipe, et les installations ne sont pas comptées.
- Le design n'a pas de carte sur grenadine : elle reçoit le disque pâle de pistache et curacao.
- Les cartes montrent les vrais logos des services, comme les fichiers du design, là où les stories
  montrent des initiales.
- Un long titre rétrécit jusqu'à tenir : en anglais, la carte du site déborde dans la story.

## Conséquences

**Positives**

- Mesuré le 2026-12-31 dans un conteneur limité à un processeur : 4 ms pour recevoir la carte par défaut à
  travers Traefik, 90 Ko. Le plus long titre se dessine en 17 ms. WhatsApp [demande moins de 600 Ko](https://developers.facebook.com/documentation/business-messaging/whatsapp/link-previews/), et
  des sites rapportent qu'il écarte les images dès 300 Ko : des tests gardent la carte du
  site et celles des modèles officiels sous 300 Ko.
- Aucun processus, port ou secret de plus.

**Négatives et coûts acceptés**

- Chaque demande de l'image d'un modèle interroge `workflow` et `connector` sur ce qu'elle montre, même quand
  elle est déjà dessinée : un modèle qui quitte le Store disparaît alors aussitôt de la gateway.
- Deux sources pour une mise en page (`OgCard` et Go). Les stories restent la référence.
- 1,3 Mo de polices dans le binaire de la gateway.
- La gateway dessine, ce qui est de la présentation. C'est le seul service qui répond déjà au public en
  HTTP, et le paquet `shareimage` ne dépend de rien d'autre chez elle.
