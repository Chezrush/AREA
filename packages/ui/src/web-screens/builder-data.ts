import type { Provider } from '../components/ProviderLogo';
import type { RichPart } from '../components/RichField';
import type { Tone } from '../components/tones';

/** The two languages of the screens: the preview has no language switch, so stories pass one. */
export type Locale = 'fr' | 'en';

export type ServiceId =
  | 'github'
  | 'discord'
  | 'google'
  | 'gmail'
  | 'calendar'
  | 'todo'
  | 'spotify'
  | 'twitch'
  | 'webhook';

export type Connection = 'connected' | 'reconnect' | 'off';

export interface Service {
  id: ServiceId;
  name: string;
  mark: string;
  provider?: Provider;
  color: Tone;
  /** Accounts that can be used, the first one by default. */
  accounts: readonly string[];
}

export interface Field {
  id: string;
  label: string;
  kind: 'select' | 'text' | 'rich';
  options?: readonly string[];
  placeholder?: string;
  /** What to say while the field is empty. Without it the field is optional. */
  need?: string;
  /** Short form of `need`, written on the step. */
  short?: string;
  isMultiline?: boolean;
  isEmail?: boolean;
  initial?: string | readonly RichPart[];
}

export interface Output {
  id: string;
  label: string;
  isBoolean?: boolean;
}

export interface Operation {
  id: string;
  service: ServiceId;
  kind: 'trigger' | 'reaction';
  name: string;
  detail: string;
  fields: readonly Field[];
  outputs: readonly Output[];
}

export const services: readonly Service[] = [
  {
    id: 'github',
    name: 'GitHub',
    mark: 'Gh',
    provider: 'github',
    color: 'cassis',
    accounts: ['lea-martin', 'area-team'],
  },
  {
    id: 'discord',
    name: 'Discord',
    mark: 'Di',
    provider: 'discord',
    color: 'curacao',
    accounts: ['Léa · Studio', 'Léa · AREA'],
  },
  {
    id: 'gmail',
    name: 'Gmail',
    mark: 'Gm',
    provider: 'gmail',
    color: 'mandarine',
    accounts: ['lea@example.com', 'team@example.com'],
  },
  {
    id: 'calendar',
    name: 'Google Calendar',
    mark: 'Gc',
    provider: 'google',
    color: 'mandarine',
    accounts: ['lea@example.com'],
  },
  {
    id: 'todo',
    name: 'Microsoft To Do',
    mark: 'Td',
    provider: 'microsoft',
    color: 'curacao',
    accounts: ['lea@example.com'],
  },
  {
    id: 'spotify',
    name: 'Spotify',
    mark: 'Sp',
    provider: 'spotify',
    color: 'pistache',
    accounts: ['lea.m'],
  },
  {
    id: 'twitch',
    name: 'Twitch',
    mark: 'Tw',
    provider: 'twitch',
    color: 'litchi',
    accounts: ['lea_live'],
  },
  { id: 'webhook', name: 'Webhook', mark: 'Wh', color: 'orgeat', accounts: [] },
];

/** The services of the picker: Google and Microsoft stand for their products. */
export const pickerServices: readonly {
  id: ServiceId;
  name: string;
  provider?: Provider;
  mark: string;
  color: Tone;
}[] = [
  { id: 'github', name: 'GitHub', provider: 'github', mark: 'Gh', color: 'cassis' },
  { id: 'discord', name: 'Discord', provider: 'discord', mark: 'Di', color: 'curacao' },
  { id: 'gmail', name: 'Gmail', provider: 'gmail', mark: 'Gm', color: 'mandarine' },
  { id: 'calendar', name: 'Google Calendar', provider: 'google', mark: 'Gc', color: 'mandarine' },
  { id: 'todo', name: 'Microsoft To Do', provider: 'microsoft', mark: 'Td', color: 'curacao' },
  { id: 'spotify', name: 'Spotify', provider: 'spotify', mark: 'Sp', color: 'pistache' },
  { id: 'twitch', name: 'Twitch', provider: 'twitch', mark: 'Tw', color: 'litchi' },
  { id: 'webhook', name: 'Webhook', mark: 'Wh', color: 'orgeat' },
];

