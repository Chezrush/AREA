import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  AppWindow,
  Ban,
  Bell,
  BellOff,
  CircleAlert,
  CircleCheck,
  CircleDot,
  CirclePause,
  Download,
  ExternalLink,
  Eye,
  EyeOff,
  FileDown,
  FileText,
  Hourglass,
  KeyRound,
  Layers,
  Lock,
  LogIn,
  LogOut,
  Mail,
  Monitor,
  Pencil,
  Plus,
  Radio,
  RotateCcw,
  RotateCw,
  ScrollText,
  ShieldCheck,
  Smartphone,
  Stamp,
  TabletSmartphone,
  Tag,
  Ticket,
  Trash2,
  TriangleAlert,
  Unplug,
  UserCog,
  User as UserIcon,
  UserPlus,
  X,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { ApprovalCard } from '../components/ApprovalCard';
import { Avatar } from '../components/Avatar';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { Chip } from '../components/Chip';
import { ChoiceCardGroup } from '../components/ChoiceCardGroup';
import { Dialog } from '../components/Dialog';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { DividedList, DividedRow } from '../components/DividedList';
import { Divider } from '../components/Divider';
import { EmptyState } from '../components/EmptyState';
import { type Fact, FactList } from '../components/FactList';
import { KeyValue } from '../components/KeyValue';
import { Menu } from '../components/Menu';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { RadioGroup } from '../components/RadioGroup';
import { SegmentedControl } from '../components/SegmentedControl';
import { ServiceDrop } from '../components/ServiceDrop';
import { ServiceStack } from '../components/ServiceStack';
import { Skeleton } from '../components/Skeleton';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { Timeline, type TimelineDay } from '../components/Timeline';
import { createToasts, ToastRegion } from '../components/Toast';
import { AdminFrame, type AdminRole, adminHref, openScreen, screenMeta } from './frame';

const toasts = createToasts();
const done = (message: string) => toasts.show({ kind: 'success', message });

type Tab = 'overview' | 'timeline' | 'devices';
type Ask = 'access' | 'disable' | 'sessions' | 'role' | 'export' | 'delete';

const email = 'lea@example.com';

const identities = [
  { name: 'Google', mark: 'Go', color: 'mandarine', date: 'linked 2 Sep' },
  { name: 'Microsoft', mark: 'Ms', color: 'curacao', date: 'linked 9 Oct' },
] as const;

const services = [
  { name: 'GitHub', mark: 'Gh', color: 'cassis', account: 'lea-martin' },
  { name: 'Discord', mark: 'Di', color: 'curacao', account: 'Léa · Studio server' },
  { name: 'Google', mark: 'Go', color: 'mandarine', account: email },
  { name: 'Spotify', mark: 'Sp', color: 'pistache', account: 'lea.m' },
  { name: 'Twitch', mark: 'Tw', color: 'litchi', account: 'lea_live', isFailing: true },
] as const;

const drop = (mark: string) => ({ id: mark, mark });

const areas = [
  {
    name: 'Release published',
    detail: 'Last run 14:32',
    marks: ['Gh', 'Di', 'Gm', 'Gc', 'Td'],
    isPaused: false,
  },
  { name: 'Issue triage', detail: 'Last run 14:20', marks: ['Gh', 'Di'], isPaused: false },
  { name: 'Twitch live', detail: 'Twitch to reconnect', marks: ['Tw', 'Di'], isPaused: true },
  {
    name: 'My artist of the moment',
    detail: 'Created yesterday',
    marks: ['Sp', 'Di'],
    isPaused: false,
  },
];

const roleChoices = [
  { id: 'User', label: 'User', description: 'No access to the back-office.' },
  {
    id: 'Read only',
    label: 'Read only',
    description: 'Reads everything but GDPR and the team. No action.',
  },
  { id: 'Support', label: 'Support', description: 'Users, AREAs and runs.' },
  { id: 'Ops', label: 'Ops', description: 'Services, infrastructure and configuration.' },
  { id: 'Privacy', label: 'Privacy', description: 'GDPR requests.' },
  { id: 'Product', label: 'Product', description: 'Feature flags, beta and notifications.' },
  {
    id: 'Administrator',
    label: 'Administrator',
    description: 'Everything, role management included.',
  },
];

const never: readonly Fact[] = [
  { icon: Lock, text: 'See or change their password and second step' },
  { icon: Lock, text: 'See the access tokens of their services' },
  { icon: Lock, text: 'Change their email, delete their account' },
  { icon: Lock, text: 'Send a message or run an AREA in their place' },
];

