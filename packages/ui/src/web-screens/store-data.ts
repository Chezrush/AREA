// Sample catalogue of the Store screen. Every text is a pair: French first, as the boards, then English.
import type { Provider } from '../components/ProviderLogo';
import type { Tone } from '../components/tones';

export type Pair = readonly [fr: string, en: string];

export type Category = 'dev' | 'streaming' | 'music' | 'organisation';

export const categories: readonly { id: 'all' | Category; label: Pair }[] = [
  { id: 'all', label: ['Tous', 'All'] },
  { id: 'dev', label: ['Dev', 'Dev'] },
  { id: 'streaming', label: ['Streaming', 'Streaming'] },
  { id: 'music', label: ['Musique', 'Music'] },
  { id: 'organisation', label: ['Organisation', 'Organisation'] },
];

export type ServiceId =
  | 'github'
  | 'discord'
  | 'google'
  | 'gmail'
  | 'microsoft'
  | 'spotify'
  | 'twitch'
  | 'webhook';

export interface Service {
  name: string;
  mark: string;
  color: Tone;
  provider?: Provider;
}

export const services: Record<ServiceId, Service> = {
  github: { name: 'GitHub', mark: 'Gh', color: 'cassis', provider: 'github' },
  discord: { name: 'Discord', mark: 'Di', color: 'curacao', provider: 'discord' },
  google: { name: 'Google', mark: 'Go', color: 'mandarine', provider: 'google' },
  gmail: { name: 'Gmail', mark: 'Gm', color: 'grenadine', provider: 'gmail' },
  microsoft: { name: 'Microsoft', mark: 'Ms', color: 'curacao', provider: 'microsoft' },
  spotify: { name: 'Spotify', mark: 'Sp', color: 'pistache', provider: 'spotify' },
  twitch: { name: 'Twitch', mark: 'Tw', color: 'litchi', provider: 'twitch' },
  webhook: { name: 'Webhook', mark: 'Wh', color: 'orgeat' },
};

/** The account the person linked to each service. Twitch starts disconnected. */
export const accounts: Record<ServiceId, readonly Pair[]> = {
  github: [
    ['lea-martin', 'lea-martin'],
    ['studio-lea', 'studio-lea'],
  ],
  discord: [['Léa · serveur Studio', 'Léa · Studio server']],
  google: [['lea@example.com', 'lea@example.com']],
  gmail: [['lea@example.com', 'lea@example.com']],
  microsoft: [['lea@example.com', 'lea@example.com']],
  spotify: [['Léa', 'Léa']],
  twitch: [['lea_live', 'lea_live']],
  webhook: [],
};

export interface Setting {
  id: string;
  label: Pair;
  /** A choice. Without it the person types the value. */
  options?: readonly string[];
  /** A comma separated list of addresses. */
  isEmailList?: boolean;
  placeholder?: string;
}

export interface Step {
  id: string;
  service?: ServiceId;
  title: Pair;
  subtitle: Pair;
  /** Still has a value to choose at installation. */
  isOpen?: boolean;
}

export interface Template {
  id: string;
  /** The external source it comes from; without it, the AREA store. */
  source?: string;
  category: Category;
  tone: Tone;
  name: Pair;
  summary: Pair;
  detail: Pair;
  chain: readonly ServiceId[];
  steps: readonly Step[];
  version: Pair;
  toFill: readonly Pair[];
  settings: readonly Setting[];
}

const version: Pair = [
  'Version 1 · mise à jour le 2 décembre',
  'Version 1 · updated on 2 December',
];
const channel: Setting = {
  id: 'channel',
  label: ['Salon Discord', 'Discord channel'],
  options: ['#annonces', '#general', '#dev'],
};
const repository: Setting = {
  id: 'repository',
  label: ['Dépôt surveillé', 'Watched repository'],
  options: ['lea-martin/area', 'studio-lea/site'],
};

