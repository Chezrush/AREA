# AREA · passation au développement

Ce dossier vient du fichier « AREA, design system ». Il suffit pour coder sans avoir vu les conversations de design.

## Fichiers
- `ecrans.json` : un écran par identifiant stable (`plateforme.domaine.vue`), avec la plateforme, le fichier et la page où il est dessiné, les états, les thèmes et les composants.
- `tokens.css`, `tokens.ts`, `tailwind.config.ts` : les jetons, en variables CSS (clair, sombre, `data-theme` et `prefers-color-scheme`), en objet TypeScript, en thème Tailwind / NativeWind.
- `composants.json` : props, variantes, états, plateformes, primitive accessible (React Aria, React Native) et écrans qui l’utilisent.
- `i18n/fr.json`, `i18n/en.json` : textes au format `écran.élément.état`. Les variables sont entre accolades.
- `logo.svg`, `logo-a.svg` : le logo, en currentColor.

## Règles qui ne se discutent pas
- Le mobile suit et pilote, le web construit : pas de builder ni d’approbation de revue sur mobile, widgets et activités en direct compris.
- Un AREA = un déclencheur, une condition au plus, deux branches qui ne se rejoignent jamais (oui / sinon), chacune finie par « Fin ».
- Vocabulaire fixe : AREA, déclencheur, condition, réaction, exécution, service (trigger, condition, reaction, run, service). « AREA » est invariable en français.

## Décisions
- **Produit** · Le mobile suit et pilote, le web construit : pas de builder ni d’approbation de revue sur mobile, widgets et activités en direct compris.
- **Produit** · Un AREA = un déclencheur, une condition au plus, deux branches qui ne se rejoignent jamais (oui / sinon), chacune finie par « Fin ».
- **Produit** · Vocabulaire fixe : AREA, déclencheur, condition, réaction, exécution, service (trigger, condition, reaction, run, service). « AREA » est invariable en français.
- **Produit** · Équipes façon organisations Better Auth, avec un rôle Lecteur en plus : Propriétaire, Administrateur, Membre, Lecteur. Les connexions d’équipe sont partagées sans montrer les jetons.
- **Back-office** · Site séparé (admin.area.example), six rôles, validation à deux pour les actions graves, on retape la cible pour les plus graves, motif facultatif sauf pour l’accès au compte.
- **Back-office** · Accès au compte d’un utilisateur : lecture seule par défaut, modifications sur approbation d’un second administrateur, 15 min à 1 h, bandeau, e-mail à l’ouverture et à la fermeture, mot de passe, seconde étape, jetons et suppression toujours fermés.
- **Design** · Direction Sirop : la couleur porte une information (grenadine = à faire ou alerte, pistache = en cours ou réussi), le verre est réservé à ce qui flotte, un état = une icône + un mot.
- **Design** · Mouvement : uniquement transform et opacity, ressorts en linear(), tout s’arrête avec « réduire les animations ». Aucun élément ne part caché.
- **Design** · Responsive : rail d’icônes de 768 à 1 099 px, barre du haut + dock flottant sous 768 px ; back-office avec bouton Menu sous 900 px ; dialogues en feuille sous 640 px ; iPad en deux volets, pliable en un volet sous 840 dp.
- **Accessibilité** · WCAG 2.2 AA : 4,5:1 pour le texte, 3:1 pour les grands titres, cibles de 44 px, erreur écrite sous le champ, focus visible de 3 px. Vérifié par axe-core sur 800 planches et par mesure des pixels sous le verre.
- **Contenu** · Images de partage calculées à la volée (Satori puis resvg), cache par empreinte, image générique pour tout ce qui est privé.
- **Contenu** · E-mails : 600 px, texte brut en double, lieu toujours « approximatif », jamais de mot de passe, de jeton ni de lien qui connecte sans mot de passe.