const events: readonly (TimelineDay['events'][number] & { day: string; kind: string })[] = [
  {
    day: 'Today',
    kind: 'failed',
    id: '1',
    icon: CircleAlert,
    tone: 'grenadine',
    title: 'Failed run: Twitch live',
    text: 'Twitch refused the call: expired token. No more attempt planned.',
    time: '09:38',
    author: 'System',
  },
  {
    day: 'Today',
    kind: 'sign-in',
    id: '2',
    icon: LogIn,
    title: 'Sign-in on the iOS app',
    text: 'iPhone 15 Pro · Paris',
    time: '09:12',
    author: 'User',
  },
  {
    day: 'Today',
    kind: 'team',
    id: '3',
    icon: FileText,
    tone: 'orgeat',
    title: 'Note added by Nadia Benali',
    text: '“Wrote to support: no longer receives the Twitch lives.”',
    time: '08:50',
    author: 'Team',
  },
  {
    day: 'Yesterday',
    kind: 'area',
    id: '4',
    icon: Layers,
    tone: 'curacao',
    title: 'AREA created: My artist of the moment',
    text: 'Spotify to Discord',
    time: '18:02',
    author: 'User',
  },
  {
    day: 'Yesterday',
    kind: 'team',
    id: '5',
    icon: Tag,
    tone: 'curacao',
    title: 'Tag “Beta” added by Yanis Kaci',
    text: 'Android widgets programme',
    time: '17:40',
    author: 'Team',
  },
  {
    day: 'Monday 14 December',
    kind: 'area',
    id: '6',
    icon: Unplug,
    tone: 'grenadine',
    title: 'Twitch to reconnect',
    text: 'The token expired; the AREA Twitch live paused itself.',
    time: '20:15',
    author: 'System',
  },
  {
    day: 'Monday 14 December',
    kind: 'gdpr',
    id: '7',
    icon: ShieldCheck,
    tone: 'pistache',
    title: 'GDPR request: export of their data',
    text: 'Finished on 15 December, sent by email',
    time: '11:00',
    author: 'User',
  },
  {
    day: '2 September 2026',
    kind: 'sign-in',
    id: '8',
    icon: UserPlus,
    tone: 'litchi',
    title: 'Sign-up on the web',
    text: `With Google · ${email}`,
    time: '10:04',
    author: 'User',
  },
];

const older: typeof events = [
  {
    day: '1 September 2026',
    kind: 'sign-in',
    id: '9',
    icon: Mail,
    title: 'Invitation opened',
    time: '21:14',
    author: 'User',
  },
];

const kinds = [
  { id: 'all', label: 'All' },
  { id: 'sign-in', label: 'Sign-ins' },
  { id: 'area', label: 'AREA' },
  { id: 'failed', label: 'Failed runs' },
  { id: 'gdpr', label: 'GDPR' },
  { id: 'team', label: 'Team' },
];

const initialSessions = [
  {
    id: 'web',
    icon: Monitor,
    title: 'Web · Firefox 146 · Paris',
    detail: 'Opened 12 Dec · active 3 min ago',
    isCurrent: true,
  },
  {
    id: 'ios',
    icon: Smartphone,
    title: 'iOS app · iPhone 15 Pro',
    detail: 'Opened 2 Sep · active 3 min ago',
  },
  {
    id: 'android',
    icon: TabletSmartphone,
    title: 'Android app · Pixel 8',
    detail: 'Opened 9 Oct · active 2 d ago',
  },
];

const tagTones = {
  Beta: 'curacao',
  'To watch': 'grenadine',
  Partner: 'pistache',
  VIP: 'litchi',
} as const;
type TagName = keyof typeof tagTones;

const pastAccesses = [
  {
    who: 'Camille Roux',
    role: 'Administrator',
    when: '12 Dec, 16:20 · With changes · approved by Yanis Kaci · SUP-2290',
    why: '“Fix the Discord step of Release published.”',
    summary: '18 min · 7 pages · 1 change',
  },
  {
    who: 'Nadia Benali',
    role: 'Support',
    when: '3 Nov, 11:05 · Read only · SUP-2104',
    why: '“Question about the run history.”',
    summary: '9 min · 4 pages · no change',
  },
];

const readerBanners: Partial<Record<AdminRole, { title: string; text: string }>> = {
  support: {
    title: 'Support role.',
    text: 'You see users, AREAs and runs, and you can act on them. What asks for another role stays visible, disabled, with the reason.',
  },
  readonly: {
    title: 'Read-only role.',
    text: 'You can read everything except GDPR and the team. No action is possible: they stay visible, disabled, with the reason.',
  },
};

interface ScreenProps {
  viewer?: AdminRole;
  data?: 'ready' | 'loading' | 'error';
  /** An account that has just signed up. */
  isNew?: boolean;
  initialTab?: Tab;
  initialAsk?: Ask;
  isDeletionAsked?: boolean;
  access?: 'none' | 'open' | 'ended';
  onNavigate?: (href: string) => void;
}