const send: Step = {
  id: 'send',
  service: 'discord',
  title: ['Envoyer un message', 'Send a message'],
  subtitle: ['Discord · salon à choisir', 'Discord · channel to choose'],
  isOpen: true,
};

export const templates: readonly Template[] = [
  {
    id: 'live',
    category: 'streaming',
    tone: 'grenadine',
    name: ['Ne rate plus un live', 'Never miss a live'],
    summary: [
      'Ton serveur Discord est prévenu dès que tu passes en direct sur Twitch. Deux minutes à installer.',
      'Your Discord server is told as soon as you go live on Twitch. Two minutes to install.',
    ],
    detail: [
      'Dès que tu lances un live sur Twitch, un message part dans le salon Discord de ton choix, avec le titre et le lien du live.',
      'As soon as you start a live on Twitch, a message goes to the Discord channel you choose, with its title and link.',
    ],
    chain: ['twitch', 'discord'],
    steps: [
      {
        id: 'live',
        service: 'twitch',
        title: ['Tu passes en direct', 'You go live'],
        subtitle: ['Twitch · ta chaîne', 'Twitch · your channel'],
      },
      {
        id: 'condition',
        title: ['Le titre ne contient pas « test »', 'The title does not contain “test”'],
        subtitle: ['Condition · facultative, modifiable', 'Condition · optional, editable'],
      },
      send,
    ],
    version: ['Version 3 · mise à jour le 2 décembre', 'Version 3 · updated on 2 December'],
    toFill: [
      [
        'Le compte Twitch et le compte Discord à utiliser',
        'The Twitch account and the Discord account to use',
      ],
      ['Le salon Discord', 'The Discord channel'],
    ],
    settings: [channel],
  },
  {
    id: 'release',
    category: 'dev',
    tone: 'mandarine',
    name: ['Chaque release annoncée partout', 'Every release announced everywhere'],
    summary: [
      'Une nouvelle version sur GitHub part sur Discord et par mail aux testeurs.',
      'A new version on GitHub goes to Discord and by email to the testers.',
    ],
    detail: [
      'Quand tu publies une release sur GitHub, elle est annoncée sur Discord et envoyée par mail à tes testeurs.',
      'When you publish a release on GitHub, it is announced on Discord and emailed to your testers.',
    ],
    chain: ['github', 'discord', 'gmail'],
    steps: [
      {
        id: 'release',
        service: 'github',
        title: ['Une release est publiée', 'A release is published'],
        subtitle: ['GitHub · dépôt à choisir', 'GitHub · repository to choose'],
        isOpen: true,
      },
      send,
      {
        id: 'mail',
        service: 'gmail',
        title: ['Envoyer un mail', 'Send an email'],
        subtitle: ['Gmail · destinataires à choisir', 'Gmail · recipients to choose'],
        isOpen: true,
      },
    ],
    version,
    toFill: [
      ['Les trois comptes à utiliser', 'The three accounts to use'],
      ['Le dépôt, le salon et les destinataires', 'The repository, the channel and the recipients'],
    ],
    settings: [
      repository,
      channel,
      {
        id: 'recipients',
        label: ['Destinataires du mail', 'Recipients of the email'],
        isEmailList: true,
        placeholder: 'testeurs@example.com',
      },
    ],
  },
  {
    id: 'issues',
    category: 'dev',
    tone: 'curacao',
    name: ['Des issues bien rangées', 'Tidy issues'],
    summary: [
      'Chaque issue reçoit la bonne étiquette et arrive dans le bon salon.',
      'Every issue gets the right label and lands in the right channel.',
    ],
    detail: [
      'Une issue ouverte reçoit une étiquette, puis un message prévient le salon de l’équipe.',
      'A new issue gets a label, then a message tells the channel of the team.',
    ],
    chain: ['github', 'github', 'discord'],
    steps: [
      {
        id: 'issue',
        service: 'github',
        title: ['Une issue est ouverte', 'An issue is opened'],
        subtitle: ['GitHub · dépôt à choisir', 'GitHub · repository to choose'],
        isOpen: true,
      },
      {
        id: 'label',
        service: 'github',
        title: ['Ajouter une étiquette', 'Add a label'],
        subtitle: ['GitHub · même dépôt', 'GitHub · same repository'],
      },
      send,
    ],
    version,
    toFill: [['Le dépôt et le salon Discord', 'The repository and the Discord channel']],
    settings: [repository, channel],
  },
  {
    id: 'playlist',
    category: 'music',
    tone: 'pistache',
    name: ['Ta playlist du vendredi, partagée', 'Your Friday playlist, shared'],
    summary: [
      'Tes titres de la semaine postés pour tes amis, chaque vendredi.',
      'Your tracks of the week posted for your friends, every Friday.',
    ],
    detail: [
      'Chaque titre ajouté à ta playlist est posté dans un salon Discord.',
      'Every track added to your playlist is posted in a Discord channel.',
    ],
    chain: ['spotify', 'discord'],
    steps: [
      {
        id: 'track',
        service: 'spotify',
        title: ['Un titre est ajouté à une playlist', 'A track is added to a playlist'],
        subtitle: ['Spotify · ta playlist', 'Spotify · your playlist'],
      },
      send,
    ],
    version,
    toFill: [['Le salon Discord', 'The Discord channel']],
    settings: [channel],
  },
  {
    id: 'calendar',
    category: 'organisation',
    tone: 'litchi',
    name: ['Ton agenda sait quand tu livres', 'Your calendar knows when you ship'],
    summary: [
      'Une release crée un créneau « Déploiement » dans ton agenda.',
      'A release creates a “Deployment” slot in your calendar.',
    ],
    detail: [
      'Chaque release publiée ajoute un événement dans Google Agenda.',
      'Every published release adds an event to Google Calendar.',
    ],
    chain: ['github', 'google'],
    steps: [
      {
        id: 'release',
        service: 'github',
        title: ['Une release est publiée', 'A release is published'],
        subtitle: ['GitHub · dépôt à choisir', 'GitHub · repository to choose'],
        isOpen: true,
      },
      {
        id: 'event',
        service: 'google',
        title: ['Créer un événement', 'Create an event'],
        subtitle: ['Google Agenda', 'Google Calendar'],
      },
    ],
    version,
    toFill: [['Le dépôt surveillé', 'The watched repository']],
    settings: [repository],
  },
  {
    id: 'tasks',
    category: 'organisation',
    tone: 'orgeat',
    name: ['Les mails importants deviennent des tâches', 'Important emails become tasks'],
    summary: [
      'Un mail marqué d’une étoile devient une tâche To Do.',
      'A starred email becomes a To Do task.',
    ],
    detail: [
      'Quand tu marques un mail d’une étoile, une tâche est ajoutée dans Microsoft To Do.',
      'When you star an email, a task is added to Microsoft To Do.',
    ],
    chain: ['gmail', 'microsoft'],
    steps: [
      {
        id: 'star',
        service: 'gmail',
        title: ['Un mail arrive', 'An email arrives'],
        subtitle: ['Gmail · marqué d’une étoile', 'Gmail · starred'],
      },
      {
        id: 'task',
        service: 'microsoft',
        title: ['Ajouter une tâche', 'Add a task'],
        subtitle: ['Microsoft To Do', 'Microsoft To Do'],
      },
    ],
    version,
    toFill: [['Les deux comptes à utiliser', 'The two accounts to use']],
    settings: [],
  },
  {
    id: 'webhook',
    category: 'dev',
    tone: 'curacao',
    name: ['Un webhook, un message', 'One webhook, one message'],
    summary: [
      'N’importe quel outil qui sait appeler une adresse peut écrire sur Discord.',
      'Any tool that can call an address can write on Discord.',
    ],
    detail: [
      'Une requête reçue sur ton adresse envoie un message dans le salon choisi.',
      'A request received on your address sends a message to the chosen channel.',
    ],
    chain: ['webhook', 'discord'],
    steps: [
      {
        id: 'request',
        service: 'webhook',
        title: ['Une requête arrive à ton adresse', 'A request reaches your address'],
        subtitle: ['Webhook', 'Webhook'],
      },
      send,
    ],
    version,
    toFill: [['Le salon Discord', 'The Discord channel']],
    settings: [channel],
  },
];

