import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Check,
  ChevronRight,
  CircleCheck,
  CircleX,
  Clock,
  History,
  Inbox,
  Layers,
  LoaderCircle,
  Mail,
  Pencil,
  Plug,
  Plus,
  ShieldCheck,
  Smartphone,
  Stamp,
  Trash2,
  TriangleAlert,
  User,
  X,
} from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';
import { ApprovalCard } from '../components/ApprovalCard';
import { Button } from '../components/Button';
import { Chip } from '../components/Chip';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { Heading } from '../components/Heading';
import { Identity } from '../components/Identity';
import { Link } from '../components/Link';
import { Meter } from '../components/Meter';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { SearchField } from '../components/SearchField';
import { Select } from '../components/Select';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { Timeline } from '../components/Timeline';
import { ToolButton } from '../components/ToolButton';
import { AdminFrame, adminHref, openScreen, screenMeta } from './frame';
import {
  LoadError,
  matches,
  NotInRole,
  options,
  paginate,
  RoleBanner,
  sorted,
  useSlash,
  useToasts,
  useView,
  type View,
} from './list-kit';
import { atWidth, ConfirmDialog, LoadingCards } from './screen-kit';

interface Request {
  id: string;
  type: string;
  name: string;
  email: string;
  received: string;
  deadline: string;
  left: string;
  owner: string;
  state: 'received' | 'verified' | 'progress' | 'done' | 'refused';
  order: number;
}

const requests: readonly Request[] = [
  {
    id: 'theo',
    type: 'Deletion',
    name: 'Théo Lambert',
    email: 'theo@example.com',
    received: '14 Dec',
    deadline: '13 Jan',
    left: 'in 24 d',
    owner: 'Sofia Alves',
    state: 'progress',
    order: 4,
  },
  {
    id: 'lea',
    type: 'Export',
    name: 'Léa Martin',
    email: 'lea@example.com',
    received: '19 Dec',
    deadline: '18 Jan',
    left: 'in 29 d',
    owner: 'Sofia Alves',
    state: 'verified',
    order: 5,
  },
  {
    id: 'hugo',
    type: 'Correction',
    name: 'Hugo Bernard',
    email: 'hugo.b@example.com',
    received: '2 Dec',
    deadline: '1 Jan',
    left: 'in 12 d',
    owner: 'Camille Roux',
    state: 'progress',
    order: 3,
  },
  {
    id: 'emma',
    type: 'Objection',
    name: 'Emma Girard',
    email: 'emma.g@example.com',
    received: '26 Nov',
    deadline: '26 Dec',
    left: 'in 6 d',
    owner: '—',
    state: 'received',
    order: 2,
  },
  {
    id: 'malik',
    type: 'Export',
    name: 'Malik Diallo',
    email: 'malik@example.com',
    received: '20 Nov',
    deadline: '20 Dec',
    left: '',
    owner: 'Sofia Alves',
    state: 'done',
    order: 1,
  },
  {
    id: 'unknown',
    type: 'Deletion',
    name: 'Unknown',
    email: 'x@example.com',
    received: '18 Nov',
    deadline: '18 Dec',
    left: '',
    owner: 'Sofia Alves',
    state: 'refused',
    order: 0,
  },
];

const states = {
  received: <StatusBadge kind="neutral" icon={Inbox} label="Received" />,
  verified: <StatusBadge kind="ok" icon={CircleCheck} label="Identity verified" />,
  progress: <StatusBadge kind="warn" icon={LoaderCircle} label="In progress" />,
  done: <StatusBadge kind="ok" icon={CircleCheck} label="Done" />,
  refused: <StatusBadge kind="bad" icon={X} label="Refused: identity not verified" />,
};

const open = (request: Request) => request.state !== 'done' && request.state !== 'refused';

const done = <StatusBadge kind="ok" icon={Check} label="Done" />;
const running = <StatusBadge kind="warn" icon={LoaderCircle} label="In progress" />;
const waiting = <StatusBadge kind="neutral" icon={Clock} label="Waiting" />;

