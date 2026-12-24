import {
  ArrowUp,
  FlaskConical,
  Languages,
  MonitorSmartphone,
  Percent,
  Save,
  ToggleRight,
  UserCheck,
  Users,
  Zap,
  ZapOff,
} from 'lucide-react';
import { useState } from 'react';
import { ChoiceCardGroup } from '../components/ChoiceCardGroup';
import { Code } from '../components/Code';
import { DividedList, DividedRow } from '../components/DividedList';
import { KeyValue } from '../components/KeyValue';
import { Link } from '../components/Link';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { RolloutSteps } from '../components/RolloutSteps';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { adminHref } from './frame';
import { useToasts } from './list-kit';
import { Action, ConfirmDialog } from './screen-kit';

export type FlagState = 'on' | 'killed' | 'off';

export interface Flag {
  id: string;
  name: string;
  production: FlagState;
  share: string;
  staging: boolean;
  targeting: string;
  kind: 'everyone' | 'percentage' | 'platform' | 'cohort' | 'users' | 'none';
  changed: string;
  order: number;
}

export const flags: readonly Flag[] = (
  [
    [
      'new-builder',
      'New builder',
      'on',
      '25 %',
      '25 % of web users',
      'percentage',
      'Yanis Kaci · yesterday 17:40',
    ],
    [
      'mobile-widgets',
      'Mobile widgets',
      'on',
      'Cohort',
      'Mobile widgets beta · 220 people',
      'cohort',
      'Yanis Kaci · 14 Dec',
    ],
    [
      'live-activities',
      'Live activities',
      'on',
      '100 %',
      'Everyone',
      'everyone',
      'Camille Roux · 30 Nov',
    ],
    ['reviews', 'Reviews', 'on', '100 %', 'Everyone', 'everyone', 'Camille Roux · 15 Nov'],
    [
      'signed-webhooks',
      'Signed webhooks',
      'on',
      '3 people',
      'Chosen users · 3',
      'users',
      'Hugo Petit · 11 Dec',
    ],
    [
      'image-notifications',
      'Notifications with image',
      'killed',
      '',
      'Platform: Android',
      'platform',
      'Yanis Kaci · today 08:12',
    ],
    ['external-stores', 'External stores', 'off', '', '—', 'none', 'Camille Roux · 2 Dec'],
  ] as const
).map(([id, name, production, share, targeting, kind, changed], order) => ({
  id,
  name,
  production,
  share,
  staging: true,
  targeting,
  kind,
  changed,
  order,
}));

export function FlagBadge({ state, share }: { state: FlagState; share: string }) {
  if (state === 'killed') return <StatusBadge kind="bad" icon={ZapOff} label="Killed" />;
  if (state === 'off') return <StatusBadge kind="neutral" icon={ToggleRight} label="Off" />;
  return <StatusBadge kind="ok" icon={ToggleRight} label={share ? `On · ${share}` : 'On'} />;
}

const audiences = [
  { id: 'everyone', title: 'Everyone', icon: Users },
  { id: 'percentage', title: 'A percentage', icon: Percent },
  {
    id: 'platform',
    title: 'A platform',
    description: 'Web, iOS, Android',
    icon: MonitorSmartphone,
  },
  { id: 'language', title: 'A language', icon: Languages },
  { id: 'cohort', title: 'A beta cohort', icon: FlaskConical },
  { id: 'users', title: 'Chosen users', icon: UserCheck },
];

/** Cuts a flag in production, for everyone, at once. */
export function KillDialog({
  flag,
  onClose,
  onConfirm,
}: {
  flag: Pick<Flag, 'name' | 'share'>;
  onClose: () => void;
  onConfirm: () => void;
}) {
  return (
    <ConfirmDialog
      title={`Kill ${flag.name}?`}
      icon={ZapOff}
      isDanger
      confirmLabel="Kill now"
      reasonDefault="Errors when saving since 09:30"
      onClose={onClose}
      onConfirm={onConfirm}
      facts={[
        {
          icon: ZapOff,
          text: 'The feature turns off in production for everyone who has it, at the next page load.',
        },
        {
          icon: Zap,
          text: 'They get the previous behaviour back. Their AREAs do not change, nothing is lost.',
        },
        { icon: Save, text: 'The targeting is kept, to turn it back on later.' },
      ]}
    />
  );
}

export interface FlagDetailProps {
  flagId?: string;
  initialDialog?: 'kill' | 'extend';
  isReadOnly?: boolean;
}

