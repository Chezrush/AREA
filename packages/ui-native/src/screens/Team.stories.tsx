import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Check, CircleCheck, CirclePause, Eye, Unplug, User } from 'lucide-react-native';
import { useState } from 'react';
import { Pressable, View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { CheckList } from '../components/CheckList';
import { EmptyState } from '../components/EmptyState';
import { FlowChain, type FlowStep } from '../components/FlowChain';
import { Heading } from '../components/Heading';
import { Icon } from '../components/Icon';
import { ScreenTitle } from '../components/ScreenTitle';
import { SpaceSwitcher } from '../components/SpaceSwitcher';
import { StatusBadge } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { TeamHeader } from '../components/TeamHeader';
import { Text } from '../components/Text';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
  usePlatform,
} from './frame';

const copy = {
  fr: {
    change: 'Changer d’espace',
    close: 'Fermer',
    personal: 'Personnel',
    teams: 'Équipes',
    mine: 'Mon espace',
    mineDetail: '4 AREA',
    studioDetail: 'Membre · 14 AREA',
    studioViewer: 'Lecteur · 14 AREA',
    cinema: 'Asso Ciné-club',
    cinemaDetail: 'Lecteur · 3 AREA',
    note: 'Pour créer une équipe ou inviter quelqu’un, ouvre AREA sur le web.',
    members: (count: number) => `${count} membres`,
    member:
      'Tu es Membre : tu actives, tu mets en pause et tu suis. La création se fait sur le web.',
    viewer: 'Tu es Lecteur : tu vois les AREA et leur historique.',
    by: (name: string) => `Créé par ${name}`,
    enable: (name: string) => `Activer ${name}`,
    open: (name: string) => `Ouvrir ${name}`,
    chain: (marks: string) => `Services : ${marks}`,
    active: 'Actif',
    paused: 'En pause',
    broken: 'À reconnecter',
    areas: {
      live: 'Live Twitch du studio',
      release: 'Publication d’une release',
      triage: 'Tri des issues',
      clips: 'Clips de la semaine',
      followers: 'Nouveaux abonnés',
      poster: 'Affiche de la séance',
      reminder: 'Rappel des bénévoles',
      recap: 'Compte rendu du mois',
    },
    good: 'Tout roule',
    back: 'Retour',
    invites: 'Hugo Bernard t’invite à rejoindre',
    message: '« On automatise les annonces de live, viens voir ! »',
    role: 'Ton rôle : Membre',
    rights: [
      'Activer, mettre en pause et suivre les AREA de l’équipe',
      'Créer et modifier sur le web, avec les connexions de l’équipe',
      'Pas de gestion des membres',
    ],
    allowed: 'Tu peux',
    denied: 'Tu ne peux pas',
    expiry: 'Avec marc@studio-lea.example · expire le 27 décembre',
    join: 'Rejoindre Studio Léa',
    refuse: 'Refuser',
    refusedTitle: 'Invitation refusée',
    refusedBody: 'Hugo Bernard peut t’en envoyer une autre depuis le web.',
    backHome: 'Revenir à Mes AREA',
  },
  en: {
    change: 'Change space',
    close: 'Close',
    personal: 'Personal',
    teams: 'Teams',
    mine: 'My space',
    mineDetail: '4 AREAs',
    studioDetail: 'Member · 14 AREAs',
    studioViewer: 'Viewer · 14 AREAs',
    cinema: 'Cinema club',
    cinemaDetail: 'Viewer · 3 AREAs',
    note: 'To create a team or invite someone, open AREA on the web.',
    members: (count: number) => `${count} members`,
    member: 'You are a Member: you turn on, pause and follow. Creating happens on the web.',
    viewer: 'You are a Viewer: you see the AREAs and their history.',
    by: (name: string) => `Created by ${name}`,
    enable: (name: string) => `Turn on ${name}`,
    open: (name: string) => `Open ${name}`,
    chain: (marks: string) => `Services: ${marks}`,
    active: 'Active',
    paused: 'Paused',
    broken: 'Reconnect',
    areas: {
      live: 'Studio Twitch live',
      release: 'Release announcement',
      triage: 'Issue triage',
      clips: 'Clips of the week',
      followers: 'New followers',
      poster: 'Poster of the screening',
      reminder: 'Volunteers reminder',
      recap: 'Monthly report',
    },
    good: 'All good',
    back: 'Back',
    invites: 'Hugo Bernard invites you to join',
    message: '“We are automating the live announcements, come and see!”',
    role: 'Your role: Member',
    rights: [
      'Turn on, pause and follow the AREAs of the team',
      'Create and edit on the web, with the connections of the team',
      'No member management',
    ],
    allowed: 'You can',
    denied: 'You cannot',
    expiry: 'With marc@studio-lea.example · expires on 27 December',
    join: 'Join Studio Léa',
    refuse: 'Refuse',
    refusedTitle: 'Invitation refused',
    refusedBody: 'Hugo Bernard can send you another one from the web.',
    backHome: 'Back to My AREAs',
  },
};