const providers = ['GitHub', 'Discord', 'Google', 'Spotify'];

/** The deletion of one account, step by step. */
function Deletion({
  initialStep,
  isConfirming: initiallyConfirming,
  say,
  isLive,
}: {
  initialStep: number;
  isConfirming: boolean;
  say: (message: string) => void;
  isLive: boolean;
}) {
  // 0: the runs; 1 and 2: the last providers; 3: the devices; 4: all done.
  const [step, setStep] = useState(initialStep);
  const [isConfirming, setConfirming] = useState(initiallyConfirming);
  const [isDeleted, setDeleted] = useState(false);
  useEffect(() => {
    if (!isLive || step >= 4) return;
    const timer = window.setTimeout(() => setStep(step + 1), 2500);
    return () => window.clearTimeout(timer);
  }, [isLive, step]);
  const isReady = step >= 4;
  const revoked = step === 0 ? 0 : Math.min(providers.length, step + 1);
  const isRevoked = revoked === providers.length;
  const drop = (icon: typeof User, isDone: boolean, isStarted = true) => (
    <ServiceDrop
      mark=""
      icon={icon}
      color={isDone ? 'pistache' : isStarted ? 'mandarine' : 'off'}
    />
  );
  return (
    <>
      <PageHeader
        title="Deletion of the account of Théo Lambert"
        back={{ href: adminHref('gdpr'), label: 'GDPR' }}
        intro="Request received on 14 December · deadline 13 January, in 24 days · owner Sofia Alves"
      />
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-5 min-[1100px]:grid-cols-[minmax(0,5fr)_minmax(0,3fr)]">
        <div className="flex flex-col gap-5">
          <Panel title="Progress">
            <DividedList>
              <DividedRow
                leading={drop(User, true)}
                title="Identity and profile"
                subtitle="Name, e-mail, language, preferences"
                trailing={done}
              />
              <DividedRow
                leading={drop(Layers, true)}
                title="AREAs"
                subtitle="3 AREAs and their settings"
                trailing={done}
              />
              <DividedRow
                leading={drop(History, step > 0)}
                title="Runs"
                subtitle="1 204 runs and their logs"
                trailing={step > 0 ? done : running}
              >
                <Meter
                  label="Runs deleted"
                  isLabelHidden
                  value={step > 0 ? 1204 : 820}
                  max={1204}
                  valueLabel={`${step > 0 ? '1 204' : '820'} of 1 204`}
                />
              </DividedRow>
              <DividedRow
                leading={drop(Plug, isRevoked, step > 0)}
                title="Connections at providers"
                subtitle="Revoked one by one"
                trailing={isRevoked ? done : step > 0 ? running : waiting}
              >
                <span className="flex flex-wrap gap-2">
                  {providers.map((name, index) => (
                    <span key={name} className="inline-flex items-center gap-2">
                      <Chip label={name} variant="soft" />
                      {index < revoked ? done : index === revoked && step > 0 ? running : waiting}
                    </span>
                  ))}
                </span>
              </DividedRow>
              <DividedRow
                leading={drop(Smartphone, isReady, step === 3)}
                title="Devices"
                subtitle="2 devices and their notification tokens"
                trailing={isReady ? done : step === 3 ? running : waiting}
              />
            </DividedList>
          </Panel>
          <Panel title="Final confirmation">
            <Text>
              {isDeleted
                ? 'The account is gone. Théo Lambert received the confirmation e-mail.'
                : isReady
                  ? 'Everything is deleted. Confirm: the account then disappears for good and Théo Lambert receives the confirmation e-mail.'
                  : 'The final confirmation turns on once each step is done.'}
            </Text>
            {!isDeleted && (
              <Button
                label="Confirm the deletion"
                icon={Trash2}
                variant="danger"
                size="sm"
                isDisabled={!isReady}
                onPress={() => setConfirming(true)}
              />
            )}
          </Panel>
        </div>
        <div className="flex flex-col gap-5">
          <ApprovalCard
            title="Deletion approved"
            status={<StatusBadge kind="ok" icon={CircleCheck} label="Approved" />}
            summary="Proposed by Sofia Alves, approved by Camille Roux on 15 December. The deletion has started."
            meta={
              'Proposed by Sofia Alves on 15 Dec · "Written request, identity verified by attached document".'
            }
            actions={
              <Link href={adminHref('approvals')} icon={Stamp}>
                See in Approvals
              </Link>
            }
          />
          <Panel title="What remains">
            <Text>
              The audit log keeps the trace of the request and of the deletion, without the data of
              the account. The legal duty to keep invoices does not apply: the account was free.
            </Text>
          </Panel>
        </div>
      </div>
      {isConfirming && (
        <ConfirmDialog
          title="Delete the account of Théo Lambert for good?"
          icon={TriangleAlert}
          isDanger
          reason="none"
          typeToConfirm="theo@example.com"
          confirmLabel="Delete for good"
          onClose={() => setConfirming(false)}
          onConfirm={() => {
            setConfirming(false);
            setDeleted(true);
            say('Account deleted');
          }}
          facts={[
            {
              icon: Trash2,
              text: 'The account disappears. It can no longer sign in nor be restored.',
            },
            {
              icon: Mail,
              text: 'Théo Lambert receives the e-mail that confirms the deletion, at theo@example.com.',
            },
            { icon: ShieldCheck, text: 'The request becomes "Done", 24 days before the deadline.' },
          ]}
        />
      )}
    </>
  );
}

