import type { Meta, StoryObj } from '@storybook/react-vite';
import { ShieldCheck, Store, Users } from 'lucide-react';
import { useState } from 'react';
import { OgCard, type OgCardProps } from '../components/OgCard';
import { PageHeader } from '../components/PageHeader';
import { SegmentedControl } from '../components/SegmentedControl';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { atWidth, useWebLang, WebFrame, type WebLang, webMeta } from './frame';
import { drops, FittedOgCard, owner, privateCard } from './share-kit';

const kinds = ['area', 'long', 'template', 'configuration', 'profile', 'team', 'site'] as const;
type Kind = (typeof kinds)[number];

const words = {
  fr: {
    title: 'Image de partage',
    intro:
      'La même image, 1 200 × 630, pour chaque messagerie. Change le titre ou coupe le partage pour voir ce qui part.',
    kind: 'Type de page',
    kinds: ['AREA', 'Titre long', 'Modèle', 'Configuration', 'Profil', 'Équipe', 'Site'],
    name: 'Titre',
    empty: 'Entre un titre : l’image ne part pas sans lui.',
    isPublic: 'Page publique',
    small: 'À 300 px de large, comme dans une bulle de message',
    route: 'Route de l’image',
    hidden: 'Un contenu privé ou supprimé ne donne ni titre ni nom.',
  },
  en: {
    title: 'Share image',
    intro:
      'The same 1200 × 630 image for every messenger. Change the title or stop sharing to see what leaves.',
    kind: 'Kind of page',
    kinds: ['AREA', 'Long title', 'Template', 'Configuration', 'Profile', 'Team', 'Site'],
    name: 'Title',
    empty: 'Enter a title: the image does not leave without one.',
    isPublic: 'Public page',
    small: 'At 300 px wide, as in a message bubble',
    route: 'Route of the image',
    hidden: 'A private or deleted content gives neither a title nor a name.',
  },
};

const routes: Record<Kind, string> = {
  area: '/og/area/:id.png',
  long: '/og/area/:id.png',
  template: '/og/modele/:slug.png',
  configuration: '/og/config/:id.png',
  profile: '/og/u/:pseudo.png',
  team: '/og/equipe/:slug.png',
  site: '/og/defaut.png',
};

const list = (...ids: string[]) => ids.flatMap((id) => drops[id] ?? []);

/** Sample content of each kind of card, in the language of the screen. */
function samples(lang: WebLang): Record<Kind, OgCardProps> {
  const say = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const creator = say('Créateur · 6 modèles', 'Creator · 6 templates');
  return {
    area: {
      tone: 'mandarine',
      kindLabel: say('AREA partagé', 'Shared AREA'),
      title: say('Live Twitch', 'Twitch live'),
      description: say(
        'Quand une chaîne passe en direct, préviens-moi sur Discord',
        'When a channel goes live, tell me on Discord',
      ),
      chain: list('tw', 'di'),
      isChainAbove: true,
      owner,
      stats: [{ id: 'runs', value: '312', label: say('exécutions ce mois-ci', 'runs this month') }],
    },
    long: {
      tone: 'orgeat',
      kindLabel: say('AREA partagé', 'Shared AREA'),
      title: say(
        'Publication d’une release, avec préversion filtrée',
        'Publishing a release, with pre-releases filtered',
      ),
      description: say(
        'GitHub publie une release : l’équipe est prévenue sur Discord, les testeurs par mail',
        'GitHub publishes a release: the team is told on Discord, the testers by mail',
      ),
      chain: list('gh', 'di', 'gm'),
      moreSteps: say('+2 étapes', '+2 steps'),
      owner,
      stats: [
        {
          id: 'ok',
          value: '99 %',
          label: say('de réussite sur 30 jours', 'success over 30 days'),
        },
      ],
    },
    template: {
      tone: 'pistache',
      kindLabel: say('Modèle du store', 'Store template'),
      title: say('Mon artiste du moment', 'My artist of the moment'),
      pills: [
        { id: 'free', label: say('Modèle gratuit', 'Free template'), icon: Store },
        { id: 'ok', label: say('Vérifié par AREA', 'Verified by AREA'), icon: ShieldCheck },
      ],
      chain: list('sp', 'di'),
      owner: { initials: 'SL', color: 'cassis', name: 'Studio Léa', detail: creator },
      stats: [{ id: 'installs', value: '1 240', label: say('installations', 'installs') }],
    },
    configuration: {
      tone: 'litchi',
      kindLabel: say('Configuration partagée', 'Shared configuration'),
      title: say('Le kit du live', 'The live kit'),
      description: say(
        '4 AREA prêts à importer, services à connecter à l’import',
        '4 AREAs ready to import, services to connect on import',
      ),
      owner,
      list: [
        { id: 'live', name: say('Live Twitch', 'Twitch live'), chain: list('tw', 'di') },
        {
          id: 'release',
          name: say('Publication d’une release', 'Release published'),
          chain: list('gh', 'di', 'gm'),
        },
        { id: 'issues', name: say('Tri des issues', 'Issue triage'), chain: list('gh', 'di') },
        {
          id: 'artist',
          name: say('Mon artiste du moment', 'My artist of the moment'),
          chain: list('sp', 'di'),
        },
      ],
    },
    profile: {
      tone: 'night',
      kindLabel: say('Profil', 'Profile'),
      title: 'Léa Martin',
      portrait: { initials: 'LM', color: 'litchi' },
      subline: '@lea-martin · Lyon',
      description: say(
        'J’automatise mes lives et les releases du studio.',
        'I automate my lives and the releases of the studio.',
      ),
      chain: list('gh', 'di', 'tw', 'sp'),
      stats: [
        { id: 'public', value: '12', label: say('AREA publics', 'public AREAs') },
        { id: 'models', value: '3', label: say('modèles au store', 'templates in the store') },
      ],
    },
    team: {
      tone: 'curacao',
      kindLabel: say('Équipe', 'Team'),
      title: 'Studio Léa',
      pills: [{ id: 'members', label: say('8 membres', '8 members'), icon: Users }],
      description: say(
        'Les AREA de l’équipe : lives, releases et support',
        'The AREAs of the team: lives, releases and support',
      ),
      members: [
        { id: 'lm', initials: 'LM', color: 'litchi' },
        { id: 'hb', initials: 'HB', color: 'pistache' },
        { id: 'ih', initials: 'IH', color: 'mandarine' },
        { id: 'tl', initials: 'TL', color: 'orgeat' },
      ],
      moreMembers: '+4',
      stats: [{ id: 'areas', value: '14', label: say('AREA d’équipe', 'team AREAs') }],
    },
    site: {
      tone: 'mandarine',
      kindLabel: 'area.example',
      title: say('Tes services, reliés.', 'Your services, linked.'),
      description: say(
        'Quand ceci arrive, fais cela. Sans code.',
        'When this happens, do that. No code.',
      ),
      scatter: list('gh', 'di', 'gm', 'sp', 'tw'),
    },
  };
}

interface ScreenProps {
  lang?: WebLang;
  initialKind?: Kind;
  isPrivate?: boolean;
  onNavigate?: (href: string) => void;
}

function ShareImage({
  lang: forced,
  initialKind = 'area',
  isPrivate = false,
  onNavigate,
}: ScreenProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [kind, setKind] = useState<Kind>(initialKind);
  const [titles, setTitles] = useState<Partial<Record<Kind, string>>>({});
  const [isPublic, setPublic] = useState(!isPrivate);
  const sample = samples(lang)[kind];
  const title = titles[kind] ?? sample.title;
  const card: OgCardProps =
    isPublic || kind === 'site'
      ? {
          ...sample,
          title: title.trim() || sample.title,
          ...(lang === 'fr' && { separator: ' :' }),
        }
      : privateCard(lang);

  return (
    <WebFrame current="store" lang={lang} {...(onNavigate && { onNavigate })}>
      <PageHeader title={t.title} intro={t.intro} />
      <SegmentedControl
        label={t.kind}
        isLabelVisible
        options={kinds.map((id, i) => ({ id, label: t.kinds[i] ?? id }))}
        selected={[kind]}
        onChange={([next]) => setKind(next as Kind)}
      />
      <div className="flex max-w-[560px] flex-col items-start gap-3">
        <div className="w-full">
          <TextField
            label={t.name}
            value={title}
            onChange={(value) => setTitles({ ...titles, [kind]: value })}
            {...(!title.trim() && { error: t.empty })}
          />
        </div>
        {kind !== 'site' && (
          <Switch label={t.isPublic} showLabel isSelected={isPublic} onChange={setPublic} />
        )}
      </div>
      <div className="flex max-w-[900px] flex-col gap-3">
        <FittedOgCard {...card} />
        <Text variant="label" tone="muted">
          {t.route} : <code>{isPublic || kind === 'site' ? routes[kind] : '/og/defaut.png'}</code>
        </Text>
        {!isPublic && kind !== 'site' && <Text variant="label">{t.hidden}</Text>}
      </div>
      <div className="flex flex-col gap-3">
        <Text variant="strong">{t.small}</Text>
        <div className="max-w-full self-start overflow-hidden rounded-[14px]">
          <OgCard {...card} width={300} />
        </div>
      </div>
    </WebFrame>
  );
}

const meta: Meta<typeof ShareImage> = {
  title: 'Web/Screens/ShareImage',
  component: ShareImage,
  ...webMeta,
};
export default meta;

type Story = StoryObj<typeof ShareImage>;

export const Area: Story = {};
export const LongTitle: Story = { args: { initialKind: 'long' } };
export const Template: Story = { args: { initialKind: 'template' } };
export const Configuration: Story = { args: { initialKind: 'configuration' } };
export const Profile: Story = { args: { initialKind: 'profile' } };
export const Team: Story = { args: { initialKind: 'team' } };
export const Site: Story = { args: { initialKind: 'site' } };
export const Private: Story = { args: { isPrivate: true } };
export const English: Story = { args: { lang: 'en' } };
export const Phone: Story = { ...atWidth('phone390') };
export const Narrow: Story = { ...atWidth('phone320') };
