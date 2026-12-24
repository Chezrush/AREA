/** The sample AREAs shown by several screen stories: their list and the detail of one of them. */
import { CircleCheck, CirclePause, ExternalLink, LoaderCircle, Radio } from 'lucide-react-native';
import { useState } from 'react';
import { ScrollView, View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { AreaCard, AreaStack } from '../components/AreaCard';
import { Button } from '../components/Button';
import { FlowChain, type FlowStep } from '../components/FlowChain';
import { Heading } from '../components/Heading';
import { HeroPanel } from '../components/HeroPanel';
import { ScreenTitle } from '../components/ScreenTitle';
import { StatusBadge } from '../components/StatusBadge';
import { StepList } from '../components/StepList';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { useCopy } from './frame';

const copy = {
  fr: {
    title: 'Tout\nroule',
    list: 'Mes AREA',
    release: 'Publication d’une release',
    issues: 'Tri des issues',
    live: 'Live Twitch',
    artist: 'Mon artiste du jour',
    running: 'En cours',
    step: 'Étape 4 sur 6 · Gmail',
    active: 'Actif',
    paused: 'En pause',
    github: 'GitHub, il y a 12 min',
    twitch: 'Twitch, dimanche',
    spotify: 'Spotify, hier',
    switch: (name: string) => `Activer ${name}`,
    chain: (name: string) => `Chaîne de ${name}`,
    back: 'Retour à mes AREA',
    what: 'Quand une release sort sur GitHub, l’équipe est prévenue partout.',
    follow: 'Suivre en direct',
    at: 'étape 4 sur 6',
    edit: 'Modifier sur le web',
    external: 'S’ouvre dans le navigateur',
    builder: 'Le builder s’ouvre dans ton navigateur, sur cet AREA.',
    steps: 'La chaîne',
    published: 'Une release est publiée',
    condition: 'Ce n’est pas une préversion',
    conditionService: 'Condition',
    otherwise: 'Sinon : rien, l’AREA s’arrête là.',
    message: 'Message dans #annonces',
    mail: 'Mail aux testeurs',
    event: 'Événement « Déploiement »',
    task: 'Tâche « Vérifier la prod »',
  },
  en: {
    title: 'All\nrunning',
    list: 'My AREAs',
    release: 'Publishing a release',
    issues: 'Sorting the issues',
    live: 'Live on Twitch',
    artist: 'My artist of the day',
    running: 'Running',
    step: 'Step 4 of 6 · Gmail',
    active: 'Active',
    paused: 'Paused',
    github: 'GitHub, 12 min ago',
    twitch: 'Twitch, Sunday',
    spotify: 'Spotify, yesterday',
    switch: (name: string) => `Enable ${name}`,
    chain: (name: string) => `Chain of ${name}`,
    back: 'Back to my AREAs',
    what: 'When a release is out on GitHub, the team is told everywhere.',
    follow: 'Follow live',
    at: 'step 4 of 6',
    edit: 'Edit on the web',
    external: 'Opens in the browser',
    builder: 'The builder opens in your browser, on this AREA.',
    steps: 'The chain',
    published: 'A release is published',
    condition: 'It is not a pre-release',
    conditionService: 'Condition',
    otherwise: 'Otherwise: nothing, the AREA stops there.',
    message: 'Message in #announcements',
    mail: 'Mail to the testers',
    event: 'Event “Deployment”',
    task: 'Task “Check production”',
  },
};

const chain: readonly FlowStep[] = [
  { id: 'gh', mark: 'Gh', provider: 'github' },
  { id: 'if', mark: 'Si' },
  { id: 'di', mark: 'Di', provider: 'discord' },
  { id: 'gm', mark: 'Gm', provider: 'gmail' },
  { id: 'gc', mark: 'Gc', provider: 'google' },
  { id: 'td', mark: 'Td', provider: 'microsoft' },
];

/** The list of the AREAs, each one paused or resumed by its switch. */
export function HomeList({
  titleSize = 'lg',
  onOpen,
}: {
  titleSize?: 'md' | 'lg' | 'xl';
  onOpen?: () => void;
}) {
  const words = useCopy(copy);
  const [on, setOn] = useState({ release: true, issues: true, live: true, artist: false });
  const cards = [
    { id: 'release', tone: 'mandarine', meta: words.step, chain },
    { id: 'issues', tone: 'curacao', meta: words.github, chain: chain.slice(0, 3) },
    { id: 'live', tone: 'pistache', meta: words.twitch, chain: chain.slice(1, 4) },
    { id: 'artist', tone: 'litchi', meta: words.spotify, chain: chain.slice(3) },
  ] as const;
  return (
    <View style={{ gap: 14 }}>
      <ScreenTitle size={titleSize}>{words.title}</ScreenTitle>
      <AreaStack label={words.list}>
        {cards.map((card) => {
          const name = words[card.id];
          const isOn = on[card.id];
          const isRunning = card.id === 'release' && isOn;
          return (
            <AreaCard
              key={card.id}
              name={name}
              tone={card.tone}
              isPaused={!isOn}
              {...(onOpen && { onPress: onOpen })}
              meta={card.meta}
              status={
                <StatusBadge
                  kind={isRunning ? 'live' : isOn ? 'ok' : 'neutral'}
                  icon={isRunning ? LoaderCircle : isOn ? CircleCheck : CirclePause}
                  label={isRunning ? words.running : isOn ? words.active : words.paused}
                />
              }
              chain={
                <FlowChain
                  size="sm"
                  steps={card.chain}
                  summary={words.chain(name)}
                  isOff={!isOn}
                  {...(isRunning && { activeIndex: 3 })}
                />
              }
              actions={
                <Switch
                  label={words.switch(name)}
                  isSelected={isOn}
                  onChange={(value) => setOn((all) => ({ ...all, [card.id]: value }))}
                />
              }
            />
          );
        })}
      </AreaStack>
    </View>
  );
}

/** The detail of the running AREA. */
export function Detail({
  topInset,
  onBack,
  onFollow,
}: {
  topInset: number;
  onBack: () => void;
  onFollow: () => void;
}) {
  const words = useCopy(copy);
  const [isOn, setOn] = useState(true);
  return (
    <HeroPanel
      color="mandarine"
      topInset={topInset}
      header={
        <>
          <AppBar
            onBack={onBack}
            backLabel={words.back}
            center={
              <StatusBadge
                kind="ink"
                icon={isOn ? LoaderCircle : CirclePause}
                label={isOn ? words.running : words.paused}
              />
            }
            trailing={
              <Switch label={words.switch(words.release)} isSelected={isOn} onChange={setOn} />
            }
          />
          <ScreenTitle size="xs">{words.release}</ScreenTitle>
          <Text variant="strong">{words.what}</Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false}>
            <FlowChain
              size="sm"
              steps={chain}
              summary={words.chain(words.release)}
              isOff={!isOn}
              {...(isOn && { activeIndex: 3 })}
            />
          </ScrollView>
        </>
      }
    >
      <Button
        label={words.follow}
        detail={words.at}
        icon={Radio}
        isFullWidth
        isDisabled={!isOn}
        onPress={onFollow}
      />
      <Button
        label={words.edit}
        icon={ExternalLink}
        variant="line"
        isFullWidth
        href="https://area.example.com/areas/release"
      />
      <Text variant="caption" tone="muted" isCentered>
        {words.builder}
      </Text>
      <Heading level={2}>{words.steps}</Heading>
      <StepList
        label={words.steps}
        steps={[
          { id: 'gh', title: words.published, subtitle: 'GitHub' },
          {
            id: 'if',
            title: words.condition,
            subtitle: words.conditionService,
            note: words.otherwise,
          },
          { id: 'di', title: words.message, subtitle: 'Discord' },
          { id: 'gm', title: words.mail, subtitle: 'Gmail' },
          { id: 'gc', title: words.event, subtitle: 'Google Calendar' },
          { id: 'td', title: words.task, subtitle: 'Microsoft To Do' },
        ]}
      />
    </HeroPanel>
  );
}
