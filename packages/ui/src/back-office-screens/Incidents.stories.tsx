import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  CalendarClock,
  CircleCheck,
  CirclePause,
  CirclePlay,
  Construction,
  Eye,
  LoaderCircle,
  MonitorSmartphone,
  RotateCcw,
  Siren,
  TriangleAlert,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { Link } from '../components/Link';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { SegmentedControl } from '../components/SegmentedControl';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { AdminFrame, adminHref, openScreen, screenMeta } from './frame';
import { IncidentDetail, incidentBanner } from './incident-detail';
import { LoadError, paginate, RoleBanner, sorted, useToasts, useView, type View } from './list-kit';
import { Action, atWidth, ConfirmDialog, LoadingCards } from './screen-kit';

interface Past {
  id: string;
  title: string;
  kind: 'incident' | 'maintenance';
  services: string;
  when: string;
  duration: string;
  order: number;
}

const past: readonly Past[] = [
  {
    id: 'twitch',
    title: 'Twitch refuses some of the calls',
    kind: 'incident',
    services: 'Twitch',
    when: '08:40 → ongoing',
    duration: '—',
    order: 4,
  },
  {
    id: 'database',
    title: 'Database maintenance',
    kind: 'maintenance',
    services: 'All',
    when: '13 Dec, 06:00 → 06:24',
    duration: '24 min',
    order: 3,
  },
  {
    id: 'gmail',
    title: 'Gmail limits the sendings',
    kind: 'incident',
    services: 'Gmail',
    when: '9 Dec, 14:10 → 16:02',
    duration: '1 h 52',
    order: 2,
  },
  {
    id: 'discord',
    title: 'Discord slow',
    kind: 'incident',
    services: 'Discord',
    when: '2 Dec, 19:30 → 19:55',
    duration: '25 min',
    order: 1,
  },
];

interface Declared {
  id: string;
  title: string;
  banner: string;
  services: string;
}

/** Declares an incident or schedules a maintenance. */
function DeclareDialog({
  kind: initialKind,
  onClose,
  onDeclare,
}: {
  kind: 'incident' | 'maintenance';
  onClose: () => void;
  onDeclare: (kind: 'incident' | 'maintenance', declared: Declared) => void;
}) {
  const [kind, setKind] = useState(initialKind);
  const [title, setTitle] = useState('Twitch refuses some of the calls');
  const [services, setServices] = useState(['Twitch']);
  const [severity, setSeverity] = useState('degraded');
  const [french, setFrench] = useState(
    'Twitch fonctionne mal. Certains AREA Twitch peuvent être en retard. On s’en occupe.',
  );
  const [english, setEnglish] = useState(`Twitch is having trouble. ${incidentBanner}`);
  const [date, setDate] = useState('2026-12-27T06:00');
  const isIncident = kind === 'incident';
  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => !isOpen && onClose()}
      title={isIncident ? 'Declare an incident' : 'Schedule a maintenance'}
      icon={isIncident ? Siren : CalendarClock}
      size="lg"
      actions={
        <>
          <Button label="Cancel" variant="soft" size="sm" onPress={onClose} />
          <Button
            label={isIncident ? 'Declare and publish' : 'Schedule'}
            size="sm"
            isDisabled={title.trim() === '' || english.trim() === ''}
            onPress={() =>
              onDeclare(kind, {
                id: `new-${Date.now()}`,
                title,
                banner: english,
                services: services.join(', ') || 'All',
              })
            }
          />
        </>
      }
    >
      <SegmentedControl
        label="Type"
        selected={[kind]}
        onChange={([next]) => next && setKind(next as typeof kind)}
        options={[
          { id: 'incident', label: 'Incident', icon: Siren },
          { id: 'maintenance', label: 'Scheduled maintenance', icon: CalendarClock },
        ]}
      />
      <TextField label="Title, for the team" value={title} onChange={setTitle} />
      {isIncident ? (
        <>
          <SegmentedControl
            label="Services affected"
            isLabelVisible
            isMultiple
            selected={services}
            onChange={setServices}
            options={[
              'GitHub',
              'Discord',
              'Google',
              'Microsoft',
              'Spotify',
              'Twitch',
              'Webhook',
            ].map((name) => ({ id: name, label: name }))}
          />
          <SegmentedControl
            label="Severity"
            selected={[severity]}
            onChange={([next]) => next && setSeverity(next)}
            options={[
              { id: 'degraded', label: 'Degraded', icon: TriangleAlert },
              { id: 'down', label: 'Down', icon: Siren },
            ]}
          />
        </>
      ) : (
        <TextField label="Date and time" type="datetime-local" value={date} onChange={setDate} />
      )}
      <TextField
        label="Banner, in French"
        value={french}
        onChange={setFrench}
        hint={`${french.length} / 120 characters`}
      />
      <TextField
        label="Banner, in English"
        value={english}
        onChange={setEnglish}
        hint={`${english.length} / 120 characters`}
      />
      <Text variant="caption" tone="muted">
        Preview
      </Text>
      <Banner icon={TriangleAlert} tone={isIncident ? 'mandarine' : 'curacao'}>
        {english}
      </Banner>
    </Dialog>
  );
}