const consents = [
  {
    id: 'terms',
    name: 'Terms of use',
    detail: 'Version 3, of 1 September 2026',
    given: true,
    since: '2 Sep 2026, on the web',
  },
  {
    id: 'news',
    name: 'E-mails about news',
    detail: 'Monthly letter',
    given: false,
    since: 'Withdrawn on 9 Oct 2026',
  },
  {
    id: 'push-ios',
    name: 'Push notifications',
    detail: 'iPhone 15 Pro',
    given: true,
    since: '2 Sep 2026, in the iOS app',
  },
  {
    id: 'push-android',
    name: 'Push notifications (Pixel 8)',
    detail: 'Pixel 8',
    given: false,
    since: 'Refused in Android on 9 Oct',
  },
  {
    id: 'stats',
    name: 'Usage statistics',
    detail: 'Anonymous, to improve the app',
    given: true,
    since: '2 Sep 2026',
  },
  {
    id: 'beta',
    name: 'Beta programme',
    detail: 'Mobile widgets',
    given: true,
    since: '17 Dec 2026',
  },
];

/** What one person agreed to, read only. */
function Consents() {
  return (
    <>
      <PageHeader
        title="Consents of Léa Martin"
        back={{ href: adminHref('gdpr'), label: 'GDPR' }}
        intro="lea@example.com · read only: only the user changes their consents"
        actions={<Link href={adminHref('user')}>See their record</Link>}
      />
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-5 min-[1100px]:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <DataTable
          label="Consents"
          emptyLabel="No consent."
          columns={[
            { key: 'name', label: 'Consent' },
            { key: 'state', label: 'State' },
            { key: 'since', label: 'Since', isHiddenOnSmall: true },
          ]}
          rows={consents.map((consent) => ({
            id: consent.id,
            cells: {
              name: <Identity name={consent.name} detail={consent.detail} />,
              state: consent.given ? (
                <StatusBadge kind="ok" icon={CircleCheck} label="Given" />
              ) : (
                <StatusBadge kind="neutral" icon={CircleX} label="Withdrawn or refused" />
              ),
              since: consent.since,
            },
          }))}
        />
        <Panel title="History">
          <Timeline
            days={[
              {
                id: 'oct',
                label: 'October 2026',
                events: [
                  {
                    id: '1',
                    time: '9 Oct',
                    author: 'User',
                    title: 'Notifications refused on the Pixel 8',
                    text: 'In the settings of Android',
                  },
                  {
                    id: '2',
                    time: '9 Oct',
                    author: 'User',
                    title: 'E-mails about news withdrawn',
                    text: 'From the unsubscribe link',
                  },
                ],
              },
              {
                id: 'sep',
                label: 'September 2026',
                events: [
                  {
                    id: '3',
                    time: '2 Sep',
                    author: 'User',
                    title: 'Terms of use version 3 accepted',
                    text: 'At sign-up, on the web',
                    icon: CircleCheck,
                    tone: 'pistache',
                  },
                ],
              },
            ]}
          />
        </Panel>
      </div>
    </>
  );
}

type Line = Readonly<Record<string, string>> & { id: string };

interface Sheet {
  title: string;
  add: string;
  columns: readonly { key: string; label: string }[];
  lines: readonly Line[];
}

const retention: Sheet = {
  title: 'Retention',
  add: '',
  columns: [
    { key: 'data', label: 'Data' },
    { key: 'duration', label: 'Duration' },
    { key: 'purge', label: 'Next purge' },
    { key: 'count', label: 'Concerned' },
  ],
  lines: [
    {
      id: 'runs',
      data: 'Run history',
      duration: '180 days',
      purge: 'Tonight, 03:00',
      count: '12 403 runs',
    },
    { id: 'logins', data: 'Sign-in logs', duration: '12 months', purge: '1 January', count: '—' },
    {
      id: 'disabled',
      data: 'Disabled accounts',
      duration: '24 months',
      purge: '1 January',
      count: '3 accounts',
    },
    {
      id: 'exports',
      data: 'GDPR export archives',
      duration: '7 days',
      purge: 'Tomorrow, 03:00',
      count: '1 archive',
    },
    {
      id: 'beta',
      data: 'Beta feedback and screenshots',
      duration: '6 months',
      purge: '1 January',
      count: '0',
    },
    { id: 'audit', data: 'Audit log', duration: '5 years (fixed)', purge: '—', count: '—' },
  ],
};

const processing: Sheet = {
  title: 'Records of processing',
  add: 'Add a processing',
  columns: [
    { key: 'name', label: 'Processing' },
    { key: 'basis', label: 'Legal basis' },
    { key: 'data', label: 'Data' },
    { key: 'duration', label: 'Duration' },
  ],
  lines: [
    {
      id: 'run',
      name: 'Run the AREAs',
      basis: 'Contract',
      data: 'Accounts, AREAs, encrypted tokens, runs',
      duration: 'While the account exists',
    },
    {
      id: 'push',
      name: 'Send push notifications',
      basis: 'Contract',
      data: 'Notification tokens of devices',
      duration: 'While the device is registered',
    },
    {
      id: 'secure',
      name: 'Secure the service',
      basis: 'Legitimate interest',
      data: 'Sign-in logs, IP addresses',
      duration: '12 months',
    },
    {
      id: 'beta',
      name: 'Beta programmes',
      basis: 'Consent',
      data: 'Feedback, screenshots, device',
      duration: '6 months',
    },
  ],
};

const processors: Sheet = {
  title: 'Sub-processors',
  add: 'Add a sub-processor',
  columns: [
    { key: 'role', label: 'Role' },
    { key: 'name', label: 'Sub-processor' },
    { key: 'country', label: 'Country' },
    { key: 'receives', label: 'What it receives' },
  ],
  lines: [
    {
      id: 'host',
      role: 'Hosting',
      name: '[NAME OF THE HOST]',
      country: '[COUNTRY]',
      receives: 'Servers and database',
    },
    {
      id: 'mail',
      role: 'E-mail sending',
      name: '[E-MAIL SERVICE]',
      country: '[COUNTRY]',
      receives: 'Account and export e-mails',
    },
    {
      id: 'apns',
      role: 'iOS push notifications',
      name: 'Apple Push Notification service',
      country: 'United States',
      receives: 'iOS device tokens',
    },
    {
      id: 'fcm',
      role: 'Android push notifications',
      name: 'Firebase Cloud Messaging',
      country: 'United States',
      receives: 'Android device tokens',
    },
  ],
};

