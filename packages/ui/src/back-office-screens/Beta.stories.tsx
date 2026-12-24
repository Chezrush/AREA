import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Bell,
  Check,
  CircleDot,
  CirclePlay,
  Eye,
  Flag,
  FlaskConical,
  Mail,
  MailPlus,
  Plus,
  Smartphone,
  ToggleRight,
  TriangleAlert,
  Upload,
  Users,
  X,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { CardGrid } from '../components/CardGrid';
import { Chip } from '../components/Chip';
import { CopyField } from '../components/CopyField';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { Heading } from '../components/Heading';
import { Identity } from '../components/Identity';
import { KeyValue } from '../components/KeyValue';
import { Link } from '../components/Link';
import { Meter } from '../components/Meter';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { ScreenshotThumb } from '../components/ScreenshotThumb';
import { SearchField } from '../components/SearchField';
import { Select } from '../components/Select';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { AdminFrame, adminHref, openScreen, screenMeta } from './frame';
import {
  LoadError,
  matches,
  NotInRole,
  paginate,
  RoleBanner,
  sorted,
  useSlash,
  useToasts,
  useView,
  type View,
} from './list-kit';
import { atWidth, ConfirmDialog, LoadingCards } from './screen-kit';

interface Programme {
  id: string;
  name: string;
  platform: string;
  body: string;
  testers: number;
  seats: number;
  dates: string;
  flag: string;
  isOver?: boolean;
}

const programmes: readonly Programme[] = [
  {
    id: 'builder',
    name: 'New builder',
    platform: 'Web',
    body: 'The one-column builder, before everyone.',
    testers: 300,
    seats: 500,
    dates: '1 Dec → 31 Jan',
    flag: 'new-builder',
  },
  {
    id: 'widgets',
    name: 'Mobile widgets',
    platform: 'iOS and Android',
    body: 'Home screen widgets and live activities.',
    testers: 220,
    seats: 250,
    dates: '14 Dec → 15 Feb',
    flag: 'mobile-widgets',
  },
  {
    id: 'live',
    name: 'Live activities',
    platform: 'iOS',
    body: 'Follow a run from the lock screen.',
    testers: 412,
    seats: 400,
    dates: 'Ended on 30 Nov',
    flag: 'live-activities',
    isOver: true,
  },
];

interface Tester {
  id: string;
  name: string;
  email: string;
  cohort: 'iOS' | 'Android';
  state: 'active' | 'invited';
  device: string;
  version: string;
}

const named: readonly Tester[] = [
  {
    id: 'lea',
    name: 'Léa Martin',
    email: 'lea@example.com',
    cohort: 'iOS',
    state: 'active',
    device: 'iPhone 15 Pro · 1.5.0 b3',
    version: '1.5.0 (b3)',
  },
  {
    id: 'malik',
    name: 'Malik Diallo',
    email: 'malik@example.com',
    cohort: 'Android',
    state: 'active',
    device: 'Pixel 8 · 1.5.0 b3',
    version: '1.5.0-beta.3',
  },
  {
    id: 'emma',
    name: 'Emma Girard',
    email: 'emma.g@example.com',
    cohort: 'Android',
    state: 'active',
    device: 'Galaxy S24 · 1.5.0 b2',
    version: '1.5.0-beta.2',
  },
  {
    id: 'jules',
    name: 'Jules Petit',
    email: 'jules.p@example.com',
    cohort: 'iOS',
    state: 'invited',
    device: 'Invited on 18 Dec',
    version: '—',
  },
  {
    id: 'sarah',
    name: 'Sarah Cohen',
    email: 'sarah.cohen@example.com',
    cohort: 'iOS',
    state: 'active',
    device: 'iPhone 13 · 1.5.0 b3',
    version: '1.5.0 (b3)',
  },
];

// Enough testers to turn the pages.
const everyone: readonly Tester[] = [
  ...named,
  ...Array.from({ length: 215 }, (_, index): Tester => {
    const cohort = index % 2 === 0 ? 'iOS' : 'Android';
    return {
      id: `tester-${index}`,
      name: `Tester ${index + 6}`,
      email: `tester${index + 6}@example.com`,
      cohort,
      state: 'active',
      device: cohort === 'iOS' ? 'iPhone 14 · 1.5.0 b3' : 'Pixel 7 · 1.5.0 b3',
      version: cohort === 'iOS' ? '1.5.0 (b3)' : '1.5.0-beta.3',
    };
  }),
];