function User({
  viewer = 'admin',
  data = 'ready',
  isNew = false,
  initialTab = 'overview',
  initialAsk,
  isDeletionAsked = false,
  access: initialAccess = 'none',
  onNavigate,
}: ScreenProps) {
  const [status, setStatus] = useState(data);
  const [tab, setTab] = useState<Tab>(initialTab);
  const [ask, setAsk] = useState<Ask | null>(initialAsk ?? null);
  const [isDisabled, setDisabled] = useState(false);
  const [sessions, setSessions] = useState(initialSessions);
  const [proposedRole, setProposedRole] = useState<string | null>(null);
  const [isDeletionPending, setDeletionPending] = useState(isDeletionAsked);
  const [access, setAccess] = useState(initialAccess);
  const [tags, setTags] = useState<TagName[]>(isNew ? [] : ['Beta', 'To watch']);
  const [notes, setNotes] = useState(
    isNew
      ? []
      : [
          {
            text: 'Wrote to support: no longer receives the Twitch lives. I told them to reconnect Twitch from the app.',
            by: 'Nadia Benali · today 08:50',
          },
          {
            text: 'Partner of the creators programme. Contact: partnerships team.',
            by: 'Camille Roux · 3 Oct',
          },
        ],
  );
  const [note, setNote] = useState('');
  const [added, setAdded] = useState<typeof events>([]);
  const [kind, setKind] = useState('all');
  const [hasOlder, setOlder] = useState(false);

  // The fields of the dialogs, emptied when one closes.
  const [reason, setReason] = useState('');
  const [ticket, setTicket] = useState('');
  const [duration, setDuration] = useState('30 min');
  const [mode, setMode] = useState('read');
  const [newRole, setNewRole] = useState('Support');
  const [typed, setTyped] = useState('');
  const [isChecked, setChecked] = useState(false);

  const person = isNew
    ? {
        name: 'Inès Moreau',
        initials: 'IM',
        id: 'usr_9Wn2cX4',
        email: 'ines.m@example.com',
        seen: '8 min ago',
      }
    : { name: 'Léa Martin', initials: 'LM', id: 'usr_4Kq9mL2', email, seen: '3 min ago' };
  const writes = viewer === 'admin' || viewer === 'support';
  const isAdmin = viewer === 'admin';
  const canPrivacy = viewer === 'admin' || viewer === 'privacy';
  const openSessions = isDisabled ? [] : sessions;
  const banner = readerBanners[viewer];

  const close = () => {
    setAsk(null);
    setReason('');
    setTicket('');
    setTyped('');
    setChecked(false);
  };
  const log = (title: string) =>
    setAdded((now) => [
      {
        day: 'Today',
        kind: 'team',
        id: `new-${now.length}`,
        icon: ScrollText,
        tone: 'orgeat',
        title,
        time: '09:41',
        author: 'Team',
        ...(reason && { text: `“${reason}”` }),
      },
      ...now,
    ]);
  const finish = (message: string) => {
    log(message);
    done(message);
    close();
  };
  const go = (href: string) => (onNavigate ? onNavigate(href) : void openScreen(href));
  const navigate = (href: string) => {
    if (href === '?tab=timeline') setTab('timeline');
    else go(href);
  };

  /** A button that the role of the reader may not use says why. */
  const guarded = (allowed: boolean, why: string, button: (describedBy?: string) => ReactNode) =>
    allowed ? (
      button()
    ) : (
      <DisabledWithReason isFullWidth reason={why}>
        {(id) => button(id)}
      </DisabledWithReason>
    );
  const action = (
    label: string,
    icon: typeof Ban,
    onPress: () => void,
    allowed: boolean,
    why: string,
    variant: 'soft' | 'line' | 'danger' | 'primary' = 'soft',
  ) =>
    guarded(allowed, why, (describedBy) => (
      <Button
        label={label}
        icon={allowed ? icon : Lock}
        variant={variant}
        isFullWidth
        {...(describedBy === undefined
          ? { onPress }
          : { isDisabled: true, 'aria-describedby': describedBy })}
      />
    ));

  const writersOnly = 'Reserved to the Support and Administrator roles';
  const privacyOnly = 'Reserved to the Privacy role, through a GDPR request';

  const actions = (
    <Panel title="Actions">
      {isDisabled
        ? action(
            'Reactivate the account',
            RotateCcw,
            () => {
              setDisabled(false);
              log('Account reactivated');
              done('Account reactivated');
            },
            writes,
            writersOnly,
            'line',
          )
        : action('Disable the account', Ban, () => setAsk('disable'), writes, writersOnly, 'line')}
      {action(
        'Close every session',
        LogOut,
        () => setAsk('sessions'),
        writes && openSessions.length > 0,
        writes ? 'No open session' : writersOnly,
      )}
      {action(
        'Change the role',
        ShieldCheck,
        () => setAsk('role'),
        isAdmin && !proposedRole,
        isAdmin ? 'Already waiting for an approval' : 'Reserved to administrators',
      )}
      {action('Export their data', Download, () => setAsk('export'), canPrivacy, privacyOnly)}
      <Divider />
      {action(
        isDeletionPending ? 'Deletion proposed' : 'Delete the account',
        isDeletionPending ? Hourglass : Trash2,
        () => setAsk('delete'),
        canPrivacy && !isDeletionPending,
        isDeletionPending ? 'Already waiting for an approval' : privacyOnly,
        'danger',
      )}
      <Text variant="caption">
        Account access is read only by default, limited in time and told to the user by email. Their
        access tokens and password are never shown.
      </Text>
    </Panel>
  );

  const labels = (
    <Panel title="Tags">
      <div className="flex flex-wrap items-center gap-2">
        {tags.map((name) => (
          <Chip
            key={name}
            label={name}
            icon={Tag}
            tone={tagTones[name]}
            {...(writes && {
              removeLabel: `Remove the tag ${name}`,
              onRemove: () => setTags(tags.filter((other) => other !== name)),
            })}
          />
        ))}
        {writes && (
          <Menu
            trigger={<Button label="Add" icon={Plus} variant="soft" size="sm" />}
            items={(Object.keys(tagTones) as TagName[]).map((name) => ({
              id: name,
              label: name,
              isDisabled: tags.includes(name),
            }))}
            onAction={(name) => setTags([...tags, name as TagName])}
          />
        )}
      </div>
    </Panel>
  );

  const internalNotes = (
    <Panel title={`Internal notes · ${notes.length}`}>
      <Text variant="label" icon={EyeOff}>
        Never visible to the user.
      </Text>
      <DividedList label="Internal notes">
        {notes.map((entry) => (
          <DividedRow key={entry.text} isProse title={entry.text} subtitle={entry.by} />
        ))}
      </DividedList>
      {writes && (
        <>
          <TextField
            label="Add a note"
            placeholder="Visible to the team only"
            isMultiline
            value={note}
            onChange={setNote}
          />
          <Button
            label="Add the note"
            icon={Plus}
            variant="soft"
            isFullWidth
            isDisabled={!note.trim()}
            onPress={() => {
              setNotes([{ text: note.trim(), by: 'Camille Roux · now' }, ...notes]);
              setNote('');
              done('Note added');
            }}
          />
        </>
      )}
    </Panel>
  );

  const overview = (
    <>
      {access === 'open' && (
        <Banner
          tone="curacao"
          icon={Eye}
          title={`Session opened in a new tab · ${mode === 'read' ? 'read only' : 'with changes'}`}
          actions={
            <>
              <Button
                label="Back to the tab"
                icon={ExternalLink}
                variant="cassis"
                onPress={() => done('The tab of the session is in front')}
              />
              <Button
                label="End"
                icon={LogOut}
                variant="soft"
                onPress={() => {
                  setAccess('ended');
                  log('Access to the account ended');
                  done('Session ended · 14 min, no change');
                }}
              />
            </>
          }
        >
          Closes by itself at 10:28, in 24 min. Léa was told by email at 09:58.
        </Banner>
      )}
      {isDeletionPending && (
        <ApprovalCard
          title="Account deletion proposed"
          icon={Stamp}
          status={
            <StatusBadge kind="warn" icon={Hourglass} label="Waiting for a second administrator" />
          }
          summary={`The account of ${person.name}, their AREAs and their whole history are deleted once another administrator approves.`}
          meta="Proposed by you, just now · “GDPR deletion request, ticket SUP-2310”. You cannot approve your own request."
          actions={
            <>
              <Button
                label="Cancel my request"
                icon={X}
                variant="soft"
                onPress={() => {
                  setDeletionPending(false);
                  done('Request cancelled');
                }}
              />
              <Button
                label="See in Approvals"
                icon={Stamp}
                variant="soft"
                href={adminHref('approvals')}
              />
            </>
          }
        />
      )}
      {proposedRole && (
        <ApprovalCard
          title={`Change of role proposed: ${proposedRole}`}
          icon={ShieldCheck}
          status={
            <StatusBadge kind="warn" icon={Hourglass} label="Waiting for a second administrator" />
          }
          meta="Proposed by you, just now. Nothing changes until another administrator approves."
          actions={
            <Button
              label="Cancel my request"
              icon={X}
              variant="soft"
              onPress={() => setProposedRole(null)}
            />
          }
        />
      )}
      {access !== 'none' && (
        <Panel
          title={`Team access · ${access === 'open' ? 3 : 2}`}
          actions={
            <Button
              label="Audit log"
              icon={ScrollText}
              variant="soft"
              size="sm"
              href={adminHref('audit')}
            />
          }
        >
          <Text variant="label" icon={Mail}>
            Léa got an email at each opening.
          </Text>
          <DividedList label="Team access">
            {access === 'open' && (
              <DividedRow
                title="Nadia Benali · Support"
                subtitle="Today 09:58 · Read only · SUP-2318"
                trailing={<StatusBadge kind="ok" icon={Radio} label="Open · 24 min left" />}
              >
                <Text>“No longer receives the Twitch lives.”</Text>
              </DividedRow>
            )}
            {pastAccesses.map((entry) => (
              <DividedRow
                key={entry.when}
                title={`${entry.who} · ${entry.role}`}
                subtitle={entry.when}
                trailing={<Text variant="label">{entry.summary}</Text>}
              >
                <Text>{entry.why}</Text>
              </DividedRow>
            ))}
          </DividedList>
        </Panel>
      )}
      <Panel title="Identity">
        <div className="grid gap-4 xl:grid-cols-2">
          <KeyValue
            rows={[
              {
                label: 'Email',
                value: `${person.email} · ${isNew ? 'waiting for confirmation' : 'confirmed'}`,
              },
              { label: 'Language', value: 'French' },
              ...(isNew ? [] : [{ label: 'Time zone', value: 'Europe/Paris' }]),
              {
                label: 'Signed up',
                value: isNew ? 'Today 09:33, on Android' : '2 September 2026, on the web',
              },
              { label: 'Identifier', value: person.id },
            ]}
          />
          {!isNew && (
            <DividedList label="Linked identities">
              {identities.map((identity) => (
                <DividedRow
                  key={identity.name}
                  title={identity.name}
                  subtitle={email}
                  leading={<ServiceDrop mark={identity.mark} color={identity.color} />}
                  trailing={<Text variant="label">{identity.date}</Text>}
                />
              ))}
            </DividedList>
          )}
        </div>
      </Panel>
      <Panel title={`Connected services · ${isNew ? 0 : services.length}`}>
        {isNew ? (
          <Text variant="label">No service connected yet.</Text>
        ) : (
          <>
            <Text variant="label" icon={Lock}>
              Account names only. Access tokens are never shown, not even masked.
            </Text>
            <DividedList label="Connected services">
              {services.map((service) => (
                <DividedRow
                  key={service.name}
                  title={service.name}
                  subtitle={service.account}
                  leading={<ServiceDrop mark={service.mark} color={service.color} />}
                  {...('isFailing' in service && {
                    trailing: <StatusBadge kind="bad" icon={CircleAlert} label="Failing" />,
                  })}
                />
              ))}
            </DividedList>
          </>
        )}
      </Panel>
      {isNew ? (
        <EmptyState
          size="compact"
          title="No AREA"
          body={`${person.name} has just signed up and has created nothing yet. AREAs are created in the app, by their owner.`}
        />
      ) : (
        <Panel
          title={`AREA · ${areas.length}`}
          actions={
            <Button
              label="All their AREAs"
              icon={Layers}
              variant="soft"
              size="sm"
              href={adminHref('areas')}
            />
          }
        >
          <DividedList label="AREA">
            {areas.map((area) => (
              <DividedRow
                key={area.name}
                title={area.name}
                subtitle={area.detail}
                leading={
                  <ServiceStack
                    label={`Services of ${area.name}`}
                    services={area.marks.map(drop)}
                  />
                }
                trailing={
                  area.isPaused || isDisabled ? (
                    <StatusBadge kind="neutral" icon={CirclePause} label="Paused" />
                  ) : (
                    <StatusBadge kind="ok" icon={CircleCheck} label="Active" />
                  )
                }
              />
            ))}
          </DividedList>
        </Panel>
      )}
    </>
  );

  const all = [...added, ...events, ...(hasOlder ? older : [])];
  const shown = all.filter((event) => kind === 'all' || event.kind === kind);
  const days = [...new Set(shown.map((event) => event.day))].map((day) => ({
    id: day,
    label: day,
    events: shown.filter((event) => event.day === day),
  }));
  const timeline = (
    <Panel
      title="Timeline"
      actions={
        <Button
          label="Export"
          icon={Download}
          variant="soft"
          size="sm"
          onPress={() => done('Timeline downloaded')}
        />
      }
    >
      <SegmentedControl
        label="Kind of event"
        options={kinds.map((entry) => ({
          ...entry,
          count:
            entry.id === 'all' ? all.length : all.filter((event) => event.kind === entry.id).length,
        }))}
        selected={[kind]}
        onChange={([next]) => setKind(next ?? 'all')}
      />
      {days.length === 0 ? (
        <Text variant="label">No event of this kind.</Text>
      ) : (
        <Timeline days={days} />
      )}
      {!hasOlder && kind === 'all' && (
        <Button label="Show older events" variant="soft" onPress={() => setOlder(true)} />
      )}
    </Panel>
  );

  const devices = (
    <>
      <Panel title="Registered devices · 2">
        <Text variant="label">
          The devices that receive push notifications. The notification token is never shown.
        </Text>
        <DividedList label="Registered devices">
          <DividedRow
            title="iPhone 15 Pro · iOS 26.2"
            subtitle="App 1.4.0 · registered 2 Sep · seen 3 min ago"
            leading={<ServiceDrop mark="" icon={Smartphone} />}
            trailing={<StatusBadge kind="ok" icon={Bell} label="Notifications on" />}
          />
          <DividedRow
            title="Pixel 8 · Android 16"
            subtitle="App 1.4.0 · registered 9 Oct · seen 2 d ago"
            leading={<ServiceDrop mark="" icon={TabletSmartphone} />}
            trailing={<StatusBadge kind="neutral" icon={BellOff} label="Notifications off" />}
          />
        </DividedList>
      </Panel>
      <Panel
        title={`Open sessions · ${openSessions.length}`}
        {...(writes &&
          openSessions.length > 0 && {
            actions: (
              <Button
                label="Close every session"
                icon={LogOut}
                onPress={() => setAsk('sessions')}
              />
            ),
          })}
      >
        {openSessions.length === 0 ? (
          <Text variant="label">No open session.</Text>
        ) : (
          <DividedList label="Open sessions">
            {openSessions.map((session) => (
              <DividedRow
                key={session.id}
                title={session.title}
                subtitle={session.detail}
                leading={<ServiceDrop mark="" icon={session.icon} />}
                {...(session.isCurrent && {
                  trailing: <StatusBadge kind="ok" icon={CircleDot} label="In use now" />,
                })}
              />
            ))}
          </DividedList>
        )}
      </Panel>
    </>
  );

  const columns = (content: ReactNode) => (
    <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_360px]">
      <div className="flex min-w-0 flex-col gap-4">{content}</div>
      <div className="flex min-w-0 flex-col gap-4">
        {tab !== 'timeline' && actions}
        {tab !== 'devices' && labels}
        {tab !== 'devices' && internalNotes}
      </div>
    </div>
  );

  const audit = (what: string) => (
    <Text
      variant="caption"
      icon={ScrollText}
    >{`Written to the audit log: Camille Roux, ${what}, now, the reason.`}</Text>
  );
  const why = (label: string) => (
    <TextField label={label} isMultiline value={reason} onChange={setReason} />
  );
  const dialog = (title: string, confirm: ReactNode) => ({
    title,
    isOpen: true,
    onOpenChange: close,
    actions: (
      <>
        <Button label="Cancel" variant="soft" onPress={close} />
        {confirm}
      </>
    ),
  });

  return (
    <AdminFrame
      current="users"
      viewer={viewer}
      onNavigate={navigate}
      onCommand={(id) => {
        if (id === 'action-disable') setAsk('disable');
        else if (id === 'action-sessions') setAsk('sessions');
        else return false;
        return true;
      }}
    >
      {banner && (
        <Banner icon={UserCog}>
          <b>{banner.title}</b> {banner.text}
        </Banner>
      )}
      {status === 'error' && (
        <EmptyState
          icon={TriangleAlert}
          title={`The record of ${person.name} could not be loaded`}
          body="The admin server did not answer (error 503). Nothing was changed."
          lead="Reference: adm-p4r7w"
          action={<Button label="Try again" icon={RotateCw} onPress={() => setStatus('ready')} />}
        />
      )}
      {status === 'loading' ? (
        <>
          <p role="status" className="sr-only">
            Loading the record
          </p>
          <Skeleton rows={3} height="row" />
          <Skeleton rows={8} height="item" />
        </>
      ) : (
        <>
          <PageHeader
            title={person.name}
            back={{ href: adminHref('users'), label: 'Users' }}
            leading={<Avatar initials={person.initials} color="litchi" size="xl" />}
            meta={
              <>
                <StatusBadge kind="neutral" icon={UserIcon} label="User" />
                {isDisabled ? (
                  <StatusBadge kind="neutral" icon={Ban} label="Disabled" />
                ) : isNew ? (
                  <StatusBadge kind="warn" icon={Mail} label="Email not confirmed" />
                ) : (
                  <StatusBadge kind="ok" icon={CircleCheck} label="Active" />
                )}
                {tags.map((name) => (
                  <Chip key={name} label={name} icon={Tag} tone={tagTones[name]} />
                ))}
                <span className="w-full">{`${person.id} · last activity ${person.seen}`}</span>
              </>
            }
            actions={
              status === 'error' ? undefined : (
                <>
                  {guarded(writes, writersOnly, (describedBy) => (
                    <Button
                      label="Access the account"
                      icon={Eye}
                      variant="soft"
                      {...(describedBy === undefined
                        ? { onPress: () => setAsk('access'), isDisabled: isDisabled }
                        : { isDisabled: true, 'aria-describedby': describedBy })}
                    />
                  ))}
                  {guarded(writes, writersOnly, (describedBy) => (
                    <Button
                      label="Send a notification"
                      icon={Bell}
                      {...(describedBy === undefined
                        ? { onPress: () => go(adminHref('notifications')) }
                        : { isDisabled: true, 'aria-describedby': describedBy })}
                    />
                  ))}
                </>
              )
            }
          />
          {status === 'ready' && (
            <Tabs
              label="Parts of the record"
              variant="pills"
              selected={tab}
              onChange={(id) => setTab(id as Tab)}
              items={[
                { id: 'overview', label: 'Overview', content: columns(overview) },
                {
                  id: 'timeline',
                  label: 'Timeline',
                  count: all.length,
                  content: columns(timeline),
                },
                {
                  id: 'devices',
                  label: 'Devices and sessions',
                  count: 2 + openSessions.length,
                  content: columns(devices),
                },
              ]}
            />
          )}
        </>
      )}

      {ask === 'access' && (
        <Dialog
          {...dialog(
            `Access the account of ${person.name}`,
            <Button
              label={mode === 'read' ? 'Open read only' : 'Ask for approval'}
              onPress={() => {
                if (!reason.trim() || !ticket.trim()) {
                  setChecked(true);
                  return;
                }
                if (mode === 'read') {
                  setAccess('open');
                  setTab('overview');
                  finish('Access to the account opened, read only');
                } else finish('Access with changes asked: another administrator approves it first');
              }}
            />,
          )}
          icon={Eye}
          color="curacao"
          size="md"
        >
          <FactList
            facts={[
              {
                icon: Mail,
                text: 'Léa gets an email at once: your first name, the reason, the duration.',
              },
              {
                icon: AppWindow,
                text: 'A banner stays for the whole session, with the time left.',
              },
              {
                icon: ScrollText,
                text: 'Each page opened is written to the audit log and to their record.',
              },
            ]}
          />
          <TextField
            label="Reason · required, sent to Léa"
            isMultiline
            value={reason}
            onChange={setReason}
            {...(isChecked &&
              !reason.trim() && {
                error: 'Write why you open this account. Léa reads it in the email.',
              })}
          />
          <TextField
            label="Support ticket · required"
            icon={Ticket}
            value={ticket}
            onChange={setTicket}
            {...(isChecked && !ticket.trim() && { error: 'Give the ticket, such as SUP-2318.' })}
          />
          <SegmentedControl
            label="Duration"
            isLabelVisible
            options={['15 min', '30 min', '1 h'].map((id) => ({ id, label: id }))}
            selected={[duration]}
            onChange={([next]) => next && setDuration(next)}
          />
          <Text variant="caption">
            The session closes by itself at the end, even with the tab left open.
          </Text>
          <ChoiceCardGroup
            label="What you may do"
            value={mode}
            onChange={setMode}
            choices={[
              {
                id: 'read',
                icon: Eye,
                title: 'Read only',
                description: 'You see their AREAs, history and settings. Nothing moves.',
              },
              {
                id: 'write',
                icon: Pencil,
                title: 'With changes',
                description: 'Pause, run again, fix a step. Another administrator approves first.',
              },
            ]}
          />
          <Text variant="label">Never possible, whatever the mode</Text>
          <FactList facts={never} />
          {audit('access to the account, reason and ticket')}
        </Dialog>
      )}
      {ask === 'disable' && (
        <Dialog
          {...dialog(
            `Disable ${person.name}?`,
            <Button
              label="Disable the account"
              onPress={() => {
                setDisabled(true);
                finish('Account disabled');
              }}
            />,
          )}
          icon={TriangleAlert}
          color="grenadine"
          size="md"
          isDanger
        >
          <FactList
            facts={[
              { icon: Ban, text: `${person.name} can no longer sign in, on the web or on mobile.` },
              { icon: LogOut, text: `Their ${sessions.length} open sessions are closed.` },
              { icon: CirclePause, text: '3 active AREAs are paused. The 4th one already is.' },
              { icon: RotateCw, text: 'Nothing is deleted: the account can be reactivated.' },
            ]}
          />
          {why('Reason (optional)')}
          {audit('this action')}
        </Dialog>
      )}
      {ask === 'sessions' && (
        <Dialog
          {...dialog(
            `Close the ${sessions.length} sessions?`,
            <Button
              label={`Close the ${sessions.length} sessions`}
              onPress={() => {
                setSessions([]);
                finish('Every session closed');
              }}
            />,
          )}
          icon={LogOut}
          size="md"
        >
          <FactList
            facts={[
              {
                icon: LogOut,
                text: `${person.name} is signed out of the web, the iOS app and the Android app.`,
              },
              {
                icon: KeyRound,
                text: 'They have to sign in again; the account and AREAs do not change.',
              },
              { icon: Bell, text: 'Their devices keep receiving notifications.' },
            ]}
          />
          {why('Reason (optional)')}
          {audit('this action')}
        </Dialog>
      )}
      {ask === 'role' && (
        <Dialog
          {...dialog(
            `Change the role of ${person.name}?`,
            <Button
              label="Propose the change"
              isDisabled={newRole === 'User'}
              onPress={() => {
                setProposedRole(newRole);
                setTab('overview');
                finish(`Role ${newRole} proposed`);
              }}
            />,
          )}
          icon={ShieldCheck}
          color="grenadine"
          size="md"
        >
          <FactList
            facts={[
              {
                icon: ShieldCheck,
                text: `User → ${newRole}: ${roleChoices.find((entry) => entry.id === newRole)?.description}`,
              },
              {
                icon: KeyRound,
                text: 'A second verification step is asked at their first sign-in.',
              },
            ]}
          />
          <RadioGroup
            label="New role"
            options={roleChoices}
            value={newRole}
            onChange={setNewRole}
          />
          <Banner icon={Stamp}>
            Two-person approval: nothing is applied until another administrator approves. You are
            told.
          </Banner>
          {why('Reason (optional)')}
          {audit('this action')}
        </Dialog>
      )}
      {ask === 'export' && (
        <Dialog
          {...dialog(
            `Export the data of ${person.name}?`,
            <Button label="Prepare the export" onPress={() => finish('Export being prepared')} />,
          )}
          icon={FileDown}
          color="grenadine"
          size="md"
        >
          <FactList
            facts={[
              {
                icon: FileDown,
                text: 'An archive of the account, the AREAs and the history is prepared. No token, no password.',
              },
              {
                icon: Mail,
                text: `It is emailed to ${person.email}, with a link valid for 7 days.`,
              },
              {
                icon: ShieldCheck,
                text: 'A GDPR “export” request is created and followed until it is sent.',
              },
            ]}
          />
          {why('Reason (optional)')}
          {audit('this action')}
        </Dialog>
      )}
      {ask === 'delete' && (
        <Dialog
          {...dialog(
            `Delete the account of ${person.name}?`,
            <Button
              label="Propose the deletion"
              variant="danger"
              isDisabled={typed !== person.email}
              onPress={() => {
                setDeletionPending(true);
                setTab('overview');
                finish('Deletion proposed');
              }}
            />,
          )}
          icon={TriangleAlert}
          size="md"
          isDanger
        >
          <FactList
            facts={[
              { icon: Trash2, text: 'The account, its 4 AREAs and its 1,204 runs are deleted.' },
              {
                icon: Unplug,
                text: 'Its 5 services are disconnected at the providers; its 2 devices are forgotten.',
              },
              { icon: Mail, text: 'They get an email that confirms the deletion.' },
              { icon: TriangleAlert, text: 'Cannot be undone once approved.' },
            ]}
          />
          <Banner icon={Stamp}>
            Two-person approval: nothing is applied until another administrator approves. You are
            told.
          </Banner>
          {why('Reason (optional)')}
          <TextField
            label={`To confirm, type “${person.email}”`}
            hint="The button works once the address is exact."
            value={typed}
            onChange={setTyped}
          />
          {audit('this action')}
        </Dialog>
      )}
      <ToastRegion toasts={toasts} label="Notifications" closeLabel="Close" />
    </AdminFrame>
  );
}

const meta: Meta = { title: 'Back-office/Screens/User', ...screenMeta };

export default meta;

export const Default: StoryObj<ScreenProps> = { render: (args) => <User {...args} /> };
export const TimelineTab: StoryObj = { render: () => <User initialTab="timeline" /> };
export const DevicesTab: StoryObj = { render: () => <User initialTab="devices" /> };
export const AccessDialog: StoryObj = { render: () => <User initialAsk="access" /> };
export const AccessOpen: StoryObj = { render: () => <User access="open" /> };
export const AccessEnded: StoryObj = { render: () => <User access="ended" /> };
export const DeletionPending: StoryObj = { render: () => <User isDeletionAsked /> };
export const NewAccount: StoryObj = { render: () => <User isNew /> };
export const Loading: StoryObj = { render: () => <User data="loading" /> };
export const Failed: StoryObj = { render: () => <User data="error" /> };
export const Support: StoryObj = { render: () => <User viewer="support" /> };
export const ReadOnly: StoryObj = { render: () => <User viewer="readonly" /> };