## Questions laissées au développement
- **Technique** · Pile mobile : les jetons sont prêts pour React Native + NativeWind. Si l’app est en Swift et Kotlin natifs, reprendre tokens.ts en Asset Catalog et Compose Theme.
- **Technique** · Builder : choisir la bibliothèque du canevas (rendu maison en flex, ou React Flow) ; le design ne demande ni zoom ni déplacement libre.
- **Technique** · « Liquide » entre les gouttes : SVG + CSS sur le web ; sur mobile, Reanimated + Skia ou une version figée.
- **Technique** · View Transitions et animation-timeline: view() ne marchent pas partout (Firefox, Safari ancien) : prévoir le repli sans animation, déjà sûr car rien ne part caché.
- **Écart connu** · Tailles des titres poster : 2 à 3 rem selon les écrans. Le design system fixe désormais cinq tailles (--poster-hero, page, admin, section, card) ; les écrans sont à ramener à ces tailles au développement.
- **Écart connu** · Les écrans contiennent encore une copie de leurs styles dans leur en-tête ; la source de vérité est area3.css et tokens.css.
- **Écart connu** · Couleurs système (alertes iOS, Material You des widgets, fonds d’écran) : dessinées pour l’illustration, elles viennent de l’OS et ne sont pas des jetons AREA.
- **À trancher** · Notifications : quels événements sont désactivables par l’utilisateur au-delà du résumé, des échecs et de la bêta ?
- **À trancher** · Durées : conservation de l’historique (90 jours dessinés), délai de suppression du compte (30 jours), validité des invitations (7 jours).
- **À trancher** · Logos des services tiers : les afficher (avec leurs règles de marque) ou garder les gouttes à deux lettres.
- **À trancher** · Langues : français et anglais dessinés ; l’anglais ne couvre que Mes AREA et le builder. Les autres traductions sont dans i18n/en.json, à relire par un natif.

## Parcours
### Inscription → premier service → premier AREA → suivi sur mobile
1. `web.auth.signup` · Créer un compte
2. `web.auth.verify-email` · Lien reçu par e-mail (email.bienvenue)
3. `web.auth.email-verified` · « Créer mon premier AREA »
4. `web.builder.new` · Builder vide
5. `web.builder.pick-service` · Choisir le service du déclencheur
6. `web.builder.service-missing` · Connecter le service (OAuth dans un nouvel onglet)
7. `web.builder.pick-reaction` · Choisir la réaction
8. `web.builder.edit` · Enregistrer, puis allumer
9. `mobile.onboarding.server` · Sur le téléphone : choisir le serveur
10. `mobile.auth.signin` · Se connecter
11. `mobile.notifications.permission` · Accepter les notifications
12. `mobile.areas.list` · L’AREA apparaît tout seul
13. `mobile.area.live` · Suivre une exécution en direct
14. `ios.live-activity.running` · Activité en direct sur l’écran verrouillé

### Installer un modèle du store
1. `web.store.list` · Parcourir les modèles
2. `web.store.detail` · Lire la fiche
3. `web.store.install` · Installer : choisir les comptes
4. `web.store.install` · Si un service manque : le connecter, revenir
5. `web.builder.edit` · Ajuster puis enregistrer
6. `web.areas.list` · L’AREA est dans Mes AREA

### Envoyer une notification depuis le back-office
1. `admin.auth.signin` · Connexion au back-office
2. `admin.auth.2fa` · Seconde étape
3. `admin.notifications.compose` · Rédiger : titre, texte, lien, plateformes
4. `admin.notifications.compose` · Choisir les destinataires (une personne, un segment, tout le monde)
5. `admin.approvals.list` · « Tout le monde » passe par la validation à deux
6. `admin.approvals.approve` · Un second administrateur approuve
7. `admin.notifications.history` · Suivre l’envoi, les échecs partiels