const feedback = [
  {
    id: 'f1',
    text: 'The "Day summary" widget stays at 0 after midnight.',
    author: 'Malik Diallo',
    device: 'Pixel 8 · Android 16',
    version: '1.5.0-beta.3',
    platform: 'Android',
    state: 'new',
    ticket: '',
  },
  {
    id: 'f2',
    text: 'The switch widget takes 3 s to change state.',
    author: 'Léa Martin',
    device: 'iPhone 15 Pro · iOS 26.2',
    version: '1.5.0 (b3)',
    platform: 'iOS',
    state: 'read',
    ticket: 'KAN-413',
  },
  {
    id: 'f3',
    text: 'Well done for the tinted mode, it is readable.',
    author: 'Sarah Cohen',
    device: 'iPhone 13 · iOS 26.1',
    version: '1.5.0 (b3)',
    platform: 'iOS',
    state: 'done',
    ticket: 'KAN-414',
  },
  {
    id: 'f4',
    text: 'Crash when opening from the widget.',
    author: 'Emma Girard',
    device: 'Galaxy S24 · Android 15',
    version: '1.5.0-beta.2',
    platform: 'Android',
    state: 'done',
    ticket: 'KAN-415',
  },
];

const feedbackStates = {
  new: <StatusBadge kind="ok" icon={CircleDot} label="New" />,
  read: <StatusBadge kind="neutral" icon={Eye} label="Read" />,
  done: <StatusBadge kind="ok" icon={Check} label="Handled" />,
};

const initials = (name: string) =>
  name
    .split(' ')
    .map((word) => word[0])
    .join('')
    .slice(0, 2)
    .toUpperCase();

const person = (tester: Tester) => (
  <Identity
    leading={<Avatar initials={initials(tester.name)} />}
    name={tester.name}
    detail={tester.email}
  />
);