export const serviceById = (id: ServiceId): Service =>
  services.find((service) => service.id === id) ?? (services[0] as Service);

/** What every service offers, in one language. The real client gets it from the server. */
export function catalog(locale: Locale): readonly Operation[] {
  const l = (fr: string, en: string) => (locale === 'fr' ? fr : en);
  const link = (label: string): Output => ({ id: 'link', label });
  const message = (need: string, initial: readonly RichPart[] = []): Field => ({
    id: 'message',
    label: 'Message',
    kind: 'rich',
    isMultiline: true,
    need,
    initial,
  });
  const release: readonly Output[] = [
    { id: 'name', label: l('Nom de la release', 'Release name') },
    { id: 'version', label: 'Version' },
    { id: 'author', label: l('Auteur', 'Author') },
    { id: 'link', label: l('Lien de la release', 'Release link') },
    { id: 'notes', label: l('Notes de version', 'Release notes') },
    { id: 'prerelease', label: l('Préversion', 'Pre-release'), isBoolean: true },
  ];
  const repository: Field = {
    id: 'repository',
    label: l('Dépôt', 'Repository'),
    kind: 'select',
    options: ['lea-martin/area', 'lea-martin/notes'],
    initial: 'lea-martin/area',
  };
  const channel: Field = {
    id: 'channel',
    label: l('Salon', 'Channel'),
    kind: 'select',
    options: ['#annonces', '#bugs', '#general'],
    initial: '#annonces',
  };
  return [
    {
      id: 'github.release',
      service: 'github',
      kind: 'trigger',
      name: l('Une release est publiée', 'A release is published'),
      detail: l('Sur un de tes dépôts', 'On one of your repositories'),
      fields: [repository],
      outputs: release,
    },
    {
      id: 'github.issueOpened',
      service: 'github',
      kind: 'trigger',
      name: l('Une issue est ouverte', 'An issue is opened'),
      detail: l('Sur un de tes dépôts', 'On one of your repositories'),
      fields: [repository],
      outputs: [
        { id: 'title', label: l('Titre de l’issue', 'Issue title') },
        { id: 'author', label: l('Auteur', 'Author') },
        link(l('Lien de l’issue', 'Issue link')),
      ],
    },
    {
      id: 'spotify.artist',
      service: 'spotify',
      kind: 'trigger',
      name: l('Un titre de mon artiste est lancé', 'A track of my artist is played'),
      detail: l('Choisis l’artiste', 'Choose the artist'),
      fields: [
        {
          id: 'artist',
          label: l('Artiste', 'Artist'),
          kind: 'select',
          options: ['Angèle', 'Stromae'],
          initial: 'Angèle',
        },
      ],
      outputs: [{ id: 'track', label: l('Titre', 'Track') }, link(l('Lien', 'Link'))],
    },
    {
      id: 'twitch.live',
      service: 'twitch',
      kind: 'trigger',
      name: l('Une chaîne passe en direct', 'A channel goes live'),
      detail: l('La chaîne que tu suis', 'The channel you follow'),
      fields: [],
      outputs: [
        { id: 'title', label: l('Titre du live', 'Stream title') },
        link(l('Lien', 'Link')),
      ],
    },
    {
      id: 'gmail.received',
      service: 'gmail',
      kind: 'trigger',
      name: l('Un mail arrive', 'An email arrives'),
      detail: l('Dans ta boîte de réception', 'In your inbox'),
      fields: [],
      outputs: [
        { id: 'subject', label: l('Objet', 'Subject') },
        { id: 'from', label: l('Expéditeur', 'Sender') },
      ],
    },
    {
      id: 'discord.message',
      service: 'discord',
      kind: 'reaction',
      name: l('Envoyer un message', 'Send a message'),
      detail: l('Dans un salon de ton serveur', 'In a channel of your server'),
      fields: [
        channel,
        message(
          l(
            'Écris un message. Discord n’envoie pas de message vide.',
            'Write a message. Discord doesn’t send empty messages.',
          ),
        ),
      ],
      outputs: [link(l('Lien du message', 'Message link'))],
    },
    {
      id: 'discord.direct',
      service: 'discord',
      kind: 'reaction',
      name: l('Envoyer un message privé', 'Send a direct message'),
      detail: l('À une personne de ton serveur', 'To a person of your server'),
      fields: [
        {
          id: 'person',
          label: l('Personne', 'Person'),
          kind: 'select',
          options: ['noa', 'sam'],
          initial: 'noa',
        },
        message(l('Écris un message.', 'Write a message.')),
      ],
      outputs: [link(l('Lien du message', 'Message link'))],
    },
    {
      id: 'gmail.send',
      service: 'gmail',
      kind: 'reaction',
      name: l('Envoyer un mail', 'Send an email'),
      detail: l('Depuis ton adresse', 'From your address'),
      fields: [
        {
          id: 'to',
          label: l('À', 'To'),
          kind: 'text',
          isEmail: true,
          placeholder: l('testeurs@example.com', 'testers@example.com'),
          need: l(
            'Ajoute au moins un destinataire, par exemple l’adresse de ton groupe de testeurs.',
            'Add at least one recipient, for example your testers’ group address.',
          ),
          short: l('Il manque un destinataire.', 'A recipient is missing.'),
        },
        {
          id: 'subject',
          label: l('Objet', 'Subject'),
          kind: 'rich',
          need: l('Écris un objet.', 'Write a subject.'),
        },
        message(l('Écris un message.', 'Write a message.')),
      ],
      outputs: [
        link(l('Lien du mail', 'Email link')),
        { id: 'recipients', label: l('Destinataires', 'Recipients') },
        { id: 'sentAt', label: l('Heure d’envoi', 'Sent at') },
      ],
    },
    {
      id: 'calendar.event',
      service: 'calendar',
      kind: 'reaction',
      name: l('Créer un événement', 'Create an event'),
      detail: l('Dans ton agenda', 'In your calendar'),
      fields: [
        {
          id: 'title',
          label: l('Titre', 'Title'),
          kind: 'rich',
          need: l('Donne un titre à l’événement.', 'Give the event a title.'),
        },
        {
          id: 'start',
          label: l('Début', 'Start'),
          kind: 'select',
          options: [
            l('Tout de suite', 'Right away'),
            l('Dans 1 heure', 'In 1 hour'),
            l('Demain à 9:00', 'Tomorrow at 9:00 AM'),
          ],
          initial: l('Tout de suite', 'Right away'),
        },
      ],
      outputs: [link(l('Lien de l’événement', 'Event link'))],
    },
    {
      id: 'todo.task',
      service: 'todo',
      kind: 'reaction',
      name: l('Ajouter une tâche', 'Add a task'),
      detail: l('Dans une de tes listes', 'In one of your lists'),
      fields: [
        {
          id: 'task',
          label: l('Tâche', 'Task'),
          kind: 'rich',
          need: l('Donne un nom à la tâche.', 'Give the task a name.'),
        },
      ],
      outputs: [link(l('Lien de la tâche', 'Task link'))],
    },
    {
      id: 'github.comment',
      service: 'github',
      kind: 'reaction',
      name: l('Commenter une issue', 'Comment on an issue'),
      detail: l('Sur un de tes dépôts', 'On one of your repositories'),
      fields: [repository, message(l('Écris un commentaire.', 'Write a comment.'))],
      outputs: [link(l('Lien du commentaire', 'Comment link'))],
    },
    {
      id: 'webhook.request',
      service: 'webhook',
      kind: 'reaction',
      name: l('Envoyer une requête', 'Send a request'),
      detail: l('Vers l’adresse de ton choix', 'To the address you want'),
      fields: [
        {
          id: 'url',
          label: l('Adresse', 'Address'),
          kind: 'text',
          placeholder: 'https://example.com/deploy',
          need: l('Donne l’adresse à appeler.', 'Give the address to call.'),
        },
        { id: 'body', label: l('Contenu', 'Body'), kind: 'rich', isMultiline: true },
      ],
      outputs: [{ id: 'status', label: l('Code de réponse', 'Response code') }],
    },
  ];
}

const fr = {
  back: 'Revenir à Mes AREA',
  overline: 'Nom de l’AREA',
  newName: 'Nouvel AREA',
  on: 'Actif',
  off: 'En pause',
  save: 'Enregistrer',
  test: 'Tester',
  stop: 'Fermer le test',
  builder: (name: string) => `Construire l’AREA ${name}`,
  when: 'Quand',
  if: 'Si',
  reactions: 'Alors',
  ifYes: 'Si oui',
  otherwise: 'Sinon',
  end: 'Fin',
  insert: 'Ajouter une étape ici',
  add: 'Ajouter une étape',
  chooseTrigger: 'Choisir un déclencheur',
  chooseTriggerDetail: 'Ce qui lance l’AREA',
  addReaction: 'Ajouter une réaction',
  addReactionDetail: 'Ce qu’AREA fait ensuite',
  addCondition: 'Ajouter une condition',
  addConditionDetail: 'Facultatif : l’AREA continue seulement si elle est vraie',
  nothing: 'Ne rien faire',
  stopsThere: 'L’AREA s’arrête là',
  notFollowed: 'Branche non suivie cette fois',
  newTrigger: 'Nouveau déclencheur',
  newReaction: 'Nouvelle réaction',
  step1: 'Étape 1 : choisis un service',
  step2Trigger: 'Étape 2 : choisis un déclencheur',
  step2Reaction: 'Étape 2 : choisis une réaction',
  pickService: 'Étape 1 sur 2 : le service',
  pickTrigger: 'Étape 2 sur 2 : le déclencheur',
  pickReaction: 'Étape 2 sur 2 : la réaction',
  searchService: 'Rechercher un service',
  searchReaction: 'Rechercher une réaction',
  searchTrigger: 'Rechercher un déclencheur',
  clearSearch: 'Effacer la recherche',
  services: 'Services',
  results: (shown: number, total: number, isTrigger: boolean) =>
    `${shown} ${isTrigger ? 'déclencheur' : 'réaction'}${shown > 1 ? 's' : ''} sur ${total}`,
  noResult: 'Rien ne correspond à cette recherche.',
  notYet:
    'Un service pas encore connecté peut être choisi : on te demandera de le connecter avant d’activer l’AREA.',
  webhookDetail: 'Envoie ou reçoit une requête web',
  connected: 'Connecté',
  toReconnect: 'À reconnecter',
  toConnect: 'À connecter',
  ready: 'Prête',
  modified: 'Modifiée',
  fix: 'À corriger',
  toSet: 'À régler',
  queued: 'En file',
  running: 'En cours',
  succeeded: 'Réussie',
  skipped: 'Ignorée',
  yes: 'Oui',
  no: 'Non',
  condition: 'Condition',
  conditionDetail: 'Teste une valeur avant de continuer',
  moveUp: 'Monter',
  moveDown: 'Descendre',
  remove: 'Supprimer',
  settings: 'Réglages de l’étape',
  close: 'Fermer les réglages',
  backToServices: 'Revenir aux services',
  reaction: 'Réaction',
  trigger: 'Déclencheur',
  account: 'Compte utilisé',
  change: 'Changer',
  insertValue: 'Insérer une valeur',
  valuesFrom: (step: string) => `Valeurs de « ${step} »`,
  noValues: 'Aucune valeur disponible avant cette étape.',
  nextValues: 'Valeurs pour les étapes suivantes',
  missingValue: 'valeur indisponible',
  notConnected: (service: string) => `${service} n’est pas connecté`,
  notConnectedBody: (service: string) =>
    `Connecte un compte ${service} pour régler cette étape. Tant qu’il manque, l’AREA reste en pause.`,
  connect: (service: string) => `Connecter ${service}`,
  backHere: 'Tu reviens ici une fois connecté. Rien n’est perdu.',
  afterConnection: 'Disponible après la connexion',
  connectedToast: (service: string) => `${service} est connecté.`,
  chooseOp: 'Choisis une réaction pour cette étape.',
  chooseTriggerOp: 'Choisis ce qui lance l’AREA.',
  badEmail: 'Cette adresse est incomplète. Exemple : testeurs@example.com.',
  lateValue: (value: string) =>
    `« ${value} » vient d’une étape placée après celle-ci, ou supprimée. Retire cette valeur ou déplace l’étape.`,
  valueToTest: 'Valeur à tester',
  fromTrigger: 'Vient du déclencheur.',
  comparison: 'Comparaison',
  value: 'Valeur',
  operators: { eq: 'est égal à', ne: 'n’est pas égal à', contains: 'contient', empty: 'est vide' },
  needValue: 'Choisis une valeur à tester.',
  needExpected: 'Écris la valeur attendue.',
  plain: 'En clair',
  sentence: (test: string) =>
    `Si ${test}, on continue par « Si oui ». Sinon, on continue par « Sinon ».`,
  sentenceStop: (test: string) => `Si ${test}, on continue par « Si oui ». Sinon, l’AREA s’arrête.`,
  notPrerelease: 'Ce n’est pas une préversion',
  prerelease: 'C’est une préversion',
  releaseIsNot: 'la release n’est pas une préversion',
  releaseIs: 'la release est une préversion',
  onlyOne: 'Un AREA contient une condition au plus.',
  removeCondition: 'Retirer la condition',
  removeConditionTitle: 'Retirer la condition ?',
  removeConditionBody: (count: number) =>
    count === 1
      ? 'L’étape de la branche « Sinon » est supprimée avec la condition. Celles de « Si oui » restent.'
      : `Les ${count} étapes de la branche « Sinon » sont supprimées avec la condition. Celles de « Si oui » restent.`,
  cancel: 'Annuler',
  draft: 'Brouillon : rien n’est encore enregistré',
  savedAt: 'Enregistré à 14:20',
  savedNow: 'Enregistré à l’instant',
  unsaved: 'Non enregistré',
  unsavedCount: (count: number) => `${count} modifications non enregistrées`,
  toFix: (count: number) =>
    `Non enregistré : ${count} ${count > 1 ? 'étapes' : 'étape'} à corriger`,
  toConnectCount: (count: number) => `${count} ${count > 1 ? 'services' : 'service'} à connecter`,
  savedToast: 'AREA enregistré.',
  needReaction: 'Ajoute au moins une réaction avant d’enregistrer.',
  cannotActivate: 'Enregistre un AREA complet, avec ses services connectés, avant de l’activer.',
  deletedToast: (step: string) => `« ${step} » supprimée.`,
  undo: 'Annuler',
  toasts: 'Messages',
  closeToast: 'Fermer le message',
  leaveTitle: 'Quitter sans enregistrer ?',
  leaveBody: (count: number) =>
    `Tu as modifié ${count} ${count > 1 ? 'éléments' : 'élément'} depuis le dernier enregistrement. Si tu quittes maintenant, ces changements sont perdus.`,
  changed: (step: string) => `${step} : modifiée`,
  added: (step: string) => `${step} : ajoutée`,
  removed: (step: string) => `${step} : supprimée`,
  renamed: 'Nom de l’AREA : modifié',
  reordered: 'Ordre des étapes : modifié',
  leave: 'Quitter sans enregistrer',
  saveLeave: 'Enregistrer et quitter',
  leftTitle: 'Tu as quitté le builder',
  leftBody: 'Dans l’application, tu reviens à la liste de tes AREA.',
  reopen: 'Rouvrir le builder',
  testTitle: 'Tester avec un exemple',
  testBody: 'AREA joue ses étapes avec une valeur d’exemple. Rien n’est envoyé aux services.',
  testRun: 'Lancer le test',
  runStep: (at: number, total: number) => `En cours, étape ${at} sur ${total}`,
  runDone: (total: number) => `Test réussi, ${total} étapes sur ${total}`,
  helpTitle: 'Par où commencer ?',
  help: [
    {
      id: '1',
      title: 'Un déclencheur',
      body: 'Ce qui lance l’AREA : une release, un live, un mail…',
    },
    { id: '2', title: 'Une condition, si tu veux', body: 'Au plus une. Sinon, tout passe.' },
    {
      id: '3',
      title: 'Une ou plusieurs réactions',
      body: 'Ce qu’AREA fait pour toi, dans l’ordre.',
    },
  ],
  helpExample: 'Tu préfères partir d’un exemple qui marche ?',
  templates: 'Voir les modèles',
  offlineTitle: 'Tu es hors ligne',
  offlineBody: 'Tes changements restent ici. Tu pourras enregistrer au retour de la connexion.',
  readOnlyTitle: 'Lecture seule',
  readOnlyBody: 'Ton rôle dans cette équipe permet de voir cet AREA, pas de le modifier.',
  loading: 'Chargement de l’AREA',
};