export interface Source {
  id: string;
  name: string;
  url: string;
  publisher: string;
  count: number;
  mark: string;
  color: Tone;
}

export const sourceCatalogue: readonly Source[] = [
  {
    id: 'guild',
    name: 'Guilde des streamers',
    url: 'https://modeles.guilde.example/store.json',
    publisher: 'Guilde FR',
    count: 18,
    mark: 'Gs',
    color: 'litchi',
  },
  {
    id: 'school',
    name: 'Modèles de l’école',
    url: 'https://area.ecole.example/store.json',
    publisher: 'Promo 2027',
    count: 7,
    mark: 'Ec',
    color: 'curacao',
  },
  {
    id: 'club',
    name: 'Ciné-club',
    url: 'https://modeles.club.example/store.json',
    publisher: 'Asso Ciné-club',
    count: 3,
    mark: 'Cc',
    color: 'pistache',
  },
];

/** A sample of what an external source publishes, built from the models above. */
export const externalTemplates: readonly Template[] = sourceCatalogue.flatMap((source) =>
  templates
    .filter((template) => template.id === (source.id === 'guild' ? 'live' : 'webhook'))
    .map((template) => ({ ...template, id: `${source.id}-${template.id}`, source: source.id })),
);

export interface CatalogueService {
  id: ServiceId;
  triggers: readonly Pair[];
  actions: readonly Pair[];
}