function ProgrammeView({
  programme,
  initialTab,
  isInviting: initiallyInviting,
}: {
  programme: Programme;
  initialTab: string;
  isInviting: boolean;
}) {
  const [tab, setTab] = useState(initialTab);
  const [testers, setTesters] = useState(everyone);
  const [cohorts, setCohorts] = useState(['iOS', 'Android']);
  const [candidates, setCandidates] = useState([
    {
      id: 'theo',
      name: 'Théo Lambert',
      email: 'theo@example.com',
      word: '"I have a Pixel 7 and use widgets every day."',
    },
    {
      id: 'ines',
      name: 'Inès Moreau',
      email: 'ines.m@example.com',
      word: '"Curious to test on iPad."',
    },
  ]);
  const [isInviting, setInviting] = useState(initiallyInviting);
  const [emails, setEmails] = useState('theo@example.com\nines.m@example.com\nyanis.r@example.com');
  const [cohort, setCohort] = useState('Android');
  const [publishing, setPublishing] = useState<'iOS' | 'Android'>();
  const [versions, setVersions] = useState({ iOS: '1.5.0 (b3)', Android: '1.5.0-beta.3' });
  const [tickets, setTickets] = useState<Record<string, string>>({});
  const [query, setQuery] = useState('');
  const [state, setState] = useState('');
  const [platform, setPlatform] = useState('');
  const [version, setVersion] = useState('');
  const [sort, setSort] = useState<Sort>({ key: 'name', direction: 'ascending' });
  const [page, setPage] = useState(0);
  const [installPage, setInstallPage] = useState(0);
  const { say, region } = useToasts();
  useSlash();
  const lines = emails
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.includes('@'));

  const testerList = paginate(
    sorted(testers, sort, (tester, key) =>
      key === 'name' ? testers.indexOf(tester) : String(tester[key as keyof Tester]),
    ),
    page,
    setPage,
    { size: 5, noun: 'testers' },
  );
  const installs = paginate(
    testers.filter((tester) => tester.state === 'active'),
    installPage,
    setInstallPage,
    { size: 3, noun: 'installations' },
  );
  const found = feedback.filter(
    (item) =>
      matches(`${item.text} ${item.author}`, query) &&
      (!state || item.state === state) &&
      (!platform || item.platform === platform) &&
      (!version || item.version === version),
  );

  const decide = (id: string, isAccepted: boolean) => {
    const candidate = candidates.find((item) => item.id === id);
    setCandidates((all) => all.filter((item) => item.id !== id));
    if (isAccepted && candidate)
      setTesters((all) => [
        {
          id,
          name: candidate.name,
          email: candidate.email,
          cohort: 'Android',
          state: 'invited',
          device: 'Invited now',
          version: '—',
        },
        ...all,
      ]);
    say(isAccepted ? `${candidate?.name} accepted` : `${candidate?.name} refused`);
  };

  const distribution = (
    os: 'iOS' | 'Android',
    installed: number,
    total: number,
    link: string,
    channel: string,
  ) => (
    <Panel
      title={os}
      leading={<StatusBadge kind="ok" icon={Check} label="Available" />}
      subtitle={channel}
    >
      <KeyValue rows={[{ label: 'Current version', value: versions[os] }]} />
      <CopyField label="Install link" value={link} copyLabel="Copy" copiedLabel="Copied" />
      <Meter
        label="Installed by"
        value={installed}
        max={total}
        valueLabel={`${installed} testers out of ${total}`}
      />
      <Button
        label={`Publish a new ${os} version`}
        icon={Upload}
        size="sm"
        onPress={() => setPublishing(os)}
      />
      <Button
        label={`Remind those without it on ${os}`}
        icon={Bell}
        variant="soft"
        size="sm"
        onPress={() => say(`Reminder sent to ${total - installed} testers`)}
      />
    </Panel>
  );

  return (
    <>
      <PageHeader
        title={programme.name}
        back={{ href: adminHref('beta'), label: 'Beta' }}
        intro={`${programme.dates} · ${testers.length} testers out of ${programme.seats} seats · turns on the flag ${programme.flag}`}
        actions={
          <Button
            label="Invite testers"
            icon={MailPlus}
            size="sm"
            onPress={() => setInviting(true)}
          />
        }
      />
      <Tabs
        label="Programme"
        selected={tab}
        onChange={setTab}
        items={[
          {
            id: 'testers',
            label: 'Testers',
            count: testers.length,
            content: (
              <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-5 min-[1100px]:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                <div className="flex min-w-0 flex-col gap-5">
                  <Panel title="Cohorts">
                    <div className="flex flex-wrap items-center gap-2">
                      {cohorts.map((name, index) => (
                        <Chip
                          key={name}
                          label={`Cohort ${name} · ${testers.filter((tester) => tester.cohort === name).length}`}
                          icon={Users}
                          tone={index % 2 === 0 ? 'curacao' : 'pistache'}
                        />
                      ))}
                      <Button
                        label="New cohort"
                        icon={Plus}
                        variant="soft"
                        size="sm"
                        onPress={() => setCohorts((all) => [...all, `Group ${all.length + 1}`])}
                      />
                    </div>
                  </Panel>
                  <Panel title={`Applications · ${candidates.length}`}>
                    {candidates.length === 0 ? (
                      <Text tone="muted">No application waits.</Text>
                    ) : (
                      <DividedList>
                        {candidates.map((candidate) => (
                          <DividedRow
                            key={candidate.id}
                            leading={<Avatar initials={initials(candidate.name)} />}
                            title={candidate.name}
                            subtitle={`${candidate.email} · ${candidate.word}`}
                            trailing={
                              <span className="flex flex-wrap gap-2">
                                <Button
                                  label="Refuse"
                                  icon={X}
                                  variant="soft"
                                  size="sm"
                                  onPress={() => decide(candidate.id, false)}
                                />
                                <Button
                                  label="Accept"
                                  icon={Check}
                                  size="sm"
                                  onPress={() => decide(candidate.id, true)}
                                />
                              </span>
                            }
                          />
                        ))}
                      </DividedList>
                    )}
                  </Panel>
                  <Heading level={2} size="section">
                    Testers · {testers.length}
                  </Heading>
                  <DataTable
                    label="Testers"
                    emptyLabel="No tester yet."
                    sort={sort}
                    onSortChange={setSort}
                    columns={[
                      { key: 'name', label: 'Tester', isSortable: true },
                      { key: 'cohort', label: 'Cohort', isSortable: true, isHiddenOnSmall: true },
                      { key: 'state', label: 'State', isSortable: true },
                      {
                        key: 'device',
                        label: 'Device and version',
                        isSortable: true,
                        isHiddenOnSmall: true,
                      },
                    ]}
                    rows={testerList.shown.map((tester) => ({
                      id: tester.id,
                      cells: {
                        name: person(tester),
                        cohort: tester.cohort,
                        state:
                          tester.state === 'active' ? (
                            <StatusBadge kind="ok" icon={Check} label="Active" />
                          ) : (
                            <StatusBadge kind="warn" icon={Mail} label="Invitation sent" />
                          ),
                        device: tester.device,
                      },
                    }))}
                    footer={testerList.footer}
                  />
                </div>
                <div className="flex flex-col gap-5">
                  <Panel title="The programme">
                    <KeyValue
                      rows={[
                        {
                          label: 'Goal',
                          value:
                            'Know whether widgets make people open the app less often, not more.',
                        },
                        { label: 'Measure', value: 'Feedback of testers, app openings per day' },
                        { label: 'Dates', value: programme.dates },
                        { label: 'Seats', value: `${testers.length} / ${programme.seats}` },
                      ]}
                    />
                  </Panel>
                  <Panel title="Flags turned on">
                    <DividedList>
                      <DividedRow
                        title={<Link href={adminHref('flags')}>{programme.name}</Link>}
                        subtitle="iOS and Android cohorts of this programme"
                        trailing={<StatusBadge kind="ok" icon={ToggleRight} label="On" />}
                      />
                    </DividedList>
                  </Panel>
                </div>
              </div>
            ),
          },
          {
            id: 'distribution',
            label: 'Distribution',
            content: (
              <div className="flex flex-col gap-5">
                <div className="grid gap-5 min-[900px]:grid-cols-2">
                  {distribution(
                    'iOS',
                    104,
                    120,
                    'testflight.apple.com/join/[CODE]',
                    `TestFlight, group "${programme.name}"`,
                  )}
                  {distribution(
                    'Android',
                    82,
                    100,
                    'beta.area.example/android/1.5.0-beta.3.apk',
                    'Test APK, signed',
                  )}
                </div>
                <Heading level={2} size="section">
                  Who installed it
                </Heading>
                <DataTable
                  label="Installations"
                  emptyLabel="Nobody installed it yet."
                  columns={[
                    { key: 'name', label: 'Tester' },
                    { key: 'platform', label: 'Platform' },
                    { key: 'version', label: 'Installed version', isHiddenOnSmall: true },
                  ]}
                  rows={installs.shown.map((tester) => ({
                    id: tester.id,
                    cells: {
                      name: person(tester),
                      platform: tester.cohort,
                      version: (
                        <span className="inline-flex flex-wrap items-center gap-2">
                          {tester.version}
                          {tester.version.endsWith('beta.2') && (
                            <StatusBadge kind="warn" icon={TriangleAlert} label="Old" />
                          )}
                        </span>
                      ),
                    },
                  }))}
                  footer={installs.footer}
                />
              </div>
            ),
          },
          {
            id: 'feedback',
            label: 'Feedback',
            count: feedback.length,
            content: (
              <div className="flex flex-col gap-4">
                <FilterBar label="Filter the feedback">
                  <SearchField
                    label="Search the feedback"
                    clearLabel="Clear the search"
                    placeholder="Text of the feedback"
                    shortcut="/"
                    value={query}
                    onChange={setQuery}
                  />
                  <FilterSelect
                    label="State"
                    value={state}
                    onChange={setState}
                    isActive={state !== ''}
                    options={[
                      { id: '', label: 'All' },
                      { id: 'new', label: 'New' },
                      { id: 'read', label: 'Read' },
                      { id: 'done', label: 'Handled' },
                    ]}
                  />
                  <FilterSelect
                    label="Platform"
                    value={platform}
                    onChange={setPlatform}
                    isActive={platform !== ''}
                    options={[
                      { id: '', label: 'All' },
                      { id: 'iOS', label: 'iOS' },
                      { id: 'Android', label: 'Android' },
                    ]}
                  />
                  <FilterSelect
                    label="Version"
                    value={version}
                    onChange={setVersion}
                    isActive={version !== ''}
                    options={[
                      { id: '', label: 'All' },
                      ...[...new Set(feedback.map((item) => item.version))].map((id) => ({
                        id,
                        label: id,
                      })),
                    ]}
                  />
                </FilterBar>
                <DataTable
                  label="Feedback"
                  emptyLabel="No feedback matches these filters."
                  columns={[
                    { key: 'shot', label: 'Screenshot', isHiddenOnSmall: true },
                    { key: 'text', label: 'Feedback' },
                    { key: 'device', label: 'Device and version', isHiddenOnMedium: true },
                    { key: 'state', label: 'State', isHiddenOnSmall: true },
                    { key: 'ticket', label: 'Ticket' },
                  ]}
                  rows={found.map((item) => {
                    const ticket = tickets[item.id] ?? item.ticket;
                    return {
                      id: item.id,
                      cells: {
                        shot: <ScreenshotThumb label={`Screenshot of ${item.author}`} />,
                        text: <Identity name={item.text} detail={item.author} />,
                        device: <Identity name={item.device} detail={item.version} />,
                        state: feedbackStates[item.state as keyof typeof feedbackStates],
                        ticket: ticket ? (
                          <Link href={`https://kanban.example.com/${ticket}`}>{ticket}</Link>
                        ) : (
                          <Button
                            label="Create a ticket"
                            icon={Plus}
                            variant="soft"
                            size="sm"
                            onPress={() => {
                              setTickets((all) => ({ ...all, [item.id]: 'KAN-416' }));
                              say('Ticket KAN-416 created');
                            }}
                          />
                        ),
                      },
                    };
                  })}
                />
              </div>
            ),
          },
        ]}
      />
      <Dialog
        isOpen={isInviting}
        onOpenChange={setInviting}
        title="Invite testers"
        icon={MailPlus}
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setInviting(false)} />
            <Button
              label={`Send ${lines.length} invitation${lines.length === 1 ? '' : 's'}`}
              size="sm"
              isDisabled={lines.length === 0}
              onPress={() => {
                setTesters((all) => [
                  ...lines.map(
                    (email, index): Tester => ({
                      id: `invite-${all.length}-${index}`,
                      name: email.split('@')[0] ?? email,
                      email,
                      cohort: cohort as Tester['cohort'],
                      state: 'invited',
                      device: 'Invited now',
                      version: '—',
                    }),
                  ),
                  ...all,
                ]);
                setInviting(false);
                say(`${lines.length} invitations sent`);
              }}
            />
          </>
        }
      >
        <Text>
          They join the {cohort} cohort when they accept, and the flag "{programme.name}" turns on
          for them.
        </Text>
        <TextField label="E-mails, one per line" isMultiline value={emails} onChange={setEmails} />
        <Select
          label="Cohort"
          icon={Users}
          placeholder="Choose"
          value={cohort}
          onChange={setCohort}
          options={[
            { id: 'iOS', label: 'iOS cohort' },
            { id: 'Android', label: 'Android cohort' },
          ]}
        />
      </Dialog>
      {publishing && (
        <ConfirmDialog
          title={`Publish a new ${publishing} version?`}
          icon={Upload}
          confirmLabel="Publish"
          reason="none"
          facts={[
            { icon: Smartphone, text: 'Testers of this platform are told and can install it.' },
          ]}
          onClose={() => setPublishing(undefined)}
          onConfirm={() => {
            setVersions((all) => ({
              ...all,
              [publishing]: publishing === 'iOS' ? '1.5.0 (b4)' : '1.5.0-beta.4',
            }));
            setPublishing(undefined);
            say('New version published');
          }}
        />
      )}
      {region}
    </>
  );
}

