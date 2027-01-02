> **Traduction** de [`adr/0030-public-pages.md`](../../en/adr/0030-public-pages.md). En cas d'écart, la version anglaise fait foi.

# ADR 0030 : des pages publiques écrites à la construction, sans script

- **Statut** : Proposé
- **Date** : 2026-12-31
- **Décideurs** : Chezrush ; le groupe doit encore confirmer
- **Jalon** : Final Product (#776, #777, #778)
- **Remplace** : -
- **Remplacé par** : -

## Contexte

L'[ADR 0005](0005-client-web.md) a choisi une SPA, parce qu'une application derrière une connexion n'a rien à
indexer. Le produit reçoit maintenant des pages que tout le monde peut lire : un accueil et une page par
modèle. Une SPA répond à chaque adresse par le même document vide. Les moteurs de recherche exécutent
parfois son JavaScript plus tard ; les messageries, et la plupart des robots des assistants d'IA, jamais.
Avant cette décision, `/robots.txt` et tout fichier mal orthographié répondaient aussi `200` avec ce
document, et la préproduction pouvait être indexée.

## Options

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| A. Des pages rendues avec React pendant la construction du web, servies comme des fichiers sans script (choisi) | Les composants d'AREA UI ; aucun serveur à ajouter ; rien à télécharger que du HTML, du CSS et des polices | Une page ne change qu'avec un déploiement ; rien n'y réagit à un clic |
| B. Les mêmes pages, hydratées dans le navigateur | Interactif | Environ 360 Ko de JavaScript compressé pour des pages faites de textes et de liens |
| C. Un serveur qui rend à chaque requête (Next.js, ou Node à côté de nginx) | Des données fraîches | Ce que l'ADR 0005 a écarté : un second serveur entre le navigateur et l'API |
| D. Un générateur de site statique (Astro) | Fait pour cela | Un second framework, une seconde construction et une seconde façon d'utiliser les composants |

**Décision : A.** L'ADR 0005 tient : l'application reste une SPA. Si une page publique a un jour besoin d'une
interaction, elle seule charge un script.

## Décisions

- **Une page publique est une entrée de [`web/src/site/render.tsx`](../../../web/src/site/render.tsx).** Ses
  adresses, ses balises, ses données structurées, sa place dans le plan du site et dans `llms.txt` en
  découlent. La construction les écrit dans `web/dist/site/`, et échoue si une page nomme une image ou une
  police que l'application n'a pas.
- **Les services et les modèles viennent du serveur**, lus pendant la construction dans leurs manifestes et
  dans `server/templates/`. Un service qui ne demande aucun compte n'est pas montré.
- **Une adresse par langue** : `/…` en anglais, `/fr/…` en français, liées par `hreflang`. Pas de redirection
  selon la langue du navigateur : un robot n'en verrait qu'une.
- **Une seule image pour tous les hôtes.** La construction écrit une origine provisoire, que
  [`web/nginx/site.sh`](../../../web/nginx/site.sh) remplace par `SITE_ORIGIN` au démarrage du conteneur.
- **Rien n'est indexé sans que la production le dise.** `X-Robots-Tag: noindex` est la valeur par défaut de
  nginx, retirée des pages et fichiers publics quand `SITE_ENVIRONMENT` vaut `production`. L'application la garde partout.
  `robots.txt` ne cache pas ces adresses, car un robot doit pouvoir lire l'en-tête.
- **`/` dépend du cookie de session** : l'application pour un navigateur qui en a un, l'accueil sinon. nginx
  lit seulement si le cookie est là ; la gateway décide toujours qui est connecté.
- **Les robots d'IA sont les bienvenus**, entraînement compris : les pages publiques n'ont rien de privé.
- **Les données structurées forment un seul graphe** ([schema.org](https://schema.org), JSON-LD) : l'éditeur, le
  site, les applications et la page, reliés par des identifiants ; la page contient ses questions, ses étapes
  et ses listes. Elles ne disent que ce que le site montre. Ni note, ni avis, ni nombre d'utilisateurs : les
  moteurs de recherche pénalisent ceux qui sont inventés. Pas de champ de recherche non plus, le site n'en a pas.

## Conséquences

- Une adresse avec une extension qui ne correspond à aucun fichier répond `404`. Une page inconnue répond
  toujours `200` avec l'écran « introuvable » de l'application, et `noindex` : nginx ne connaît pas les routes
  de la SPA.
- Une session terminée d'elle-même laisse son cookie, que la gateway ne retire qu'à la déconnexion. D'ici là,
  `/` ouvre l'application, donc la page de connexion, comme avant cette décision ; `/fr` n'est pas concerné.
- Un modèle publié sans déploiement du client web n'a pas de page. Les modèles sont aujourd'hui des fichiers
  du dépôt, livrés avec lui.
- `llms.txt` et `llms-full.txt` suivent une proposition qu'aucun grand moteur ne dit utiliser. Ils coûtent deux
  fichiers, et rien n'en dépend.
- Google ne montre les questions et réponses, ou les étapes, en résultats enrichis que pour peu de sites, voire
  aucun. Elles restent dans le graphe pour les autres lecteurs.
- Une page liste chaque service du dépôt, alors qu'un hôte ne peut connecter que ceux dont il a les
  identifiants. Une livraison doit donc les configurer tous. Google et Spotify réservent aussi une nouvelle
  application à des comptes déclarés : l'accueil le dit, et la phrase partira quand ils lèveront la limite.
- Être indexé demande plus que cela : le domaine doit être déclaré dans les consoles des moteurs de
  recherche, ce qui se fait à la main.

## Vérifier

`bash web/nginx/site-image.test.sh <image>` démarre l'image comme en production, comme en préproduction et avec
une mauvaise origine, et lit chaque adresse du plan du site avec `curl`. La CI le lance à chaque changement du
client web.