## Animations
| Nom | Usage | Durée | Courbe | Version réduite |
|---|---|---|---|---|
| m-monte | Entrée des blocs d’une page, en cascade de 45 ms | 720 ms | `--m-sortie` | aucune : le bloc est là |
| m-monte-court | Entrée des lignes de liste et de tableau | 460 ms | `--m-sortie` | aucune |
| m-pop | Dialogue, palette, toast | 260 à 460 ms | `--m-ressort / --m-ressort-vif` | fondu de 1 ms |
| m-adlg | Alerte système centrée (mobile) | 460 ms | `--m-ressort` | aucune |
| m-feuille | Feuille qui monte du bas, dialogue sur téléphone | 460 ms | `--m-ressort` | aucune |
| m-voile | Voile derrière un dialogue | 260 ms | `--m-sortie` | aucune |
| m-toast | Toast centré | 460 ms | `--m-ressort-vif` | aucune |
| m-dock | Dock iOS et barre web du bas à l’arrivée | 460 ms, après 120 ms | `--m-ressort` | aucune |
| m-barre | Jauge qui se remplit (scaleX) | 720 ms, après 160 ms | `--m-sortie` | valeur finale |
| m-coche | Coche d’un état réussi, compteur | 460 ms | `--m-ressort-vif` | aucune |
| m-vt-out / m-vt-in | Changement de page (View Transitions), titre partagé | 220 ms / 460 ms | `--m-sortie` | pas de transition |
| appui | scale(.955) au toucher, retour en ressort | 140 ms puis 460 ms | `--m-ressort-vif` | pas de changement de taille |
| survol | Carte qui monte de 3 px | 460 ms | `--m-ressort` | aucune |
| défilement | Bloc qui apparaît en entrant dans la vue (animation-timeline: view()) | lié au défilement | `linear` | aucune |
| tombe | Goutte de service qui tombe dans la chaîne | 900 ms | `--ressort` | goutte posée |
| goutter | Coulure lente d’un AREA allumé | 3,4 s, en boucle | `--ease-standard` | arrêt |
| relay / slide-x | Étape en cours dans le builder et le suivi | 900 ms, en boucle | `--ease-standard` | point fixe + texte « en cours » |
| eclot | Nouvelle étape qui s’ouvre | 900 ms | `--ressort` | aucune |
| eclate | Fin d’exécution réussie | 900 ms | `cubic-bezier(.1, …)` | coche fixe |
| secoue | Champ en erreur | 520 ms | `--ease-standard` | aucune ; le message reste |
| shimmer | Squelette de chargement | 1,6 s, en boucle | `--ease-standard` | fond fixe |
| spin | Chargement d’un bouton | 900 ms, en boucle | `linear` | icône fixe + « … » |
| lettre | Titre poster lettre par lettre (lancement) | 900 ms, 42 ms d’écart | `--ressort` | titre affiché |
| sp-* | Lancement de l’app : la goutte tombe et le A bascule | 2,8 s la première fois, 0,9 s ensuite | `--ressort / --ressort-doux` | logo fixe |
| m-pouls | Point « en direct » (démo du design system seulement) | 1,6 s, en boucle | `--m-sortie` | point fixe |

## Ressources
| Ressource | Où | Licence | Note |
|---|---|---|---|
| Logo, mot entier | passation/logo.svg | Dessiné pour AREA, à nous | currentColor : il prend la couleur du texte |
| Logo, A seul | passation/logo-a.svg | Dessiné pour AREA, à nous | Trait penché en mandarine, l’autre en currentColor |
| Icône de l’app | passation/app-icon.svg, 1 024 px | Dessinée pour AREA, à nous | Carré plein mandarine : iOS et Android posent leur propre masque |
| Icônes | lucide-static 1.93, trait 2 px, 24 px | ISC (libre, mention conseillée) | Une seule famille, au trait. Paquet : lucide-react (web), lucide-react-native (mobile) |
| AREA Poster | sous-ensemble d’Anybody (axes largeur et graisse), fichier woff2 du design system | SIL Open Font License 1.1 | Titres poster ; repli Anybody puis Arial Narrow ; en image dans les e-mails |
| Inter | @fontsource-variable/inter | SIL Open Font License 1.1 | Texte web et e-mail |
| SF Pro | police du système iOS | Licence Apple : ne pas l’embarquer | -apple-system, rien à fournir |
| Roboto | police du système Android | Apache 2.0 | Rien à fournir sur Android |
| Gouttes de service | dessinées en CSS (mark de 2 lettres + couleur) | à nous | Les vrais logos des services ne sont pas utilisés : à valider avec leurs règles de marque |