/** A name, the same in every language. */
const studio = 'Studio Léa';
/** As a poster, on two lines. */
const studioTitle = 'Studio\nLéa';

type AreaId = keyof (typeof copy)['fr']['areas'];
type SpaceId = 'mine' | 'studio' | 'cinema';

const step = (mark: string, provider?: FlowStep['provider']): FlowStep => ({
  id: mark,
  mark,
  ...(provider && { provider }),
});

const gh = step('Gh', 'github');
const di = step('Di', 'discord');
const tw = step('Tw', 'twitch');
const gm = step('Gm', 'gmail');

const areas: Record<AreaId, { by: string; steps: FlowStep[] }> = {
  live: { by: 'Hugo', steps: [tw, di] },
  release: {
    by: 'Léa',
    steps: [gh, step('Si'), di, gm, step('Gc', 'google'), step('Td', 'microsoft')],
  },
  triage: { by: 'Inès', steps: [gh, step('Td', 'microsoft')] },
  clips: { by: 'Tom', steps: [tw, di] },
  followers: { by: 'Sarah', steps: [tw, gm] },
  poster: { by: 'Marc', steps: [gm, di] },
  reminder: { by: 'Marc', steps: [step('Gc', 'google'), gm] },
  recap: { by: 'Inès', steps: [step('Gc', 'google'), di] },
};

const lists: Record<SpaceId, AreaId[]> = {
  mine: ['release', 'triage', 'live', 'recap'],
  studio: ['live', 'release', 'triage', 'clips', 'followers'],
  cinema: ['poster', 'reminder', 'recap'],
};

const members = [
  { initials: 'LM', color: 'litchi' },
  { initials: 'HB', color: 'pistache' },
  { initials: 'IH', color: 'mandarine' },
] as const;

/** One AREA of a space: a viewer reads it, a member also turns it on and off. */
function AreaRow({
  id,
  isOn,
  isReadOnly,
  onChange,
}: {
  id: AreaId;
  isOn: boolean;
  isReadOnly: boolean;
  onChange: (isOn: boolean) => void;
}) {
  const t = useCopy(copy);
  const go = useGo();
  const name = t.areas[id];
  const area = areas[id];
  const isBroken = id === 'followers';
  const badge = isBroken
    ? ({ kind: 'bad', icon: Unplug, label: t.broken } as const)
    : isOn
      ? ({ kind: 'live', icon: CircleCheck, label: t.active } as const)
      : ({ kind: 'neutral', icon: CirclePause, label: t.paused } as const);
  return (
    <Card>
      <View style={{ flexDirection: 'row', alignItems: 'flex-start', gap: 12 }}>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t.open(name)}
          onPress={() => go('areadetail')}
          style={{ flex: 1, minHeight: 48 }}
        >
          <Text variant="strong">{name}</Text>
          <Text variant="label" tone="muted">
            {t.by(area.by)}
          </Text>
        </Pressable>
        {!isReadOnly && !isBroken && (
          <Switch label={t.enable(name)} isSelected={isOn} onChange={onChange} />
        )}
      </View>
      <View
        style={{
          flexDirection: 'row',
          flexWrap: 'wrap',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 10,
        }}
      >
        <View style={{ flexShrink: 1, width: area.steps.length * 30 }}>
          <FlowChain
            size="xs"
            steps={area.steps}
            summary={t.chain(area.steps.map((s) => s.mark).join(', '))}
          />
        </View>
        <StatusBadge {...badge} />
      </View>
    </Card>
  );
}

interface Props {
  platform: PhonePlatform;
  state?: 'member' | 'viewer' | 'spaces' | 'invitation';
  lang?: Lang;
}

function Invitation({ onJoin, onRefuse }: { onJoin: () => void; onRefuse: () => void }) {
  const t = useCopy(copy);
  const go = useGo();
  return (
    <PhoneScroll hasTabs={false} style={{ gap: 14, flexGrow: 1 }}>
      <AppBar backLabel={t.back} onBack={() => go('home')} />
      <TeamHeader
        initials="SL"
        color="curacao"
        members={[...members, { initials: 'TL', color: 'orgeat' }]}
      />
      <View>
        <Text variant="strong">{t.invites}</Text>
        <ScreenTitle size="lg">{studioTitle}</ScreenTitle>
      </View>
      <Card>
        <Text>{t.message}</Text>
      </Card>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
        <Icon icon={User} size="sm" />
        <Heading level={2} size="subtitle">
          {t.role}
        </Heading>
      </View>
      <CheckList
        items={t.rights.map((label, i) => ({ label, isAllowed: i < 2 }))}
        allowedLabel={t.allowed}
        deniedLabel={t.denied}
      />
      <Text variant="caption" tone="muted">
        {t.expiry}
      </Text>
      <View style={{ flexGrow: 1 }} />
      <Button icon={Check} label={t.join} isFullWidth onPress={onJoin} />
      <Button variant="soft" label={t.refuse} isFullWidth onPress={onRefuse} />
    </PhoneScroll>
  );
}