export type Texts = typeof fr;

const en: Texts = {
  back: 'Back to My AREAs',
  overline: 'Name of the AREA',
  newName: 'New AREA',
  on: 'On',
  off: 'Paused',
  save: 'Save',
  test: 'Test',
  stop: 'Close the test',
  builder: (name) => `Build the AREA ${name}`,
  when: 'When',
  if: 'If',
  reactions: 'Then',
  ifYes: 'If yes',
  otherwise: 'Otherwise',
  end: 'End',
  insert: 'Add a step here',
  add: 'Add a step',
  chooseTrigger: 'Choose a trigger',
  chooseTriggerDetail: 'What starts the AREA',
  addReaction: 'Add a reaction',
  addReactionDetail: 'What AREA does next',
  addCondition: 'Add a condition',
  addConditionDetail: 'Optional: the AREA goes on only if it is true',
  nothing: 'Do nothing',
  stopsThere: 'The AREA stops here',
  notFollowed: 'Branch not followed this time',
  newTrigger: 'New trigger',
  newReaction: 'New reaction',
  step1: 'Step 1: choose a service',
  step2Trigger: 'Step 2: choose a trigger',
  step2Reaction: 'Step 2: choose a reaction',
  pickService: 'Step 1 of 2: the service',
  pickTrigger: 'Step 2 of 2: the trigger',
  pickReaction: 'Step 2 of 2: the reaction',
  searchService: 'Search a service',
  searchReaction: 'Search a reaction',
  searchTrigger: 'Search a trigger',
  clearSearch: 'Clear the search',
  services: 'Services',
  results: (shown, total, isTrigger) =>
    `${shown} of ${total} ${isTrigger ? 'triggers' : 'reactions'}`,
  noResult: 'Nothing matches this search.',
  notYet:
    'You can choose a service that is not connected yet: you will be asked to connect it before the AREA is turned on.',
  webhookDetail: 'Sends or receives a web request',
  connected: 'Connected',
  toReconnect: 'To reconnect',
  toConnect: 'To connect',
  ready: 'Ready',
  modified: 'Changed',
  fix: 'To fix',
  toSet: 'To set up',
  queued: 'Queued',
  running: 'Running',
  succeeded: 'Succeeded',
  skipped: 'Skipped',
  yes: 'Yes',
  no: 'No',
  condition: 'Condition',
  conditionDetail: 'Tests a value before going on',
  moveUp: 'Move up',
  moveDown: 'Move down',
  remove: 'Delete',
  settings: 'Settings of the step',
  close: 'Close the settings',
  backToServices: 'Back to the services',
  reaction: 'Reaction',
  trigger: 'Trigger',
  account: 'Account used',
  change: 'Change',
  insertValue: 'Insert a value',
  valuesFrom: (step) => `Values of “${step}”`,
  noValues: 'No value is available before this step.',
  nextValues: 'Values for the next steps',
  missingValue: 'value not available',
  notConnected: (service) => `${service} is not connected`,
  notConnectedBody: (service) =>
    `Connect a ${service} account to set up this step. While it is missing, the AREA stays paused.`,
  connect: (service) => `Connect ${service}`,
  backHere: 'You come back here once connected. Nothing is lost.',
  afterConnection: 'Available once connected',
  connectedToast: (service) => `${service} is connected.`,
  chooseOp: 'Pick a reaction for this step.',
  chooseTriggerOp: 'Choose what starts the AREA.',
  badEmail: 'This address is incomplete. Example: testers@example.com.',
  lateValue: (value) =>
    `“${value}” comes from a step placed after this one, or deleted. Remove this value or move the step.`,
  valueToTest: 'Value to test',
  fromTrigger: 'Comes from the trigger.',
  comparison: 'Comparison',
  value: 'Value',
  operators: { eq: 'equals', ne: 'does not equal', contains: 'contains', empty: 'is empty' },
  needValue: 'Choose a value to test.',
  needExpected: 'Write the expected value.',
  plain: 'In plain words',
  sentence: (test) => `If ${test}, it goes on with “If yes”. Else it goes on with “Otherwise”.`,
  sentenceStop: (test) => `If ${test}, it goes on with “If yes”. Else the AREA stops.`,
  notPrerelease: 'It isn’t a pre-release',
  prerelease: 'It is a pre-release',
  releaseIsNot: 'the release is not a pre-release',
  releaseIs: 'the release is a pre-release',
  onlyOne: 'An AREA has at most one condition.',
  removeCondition: 'Remove the condition',
  removeConditionTitle: 'Remove the condition?',
  removeConditionBody: (count) =>
    count === 1
      ? 'The step of the “Otherwise” branch is deleted with the condition. Those of “If yes” stay.'
      : `The ${count} steps of the “Otherwise” branch are deleted with the condition. Those of “If yes” stay.`,
  cancel: 'Cancel',
  draft: 'Draft: nothing is saved yet',
  savedAt: 'Saved at 2:20 PM',
  savedNow: 'Saved just now',
  unsaved: 'Not saved',
  unsavedCount: (count) => `${count} unsaved changes`,
  toFix: (count) => `Not saved: ${count} ${count > 1 ? 'steps' : 'step'} to fix`,
  toConnectCount: (count) => `${count} ${count > 1 ? 'services' : 'service'} to connect`,
  savedToast: 'AREA saved.',
  needReaction: 'Add at least one reaction before saving.',
  cannotActivate: 'Save a complete AREA, with its services connected, before turning it on.',
  deletedToast: (step) => `“${step}” deleted.`,
  undo: 'Undo',
  toasts: 'Messages',
  closeToast: 'Close the message',
  leaveTitle: 'Leave without saving?',
  leaveBody: (count) =>
    `You changed ${count} ${count > 1 ? 'items' : 'item'} since the last save. If you leave now, these changes are lost.`,
  changed: (step) => `${step}: changed`,
  added: (step) => `${step}: added`,
  removed: (step) => `${step}: deleted`,
  renamed: 'Name of the AREA: changed',
  reordered: 'Order of the steps: changed',
  leave: 'Leave without saving',
  saveLeave: 'Save and leave',
  leftTitle: 'You left the builder',
  leftBody: 'In the application, you are back on the list of your AREAs.',
  reopen: 'Open the builder again',
  testTitle: 'Test with an example',
  testBody: 'AREA plays its steps with an example value. Nothing is sent to the services.',
  testRun: 'Run the test',
  runStep: (at, total) => `Running, step ${at} of ${total}`,
  runDone: (total) => `Test succeeded, ${total} of ${total} steps`,
  helpTitle: 'Where to start?',
  help: [
    { id: '1', title: 'A trigger', body: 'What starts the AREA: a release, a live, an email…' },
    {
      id: '2',
      title: 'A condition, if you like',
      body: 'One at most. Else, everything goes through.',
    },
    { id: '3', title: 'One or more reactions', body: 'What AREA does for you, in order.' },
  ],
  helpExample: 'Would you rather start from a working example?',
  templates: 'See the templates',
  offlineTitle: 'You are offline',
  offlineBody: 'Your changes stay here. You can save once the connection is back.',
  readOnlyTitle: 'Read only',
  readOnlyBody: 'Your role in this team lets you see this AREA, not change it.',
  loading: 'Loading the AREA',
};

export const texts: Record<Locale, Texts> = { fr, en };