interface BetaProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialProgramme?: string;
  initialTab?: 'testers' | 'distribution' | 'feedback';
  isInviting?: boolean;
}

function BetaScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialProgramme,
  initialTab = 'testers',
  isInviting = false,
}: BetaProps) {
  const [items, setItems] = useState<readonly Programme[]>(
    initialView === 'empty' ? [] : programmes,
  );
  const [open, setOpen] = useState(initialProgramme);
  const [isCreating, setCreating] = useState(false);
  const [name, setName] = useState('');
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();

  const frame = (children: ReactNode) => (
    <AdminFrame
      current="beta"
      viewer={viewer}
      onNavigate={(href) => {
        if (href === adminHref('beta')) setOpen(undefined);
        else if (href.startsWith('#/beta/')) setOpen(href.slice('#/beta/'.length));
        else void openScreen(href);
      }}
    >
      {children}
      {region}
    </AdminFrame>
  );

  if (viewer === 'support')
    return frame(
      <>
        <RoleBanner role={viewer} />
        <NotInRole section="Beta" roles="Product and Administrator" />
      </>,
    );

  const programme = items.find((item) => item.id === open);
  if (programme)
    return frame(
      <ProgrammeView programme={programme} initialTab={initialTab} isInviting={isInviting} />,
    );

  const create = (
    <Button label="New programme" icon={Plus} size="sm" onPress={() => setCreating(true)} />
  );

  return frame(
    <>
      <PageHeader
        title="Beta"
        intro="Programmes to test before everyone, each linked to the feature flags it turns on."
        actions={create}
      />
      {view === 'error' ? (
        <LoadError what="The beta programmes" reference="adm-b8m2q" onRetry={retry} />
      ) : view === 'loading' ? (
        <LoadingCards label="Loading the programmes" />
      ) : items.length === 0 ? (
        <EmptyState
          size="compact"
          icon={FlaskConical}
          title="No programme"
          body="Create a programme to invite testers, give them a test version and collect their feedback."
          action={create}
        />
      ) : (
        <CardGrid>
          {items.map((item) => (
            <Card key={item.id} href={`#/beta/${item.id}`}>
              <span className="flex flex-col gap-3">
                <span className="flex flex-wrap items-center gap-2">
                  {item.isOver ? (
                    <StatusBadge kind="neutral" icon={Flag} label="Over" />
                  ) : (
                    <StatusBadge kind="ok" icon={CirclePlay} label="Running" />
                  )}
                  <Text as="span" variant="label" tone="muted">
                    {item.platform}
                  </Text>
                </span>
                <Heading level={2} size="section">
                  {item.name}
                </Heading>
                <Text as="span">{item.body}</Text>
                <Meter
                  label={`${item.testers} testers · ${item.seats} seats`}
                  value={Math.min(item.testers, item.seats)}
                  max={item.seats}
                  isValueHidden
                />
                <Text as="span" variant="caption" tone="muted">
                  {item.dates} · flag {item.flag}
                </Text>
              </span>
            </Card>
          ))}
        </CardGrid>
      )}
      <Dialog
        isOpen={isCreating}
        onOpenChange={setCreating}
        title="New programme"
        icon={FlaskConical}
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setCreating(false)} />
            <Button
              label="Create"
              size="sm"
              isDisabled={name.trim() === ''}
              onPress={() => {
                setItems((all) => [
                  ...all,
                  {
                    id: `p${all.length}`,
                    name: name.trim(),
                    platform: 'Web',
                    body: 'A new programme, without testers yet.',
                    testers: 0,
                    seats: 100,
                    dates: 'From today',
                    flag: name.trim().toLowerCase().replace(/\s+/g, '-'),
                  },
                ]);
                setName('');
                setCreating(false);
                say('Programme created');
              }}
            />
          </>
        }
      >
        <TextField label="Name" value={name} onChange={setName} />
      </Dialog>
    </>,
  );
}

const meta = { title: 'Back-office/Screens/Beta', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <BetaScreen /> };
export const Programme: Story = { render: () => <BetaScreen initialProgramme="widgets" /> };
export const Distribution: Story = {
  render: () => <BetaScreen initialProgramme="widgets" initialTab="distribution" />,
};
export const Feedback: Story = {
  render: () => <BetaScreen initialProgramme="widgets" initialTab="feedback" />,
};
export const Invitation: Story = {
  render: () => <BetaScreen initialProgramme="widgets" isInviting />,
};
export const Loading: Story = { render: () => <BetaScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <BetaScreen initialView="error" /> };
export const Empty: Story = { render: () => <BetaScreen initialView="empty" /> };
export const Support: Story = { render: () => <BetaScreen viewer="support" /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <BetaScreen /> };