export const catalogue: readonly CatalogueService[] = [
  {
    id: 'github',
    triggers: [
      ['Une release est publiée', 'A release is published'],
      ['Une issue est ouverte', 'An issue is opened'],
      ['Une pull request est fusionnée', 'A pull request is merged'],
    ],
    actions: [
      ['Commenter une issue', 'Comment an issue'],
      ['Ajouter une étiquette', 'Add a label'],
    ],
  },
  {
    id: 'discord',
    triggers: [['Un message arrive dans un salon', 'A message arrives in a channel']],
    actions: [
      ['Envoyer un message', 'Send a message'],
      ['Créer un fil', 'Create a thread'],
    ],
  },
  {
    id: 'google',
    triggers: [
      ['Un mail arrive (Gmail)', 'An email arrives (Gmail)'],
      ['Un événement commence (Agenda)', 'An event starts (Calendar)'],
    ],
    actions: [
      ['Envoyer un mail', 'Send an email'],
      ['Créer un événement', 'Create an event'],
    ],
  },
  {
    id: 'microsoft',
    triggers: [['Une tâche est terminée (To Do)', 'A task is completed (To Do)']],
    actions: [['Ajouter une tâche', 'Add a task']],
  },
  {
    id: 'spotify',
    triggers: [
      ['Un titre est lancé', 'A track starts'],
      ['Un titre est ajouté à une playlist', 'A track is added to a playlist'],
    ],
    actions: [['Ajouter à une playlist', 'Add to a playlist']],
  },
  {
    id: 'twitch',
    triggers: [
      ['Tu passes en direct', 'You go live'],
      ['Quelqu’un s’abonne', 'Someone subscribes'],
    ],
    actions: [['Changer le titre du live', 'Change the title of the live']],
  },
  {
    id: 'webhook',
    triggers: [['Une requête arrive à ton adresse', 'A request reaches your address']],
    actions: [['Envoyer une requête', 'Send a request']],
  },
];
