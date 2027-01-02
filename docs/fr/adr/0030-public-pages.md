> **Traduction** de [`adr/0030-public-pages.md`](../../en/adr/0030-public-pages.md). En cas d'écart, la version anglaise fait foi.

# ADR 0030 : des pages publiques écrites à la construction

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
interaction, elle charge un script à elle, pas l'application. Il y en a deux, pour le thème et pour la molette : voir plus bas.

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
- **Ce qui bouge est en CSS** ([`web/src/site/site.css`](../../../web/src/site/site.css)) : les scènes de la page
  d'accueil suivent le défilement avec les animations liées au défilement, donc aucun script ne fait bouger un élément.
  Chaque élément porte son état final dans son propre style : un navigateur sans ces animations, ou une personne qui a
  demandé moins de mouvement, a la page entière, immobile. Seule la scène qui montre
  comment se construit un workflow joue d'elle-même, en boucle, et une case à cocher la met en pause (WCAG 2.2.2). Elle attend le visiteur et
  s'arrête quand il s'en va ; un navigateur sans ces animations la joue dès l'ouverture. La construction supprime un raccourci `animation` sans nom :
  ces règles utilisent donc les propriétés longues.
- **Un script pour le thème** ([`web/src/site/theme.ts`](../../../web/src/site/theme.ts), moins de 1 Ko). Le
  visiteur choisit clair ou sombre ; le choix est gardé là où l'application le lit, donc les deux s'ouvrent dans le
  même thème. C'est un script classique, chargé avant l'affichage de la page : l'autre thème n'apparaît jamais. La page
  reste du HTML complet, écrit à la construction : sans JavaScript, elle suit le système et le bouton est caché. En CSS
  seul, le choix serait perdu à chaque page, et un cookie demanderait à nginx et à l'application de le lire.
- **Un script guide la molette** ([`web/src/site/smooth.ts`](../../../web/src/site/smooth.ts), 1 Ko compressé), avec
  [Lenis](https://github.com/darkroomengineering/lenis) (MIT, 9 Ko compressés avec ce qui s'en sert). Les scènes suivent le défilement, et une
  molette le fait avancer par sauts, qu'elles montraient ; CSS n'a rien pour cela, car `scroll-behavior` ne concerne pas la molette. Là où
  les scènes restent en place, un geste de la main joue une étape, à un rythme fixe ([`steps.ts`](../../../web/src/site/steps.ts)) ; après
  elles, la page glisse. Le module `snap` de Lenis attend la fin du geste, et `scroll-snap` n'a pas de rythme : les deux semblaient bloquer.
  Le script arrive après la page, et Lenis n'est pas téléchargé là où un doigt fait défiler, ni pour une personne qui a demandé
  moins de mouvement. Le clavier, la barre de défilement et les liens vont partout, et arrêtent la glisse. Un bouton quitte
  les étapes pour la simple glisse, et le navigateur garde ce choix. Ses coûts : avec les étapes, la molette ne peut pas en
  sauter une, et la page défile sur le fil principal, que Safari limite à 60 images par seconde.
- **La page d'accueil grandit au-delà de 1920 par 1080**, pour qu'un grand écran montre la même composition. Son coût :
  cette croissance absorbe d'abord le zoom du navigateur. En 3840 par 2160, le texte est deux fois plus grand à 400 %,
  et non à 200 %.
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