/** One feature flag: who sees it, where it stands, how to cut it. */
export function FlagDetail({
  flagId = 'new-builder',
  initialDialog,
  isReadOnly = false,
}: FlagDetailProps) {
  const flag = flags.find((item) => item.id === flagId) ?? (flags[0] as Flag);
  const [state, setState] = useState<FlagState>(flag.production);
  const [percent, setPercent] = useState(25);
  const [audience, setAudience] = useState(flag.kind === 'none' ? 'everyone' : flag.kind);
  const [environment, setEnvironment] = useState('production');
  const [dialog, setDialog] = useState(initialDialog);
  const [history, setHistory] = useState([
    {
      id: '4',
      when: 'Yesterday 17:40',
      what: 'Yanis Kaci moved production from 5 % to 25 %',
      why: '"No error for 7 days"',
    },
    { id: '3', when: '12 Dec', what: 'Yanis Kaci turned production on at 5 %' },
    { id: '2', when: '1 Dec', what: 'Camille Roux turned staging on for everyone' },
    { id: '1', when: '28 Nov', what: 'Yanis Kaci created the flag' },
  ]);
  const { say, region } = useToasts();
  const isProduction = environment === 'production';
  const locked = isReadOnly ? 'Reserved for the Product role' : undefined;
  const log = (what: string, why: string) =>
    setHistory((events) => [
      { id: String(events.length + 1), when: 'Now', what, ...(why && { why: `"${why}"` }) },
      ...events,
    ]);
  const share = `${percent} %`;
  const turnOn = () => {
    setState('on');
    log('Camille Roux turned production back on', '');
    say('Flag turned back on');
  };
  const killButton =
    state === 'killed' ? (
      <Action label="Turn back on" icon={Zap} lockedReason={locked} onPress={turnOn} />
    ) : (
      <Action
        label="Kill now"
        icon={ZapOff}
        variant="danger"
        lockedReason={locked}
        onPress={() => setDialog('kill')}
      />
    );

  return (
    <>
      <PageHeader
        title={flag.name}
        back={{ href: adminHref('flags'), label: 'Feature flags' }}
        meta={
          <>
            <Code>{flag.id}</Code>
            <span>· linked to the beta programme "{flag.name}"</span>
          </>
        }
        actions={killButton}
      />
      <Tabs
        label="Environment"
        selected={environment}
        onChange={setEnvironment}
        items={[
          { id: 'production', label: 'Production', content: null },
          { id: 'staging', label: 'Staging', content: null },
        ]}
      />
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-5 min-[1100px]:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <div className="flex flex-col gap-5">
          <Panel
            title={`Targeting in ${environment}`}
            actions={
              isProduction && percent < 100 && state !== 'killed' ? (
                <Action
                  label="Move to 100 %"
                  icon={ArrowUp}
                  size="sm"
                  lockedReason={locked}
                  onPress={() => setDialog('extend')}
                />
              ) : undefined
            }
          >
            <ChoiceCardGroup
              label="Who sees it"
              columns={3}
              choices={audiences}
              value={isProduction ? audience : 'everyone'}
              isDisabled={isReadOnly || !isProduction}
              onChange={(next) => setAudience(next as typeof audience)}
            />
            {isProduction && audience === 'percentage' && (
              <RolloutSteps
                label="Progressive release"
                title="Progressive release · web users"
                hasRails
                stateLabels={{ done: 'Done', current: 'Current', todo: 'To come' }}
                steps={[
                  { id: '5', label: '5 %', note: 'Done on 12 Dec', state: 'done' },
                  {
                    id: '25',
                    label: '25 %',
                    note: 'Since yesterday 17:40',
                    state: percent < 100 ? 'current' : 'done',
                    mark: '25 %',
                  },
                  {
                    id: '100',
                    label: '100 %',
                    note: percent < 100 ? 'Next step' : 'Now',
                    state: percent < 100 ? 'todo' : 'current',
                    mark: '100 %',
                  },
                ]}
              >
                Today <strong>{share}</strong>: {percent === 100 ? '18 240' : '4 560'} people out of
                18 240. The draw is stable: someone who already has it keeps it when it goes up.
              </RolloutSteps>
            )}
          </Panel>
          <Panel title="Change history">
            <DividedList>
              {history.map((event) => (
                <DividedRow
                  key={event.id}
                  title={event.what}
                  subtitle={event.why}
                  leading={
                    <Text variant="caption" tone="muted">
                      {event.when}
                    </Text>
                  }
                />
              ))}
            </DividedList>
          </Panel>
        </div>
        <div className="flex flex-col gap-5">
          <Panel title="State">
            <KeyValue
              rows={[
                { label: 'Production', value: <FlagBadge state={state} share={share} /> },
                { label: 'Staging', value: <FlagBadge state="on" share="100 %" /> },
                { label: 'Linked errors, 24 h', value: '0' },
                {
                  label: 'Beta programme',
                  value: <Link href={adminHref('beta')}>{flag.name}</Link>,
                },
              ]}
            />
          </Panel>
          <Panel title="Kill switch">
            <Text>
              If something goes wrong, "Kill" turns the feature off for everyone in production, at
              once. The targeting is kept to turn it on again.
            </Text>
            {killButton}
          </Panel>
        </div>
      </div>
      {dialog === 'kill' && (
        <KillDialog
          flag={flag}
          onClose={() => setDialog(undefined)}
          onConfirm={() => {
            setState('killed');
            setDialog(undefined);
            log('Camille Roux killed the flag', 'Errors when saving since 09:30');
            say('Flag killed in production');
          }}
        />
      )}
      {dialog === 'extend' && (
        <ConfirmDialog
          title={`Move ${flag.name} to 100 %?`}
          icon={ArrowUp}
          confirmLabel="Move to 100 %"
          reasonDefault="25 % stable for 7 days, 0 error"
          onClose={() => setDialog(undefined)}
          onConfirm={(why) => {
            setPercent(100);
            setDialog(undefined);
            log('Camille Roux moved production from 25 % to 100 %', why);
            say('Moved to 100 %');
          }}
          facts={[
            { icon: Users, text: 'From 4 560 to 18 240 people on the web, at the next load.' },
            { icon: FlaskConical, text: 'The beta programme stays open for feedback.' },
            { icon: ZapOff, text: '"Kill" stays possible at any time.' },
          ]}
        />
      )}
      {region}
    </>
  );
}