/** A table of the register, whose lines are changed in a dialog. */
function Register({
  sheet,
  say,
  isHeadingShown = true,
}: {
  sheet: Sheet;
  say: (message: string) => void;
  isHeadingShown?: boolean;
}) {
  const [lines, setLines] = useState(sheet.lines);
  const [edited, setEdited] = useState<Line>();
  const [sort, setSort] = useState<Sort>({
    key: sheet.columns[0]?.key ?? '',
    direction: 'ascending',
  });
  const isNew = edited !== undefined && !lines.some((line) => line.id === edited.id);
  return (
    <section className="flex flex-col gap-3">
      {isHeadingShown && (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Heading level={2} size="section">
            {sheet.title}
          </Heading>
          {sheet.add && (
            <Button
              label={sheet.add}
              icon={Plus}
              variant="soft"
              size="sm"
              onPress={() => setEdited({ id: `line-${lines.length}` })}
            />
          )}
        </div>
      )}
      <DataTable
        label={sheet.title}
        emptyLabel="Nothing recorded."
        sort={sort}
        onSortChange={setSort}
        columns={[
          ...sheet.columns.map((column, index) => ({
            ...column,
            isSortable: true,
            isHiddenOnSmall: index > 1,
          })),
          { key: 'edit', label: 'Actions' },
        ]}
        rows={sorted(lines, sort, (line, key) => line[key] ?? '').map((line) => ({
          id: line.id,
          cells: {
            ...line,
            edit:
              line.id === 'audit' ? (
                <Text as="span" tone="muted">
                  Imposed
                </Text>
              ) : (
                <ToolButton icon={Pencil} label="Change" onPress={() => setEdited(line)} />
              ),
          },
        }))}
      />
      {edited && (
        <Dialog
          isOpen
          onOpenChange={(isOpen) => !isOpen && setEdited(undefined)}
          title={isNew ? sheet.add : `Change "${edited[sheet.columns[0]?.key ?? ''] ?? ''}"`}
          icon={Pencil}
          actions={
            <>
              <Button
                label="Cancel"
                variant="soft"
                size="sm"
                onPress={() => setEdited(undefined)}
              />
              <Button
                label="Save"
                size="sm"
                isDisabled={sheet.columns.some((column) => !edited[column.key]?.trim())}
                onPress={() => {
                  setLines((all) =>
                    isNew
                      ? [...all, edited]
                      : all.map((line) => (line.id === edited.id ? edited : line)),
                  );
                  setEdited(undefined);
                  say('Register updated');
                }}
              />
            </>
          }
        >
          {sheet.columns.map((column) => (
            <TextField
              key={column.key}
              label={column.label}
              value={edited[column.key] ?? ''}
              onChange={(value) => setEdited({ ...edited, [column.key]: value })}
            />
          ))}
        </Dialog>
      )}
    </section>
  );
}

interface GdprProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialTab?: 'requests' | 'retention' | 'register';
  initialDetail?: 'theo' | 'lea';
  initialStep?: number;
  isConfirming?: boolean;
}

const intros: Record<string, string> = {
  requests: 'Requests of users about their data, with their legal deadline of one month.',
  retention: 'How long each kind of data is kept, and the next automatic purge.',
  register:
    'The records of processing and the list of sub-processors, kept up to date by the team.',
};

function GdprScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialTab = 'requests',
  initialDetail,
  initialStep,
  isConfirming = false,
}: GdprProps) {
  const [items, setItems] = useState<readonly Request[]>(initialView === 'empty' ? [] : requests);
  const [tab, setTab] = useState<string>(initialTab);
  const [detail, setDetail] = useState<string | undefined>(initialDetail);
  const [query, setQuery] = useState('');
  const [type, setType] = useState('');
  const [state, setState] = useState('open');
  const [owner, setOwner] = useState('');
  const [sort, setSort] = useState<Sort>({ key: 'deadline', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [isRecording, setRecording] = useState(false);
  const [email, setEmail] = useState('');
  const [kind, setKind] = useState('Export');
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();
  useSlash();

  const frame = (children: ReactNode) => (
    <AdminFrame
      current="gdpr"
      viewer={viewer}
      onNavigate={(href) => {
        if (href === adminHref('gdpr')) setDetail(undefined);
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
        <NotInRole section="GDPR" roles="Privacy and Administrator" />
      </>,
    );
  if (detail === 'theo')
    return frame(
      <Deletion
        initialStep={initialStep ?? 1}
        isLive={initialStep === undefined}
        isConfirming={isConfirming}
        say={say}
      />,
    );
  if (detail !== undefined) return frame(<Consents />);

  const found = items.filter(
    (item) =>
      matches(`${item.name} ${item.email}`, query) &&
      (!type || item.type === type) &&
      (!state || (state === 'open' ? open(item) : item.state === state)) &&
      (!owner || item.owner === owner),
  );
  const { shown, footer } = paginate(
    // The deadline that comes first is on top.
    sorted(found, sort, (item, key) =>
      key === 'deadline' || key === 'received' ? item.order : item[key as keyof Request],
    ),
    page,
    setPage,
    { size: 10, noun: 'requests' },
  );
  const record = (
    <Button label="Record a request" icon={Plus} size="sm" onPress={() => setRecording(true)} />
  );

  const list =
    view === 'error' ? (
      <LoadError what="The requests" reference="adm-g4d7s" onRetry={retry} />
    ) : (
      <div className="flex flex-col gap-4">
        <FilterBar label="Filter the requests">
          <SearchField
            label="Search a requester"
            clearLabel="Clear the search"
            placeholder="Requester or e-mail"
            shortcut="/"
            value={query}
            onChange={setQuery}
          />
          <FilterSelect
            label="Type"
            value={type}
            onChange={setType}
            isActive={type !== ''}
            options={options(
              'All',
              requests.map((item) => item.type),
            )}
          />
          <FilterSelect
            label="State"
            value={state}
            onChange={setState}
            isActive={state !== ''}
            options={[
              { id: '', label: 'All' },
              { id: 'open', label: 'Open' },
              { id: 'received', label: 'Received' },
              { id: 'progress', label: 'In progress' },
              { id: 'done', label: 'Done' },
              { id: 'refused', label: 'Refused' },
            ]}
          />
          <FilterSelect
            label="Owner"
            value={owner}
            onChange={setOwner}
            isActive={owner !== ''}
            options={options(
              'All',
              requests.map((item) => item.owner),
            )}
          />
        </FilterBar>
        {view === 'empty' && items.length === 0 ? (
          <EmptyState
            size="compact"
            icon={ShieldCheck}
            title="No open request"
            body="Nobody waits for an answer. Requests arrive through the form of the app, by e-mail or by post, and are recorded here."
          />
        ) : (
          <DataTable
            label="GDPR requests"
            isLoading={view === 'loading'}
            loadingLabel="Loading the requests"
            emptyLabel="No request matches these filters."
            sort={sort}
            onSortChange={setSort}
            onRowAction={(id) =>
              id === 'theo' || id === 'lea'
                ? setDetail(id)
                : say('No detail for this sample request')
            }
            columns={[
              { key: 'type', label: 'Type', isSortable: true, isHiddenOnSmall: true },
              { key: 'name', label: 'Requester', isSortable: true },
              { key: 'received', label: 'Received', isSortable: true, isHiddenOnMedium: true },
              { key: 'deadline', label: 'Deadline', isSortable: true, isHiddenOnSmall: true },
              { key: 'owner', label: 'Owner', isSortable: true, isHiddenOnMedium: true },
              { key: 'state', label: 'State', isSortable: true },
              { key: 'open', label: 'Open', align: 'end', isHiddenOnSmall: true },
            ]}
            rows={
              view === 'loading'
                ? []
                : shown.map((item) => ({
                    id: item.id,
                    cells: {
                      type: item.type,
                      name: <Identity name={item.name} detail={item.email} />,
                      received: item.received,
                      deadline: (
                        <Identity name={item.deadline} {...(item.left && { detail: item.left })} />
                      ),
                      owner: item.owner,
                      state: states[item.state],
                      open: (
                        <ToolButton
                          icon={ChevronRight}
                          aria-label={`Open the request of ${item.name}`}
                          onPress={() => setDetail(item.id === 'theo' ? 'theo' : 'lea')}
                        />
                      ),
                    },
                  }))
            }
            footer={footer}
          />
        )}
      </div>
    );

  return frame(
    <>
      <PageHeader
        title="GDPR"
        intro={intros[tab] ?? ''}
        actions={tab === 'requests' ? record : undefined}
      />
      <Tabs
        label="GDPR"
        selected={tab}
        onChange={setTab}
        items={[
          { id: 'requests', label: 'Requests', count: items.length, content: list },
          {
            id: 'retention',
            label: 'Retention',
            content:
              view === 'loading' ? (
                <LoadingCards label="Loading" />
              ) : (
                <div className="flex flex-col gap-3">
                  <Register sheet={retention} say={say} isHeadingShown={false} />
                  <Text variant="caption" tone="muted">
                    The run history is also set in Configuration: it is the same value.
                  </Text>
                </div>
              ),
          },
          {
            id: 'register',
            label: 'Records and sub-processors',
            content: (
              <div className="flex flex-col gap-6">
                <Register sheet={processing} say={say} />
                <Register sheet={processors} say={say} />
                <Text variant="caption" tone="muted">
                  The fields between brackets are to be completed by the team with the real
                  contracts.
                </Text>
              </div>
            ),
          },
        ]}
      />
      <Dialog
        isOpen={isRecording}
        onOpenChange={setRecording}
        title="Record a request"
        icon={Inbox}
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setRecording(false)} />
            <Button
              label="Record"
              size="sm"
              isDisabled={!email.includes('@')}
              onPress={() => {
                setItems((all) => [
                  ...all,
                  {
                    id: `new-${all.length}`,
                    type: kind,
                    name: email.split('@')[0] ?? email,
                    email,
                    received: 'Today',
                    deadline: 'In a month',
                    left: 'in 30 d',
                    owner: '—',
                    state: 'received',
                    order: 10 + all.length,
                  },
                ]);
                setState('');
                setEmail('');
                setRecording(false);
                say('Request recorded');
              }}
            />
          </>
        }
      >
        <Select
          label="Type"
          placeholder="Choose"
          value={kind}
          onChange={setKind}
          options={['Export', 'Deletion', 'Correction', 'Objection'].map((id) => ({
            id,
            label: id,
          }))}
        />
        <TextField label="E-mail of the requester" type="email" value={email} onChange={setEmail} />
      </Dialog>
    </>,
  );
}

const meta = { title: 'Back-office/Screens/Gdpr', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <GdprScreen /> };
export const Retention: Story = { render: () => <GdprScreen initialTab="retention" /> };
export const Records: Story = { render: () => <GdprScreen initialTab="register" /> };
export const Deleting: Story = {
  name: 'Deletion in progress',
  render: () => <GdprScreen initialDetail="theo" />,
};
export const DeletionReady: Story = {
  render: () => <GdprScreen initialDetail="theo" initialStep={4} />,
};
export const DeletionConfirmation: Story = {
  render: () => <GdprScreen initialDetail="theo" initialStep={4} isConfirming />,
};
export const ConsentHistory: Story = { render: () => <GdprScreen initialDetail="lea" /> };
export const Loading: Story = { render: () => <GdprScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <GdprScreen initialView="error" /> };
export const Empty: Story = { render: () => <GdprScreen initialView="empty" /> };
export const Support: Story = { render: () => <GdprScreen viewer="support" /> };
export const Tablet1024: Story = { ...atWidth('tablet1024'), render: () => <GdprScreen /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <GdprScreen /> };