interface IncidentsProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialTab?: 'current' | 'history';
  initialDialog?: 'declare' | 'schedule' | 'maintenance';
  isInMaintenance?: boolean;
}

function IncidentsScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialTab = 'current',
  initialDialog,
  isInMaintenance = false,
}: IncidentsProps) {
  const [tab, setTab] = useState<string>(initialTab);
  const [dialog, setDialog] = useState(initialDialog);
  const [isMaintenance, setMaintenance] = useState(isInMaintenance);
  const [declared, setDeclared] = useState<readonly Declared[]>([]);
  const [scheduled, setScheduled] = useState<readonly Declared[]>([]);
  const [open, setOpen] = useState(false);
  const [sort, setSort] = useState<Sort>({ key: 'when', direction: 'descending' });
  const [page, setPage] = useState(0);
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();
  const locked = viewer === 'support' ? 'Reserved for the Ops role' : undefined;
  const isEmpty = view === 'empty';

  const frame = (children: ReactNode) => (
    <AdminFrame
      current="incidents"
      viewer={viewer}
      onNavigate={(href) => {
        if (href === adminHref('incidents')) setOpen(false);
        else if (href === '#/incidents/twitch') setOpen(true);
        else void openScreen(href);
      }}
    >
      {viewer === 'support' && <RoleBanner role={viewer} />}
      {children}
      {region}
    </AdminFrame>
  );

  if (open) return frame(<IncidentDetail lockedReason={locked} />);

  const history = [
    ...declared.map((item, index) => ({
      ...item,
      kind: 'incident' as const,
      when: 'Now → ongoing',
      duration: '—',
      order: 10 + index,
    })),
    ...past,
  ];
  const { shown, footer } = paginate(
    sorted(history, sort, (item, key) =>
      key === 'when' ? item.order : String(item[key as keyof Past]),
    ),
    page,
    setPage,
    { size: 4, noun: 'events' },
  );

  const current = (
    <div className="flex flex-col gap-4">
      {view === 'error' ? (
        <LoadError what="The incidents" reference="adm-i3k9t" onRetry={retry} />
      ) : view === 'loading' ? (
        <LoadingCards label="Loading the incidents" />
      ) : (
        <>
          {isEmpty && declared.length === 0 && scheduled.length === 0 && (
            <EmptyState
              size="compact"
              icon={CircleCheck}
              title="No incident"
              body="Nothing ongoing, nothing scheduled. Users see no banner."
            />
          )}
          {declared.map((item) => (
            <Panel
              key={item.id}
              title={item.title}
              tone="danger"
              eyebrow={
                <>
                  <StatusBadge kind="bad" icon={Siren} label="Ongoing incident" /> since now ·{' '}
                  {item.services}
                </>
              }
            >
              <Banner icon={TriangleAlert} tone="mandarine">
                {item.banner}
              </Banner>
            </Panel>
          ))}
          {!isEmpty && (
            <>
              <Panel
                title="Twitch refuses some of the calls"
                tone="danger"
                eyebrow={
                  <>
                    <StatusBadge kind="bad" icon={Siren} label="Ongoing incident" />
                    <StatusBadge kind="warn" icon={Eye} label="Monitoring" />
                    since 08:40 · 3 updates
                  </>
                }
              >
                <div className="flex flex-wrap items-center gap-2">
                  <Text as="span" tone="muted">
                    Services affected
                  </Text>
                  <ServiceDrop mark="Tw" color="litchi" size="sm" />
                  <Text as="span">Twitch</Text>
                </div>
                <Text variant="caption" tone="muted">
                  Banner shown in the web and mobile apps
                </Text>
                <Banner icon={TriangleAlert} tone="mandarine" title="Twitch is having trouble.">
                  {incidentBanner}
                </Banner>
                <Link href="#/incidents/twitch">Follow the incident</Link>
              </Panel>
              <Panel
                title="Sunday 27 December, 06:00 → 06:30"
                eyebrow={
                  <StatusBadge kind="ok" icon={CalendarClock} label="Scheduled maintenance" />
                }
              >
                <Text>Database update. The maintenance mode will turn on by itself.</Text>
                <Banner
                  icon={CalendarClock}
                  tone="curacao"
                  title="Maintenance Sunday 27 December at 6 am."
                >
                  AREA will pause for 30 minutes.
                </Banner>
                <Text variant="caption" tone="muted">
                  Banner shown from 26 December, 18:00
                </Text>
              </Panel>
            </>
          )}
          {scheduled.map((item) => (
            <Panel
              key={item.id}
              title={item.title}
              eyebrow={<StatusBadge kind="ok" icon={CalendarClock} label="Scheduled maintenance" />}
            >
              <Banner icon={CalendarClock} tone="curacao">
                {item.banner}
              </Banner>
            </Panel>
          ))}
          <Panel
            title="Maintenance mode"
            leading={<ServiceDrop mark="" size="lg" icon={Construction} />}
            actions={
              isMaintenance ? (
                <Action
                  label="Leave maintenance mode"
                  icon={CirclePlay}
                  size="sm"
                  lockedReason={locked}
                  onPress={() => {
                    setMaintenance(false);
                    say('Maintenance mode left');
                  }}
                />
              ) : (
                <Action
                  label="Turn on maintenance mode"
                  icon={Construction}
                  variant="danger"
                  size="sm"
                  lockedReason={locked}
                  onPress={() => setDialog('maintenance')}
                />
              )
            }
          >
            <p>
              {isMaintenance
                ? 'On. No new run starts and a banner shows in the web and mobile apps.'
                : 'Off. Once on, it blocks every new run and shows a banner in the web and mobile apps.'}
            </p>
          </Panel>
        </>
      )}
    </div>
  );

  return frame(
    <>
      {isMaintenance && (
        <Banner
          icon={Construction}
          tone="grenadine"
          isLive
          actions={
            <Action
              label="Leave maintenance mode"
              icon={CirclePlay}
              size="sm"
              lockedReason={locked}
              onPress={() => {
                setMaintenance(false);
                say('Maintenance mode left');
              }}
            />
          }
        >
          Maintenance mode turned on by Hugo Petit at 06:00 · no new run starts · 41 waiting
        </Banner>
      )}
      <PageHeader
        title="Incidents and maintenance"
        intro="What users see when something goes wrong, and the maintenance mode."
        actions={
          <>
            <Action
              label="Declare an incident"
              icon={Siren}
              size="sm"
              lockedReason={locked}
              onPress={() => setDialog('declare')}
            />
            <Action
              label="Schedule a maintenance"
              icon={CalendarClock}
              variant="soft"
              size="sm"
              lockedReason={locked}
              onPress={() => setDialog('schedule')}
            />
          </>
        }
      />
      <Tabs
        label="Incidents"
        selected={tab}
        onChange={setTab}
        items={[
          { id: 'current', label: 'Ongoing and upcoming', content: current },
          {
            id: 'history',
            label: 'History',
            content:
              view === 'error' ? (
                <LoadError what="The history" reference="adm-i3k9t" onRetry={retry} />
              ) : (
                <DataTable
                  label="Past incidents and maintenances"
                  isLoading={view === 'loading'}
                  loadingLabel="Loading the history"
                  emptyLabel="Nothing happened yet."
                  sort={sort}
                  onSortChange={setSort}
                  onRowAction={(id) => id === 'twitch' && setOpen(true)}
                  columns={[
                    { key: 'title', label: 'Title', isSortable: true },
                    { key: 'kind', label: 'Type', isSortable: true },
                    { key: 'services', label: 'Services', isSortable: true, isHiddenOnSmall: true },
                    { key: 'when', label: 'When', isSortable: true, isHiddenOnSmall: true },
                    {
                      key: 'duration',
                      label: 'Duration',
                      isSortable: true,
                      align: 'end',
                      isHiddenOnSmall: true,
                    },
                  ]}
                  rows={
                    view === 'ready'
                      ? shown.map((item) => ({
                          id: item.id,
                          cells: {
                            title: item.title,
                            kind:
                              item.kind === 'incident' ? (
                                <StatusBadge kind="bad" icon={Siren} label="Incident" />
                              ) : (
                                <StatusBadge kind="ok" icon={CalendarClock} label="Maintenance" />
                              ),
                            services: item.services,
                            when: item.when,
                            duration: item.duration,
                          },
                        }))
                      : []
                  }
                  footer={footer}
                />
              ),
          },
        ]}
      />
      {(dialog === 'declare' || dialog === 'schedule') && (
        <DeclareDialog
          kind={dialog === 'declare' ? 'incident' : 'maintenance'}
          onClose={() => setDialog(undefined)}
          onDeclare={(kind, item) => {
            if (kind === 'incident') setDeclared((all) => [item, ...all]);
            else setScheduled((all) => [...all, item]);
            setDialog(undefined);
            setTab('current');
            say(
              kind === 'incident' ? 'Incident declared, banner published' : 'Maintenance scheduled',
            );
          }}
        />
      )}
      {dialog === 'maintenance' && (
        <ConfirmDialog
          title="Turn on maintenance mode?"
          icon={Construction}
          isDanger
          typeToConfirm="maintenance"
          reasonDefault="Database migration"
          confirmLabel="Turn on maintenance mode"
          onClose={() => setDialog(undefined)}
          onConfirm={() => {
            setMaintenance(true);
            setDialog(undefined);
            say('Maintenance mode on');
          }}
          facts={[
            {
              icon: CirclePause,
              text: 'No new run starts, on any AREA. The 41 runs in the queue wait.',
            },
            { icon: LoaderCircle, text: 'The 12 runs in progress go to the end.' },
            { icon: MonitorSmartphone, text: 'All users see the banner "AREA is in maintenance".' },
            {
              icon: RotateCcw,
              text: 'On the way out, triggers resume without catching up what happened meanwhile.',
            },
          ]}
        />
      )}
    </>,
  );
}

const meta = { title: 'Back-office/Screens/Incidents', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <IncidentsScreen /> };
export const History: Story = { render: () => <IncidentsScreen initialTab="history" /> };
export const DeclareIncident: Story = { render: () => <IncidentsScreen initialDialog="declare" /> };
export const MaintenanceConfirmation: Story = {
  render: () => <IncidentsScreen initialDialog="maintenance" />,
};
export const MaintenanceActive: Story = { render: () => <IncidentsScreen isInMaintenance /> };
export const Loading: Story = { render: () => <IncidentsScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <IncidentsScreen initialView="error" /> };
export const Empty: Story = { render: () => <IncidentsScreen initialView="empty" /> };
export const Support: Story = { render: () => <IncidentsScreen viewer="support" /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <IncidentsScreen /> };