function Spaces({ state }: { state: NonNullable<Props['state']> }) {
  const t = useCopy(copy);
  const [space, setSpace] = useState<SpaceId>(state === 'spaces' ? 'mine' : 'studio');
  const [off, setOff] = useState<readonly AreaId[]>(['clips']);
  const isViewer = space === 'cinema' || (space === 'studio' && state === 'viewer');
  const sections = [
    {
      title: t.personal,
      spaces: [
        {
          id: 'mine',
          name: t.mine,
          detail: t.mineDetail,
          initials: 'LM',
          color: 'litchi' as const,
          kind: 'person' as const,
        },
      ],
    },
    {
      title: t.teams,
      spaces: [
        {
          id: 'studio',
          name: studio,
          detail: state === 'viewer' ? t.studioViewer : t.studioDetail,
          initials: 'SL',
          color: 'curacao' as const,
          kind: 'team' as const,
        },
        {
          id: 'cinema',
          name: t.cinema,
          detail: t.cinemaDetail,
          initials: 'AC',
          color: 'pistache' as const,
          kind: 'team' as const,
        },
      ],
    },
  ];
  // Clear of the status bar.
  const top = usePlatform() === 'ios' ? 62 : 50;
  return (
    <>
      <SpaceSwitcher
        style={{ marginTop: top, marginLeft: 16 }}
        title={t.change}
        closeLabel={t.close}
        sections={sections}
        selected={space}
        onChange={(id) => setSpace(id as SpaceId)}
        note={t.note}
        defaultOpen={state === 'spaces'}
      />
      <PhoneScroll style={{ gap: 10, paddingTop: 10 }}>
        {space === 'mine' && <ScreenTitle size="xl">{t.good}</ScreenTitle>}
        {space === 'studio' && (
          <View>
            <TeamHeader initials="SL" color="curacao" members={members} countLabel={t.members(8)} />
            <ScreenTitle size="lg">{studioTitle}</ScreenTitle>
          </View>
        )}
        {space === 'cinema' && (
          <View>
            <TeamHeader
              initials="AC"
              color="pistache"
              members={members}
              countLabel={t.members(5)}
            />
            <ScreenTitle size="sm">{t.cinema}</ScreenTitle>
          </View>
        )}
        {space !== 'mine' && (
          <View style={{ flexDirection: 'row', gap: 8 }}>
            <Icon icon={isViewer ? Eye : User} size="sm" />
            <View style={{ flex: 1 }}>
              <Text variant="label" tone="muted">
                {isViewer ? t.viewer : t.member}
              </Text>
            </View>
          </View>
        )}
        {lists[space].map((id) => (
          <AreaRow
            key={id}
            id={id}
            isOn={!off.includes(id)}
            isReadOnly={isViewer}
            onChange={(isOn) =>
              setOff((current) => (isOn ? current.filter((one) => one !== id) : [...current, id]))
            }
          />
        ))}
      </PhoneScroll>
    </>
  );
}

type Step = 'invited' | 'joined' | 'refused';

function TeamContent({
  state = 'member',
  step,
  setStep,
}: Pick<Props, 'state'> & { step: Step; setStep: (step: Step) => void }) {
  const t = useCopy(copy);
  const go = useGo();
  if (state !== 'invitation') return <Spaces state={state} />;
  if (step === 'joined') return <Spaces state="member" />;
  if (step === 'refused') {
    return (
      <PhoneScroll hasTabs={false} style={{ flexGrow: 1, justifyContent: 'center' }}>
        <EmptyState
          title={t.refusedTitle}
          body={t.refusedBody}
          action={<Button label={t.backHome} isFullWidth onPress={() => go('home')} />}
        />
      </PhoneScroll>
    );
  }
  return <Invitation onJoin={() => setStep('joined')} onRefuse={() => setStep('refused')} />;
}

function TeamScreen({ platform, state = 'member', lang }: Props) {
  // Joining brings the tab bar of the application with the team.
  const [step, setStep] = useState<Step>('invited');
  const isInvitation = state === 'invitation' && step !== 'joined';
  return (
    <PhoneFrame
      platform={platform}
      {...(!isInvitation && { tab: 'home' as const })}
      {...(lang && { lang })}
    >
      <TeamContent state={state} step={step} setStep={setStep} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Team',
  component: TeamScreen,
  parameters: screenParameters,
} satisfies Meta<typeof TeamScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const ViewerIos: Story = { args: { platform: 'ios', state: 'viewer' } };
export const ViewerAndroid: Story = { args: { platform: 'android', state: 'viewer' } };
export const SpacesIos: Story = { args: { platform: 'ios', state: 'spaces' } };
export const SpacesAndroid: Story = { args: { platform: 'android', state: 'spaces' } };
export const InvitationIos: Story = { args: { platform: 'ios', state: 'invitation' } };
export const InvitationAndroid: Story = { args: { platform: 'android', state: 'invitation' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };
