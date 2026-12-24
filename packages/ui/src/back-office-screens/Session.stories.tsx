import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  ArrowLeft,
  ClipboardCheck,
  Download,
  Eye,
  History,
  KeyRound,
  Layers,
  Link2,
  Lock,
  LogOut,
  Plug,
  ScrollText,
  Settings,
  Store,
  Trash2,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { RouterProvider } from 'react-aria-components';
import { AuthLayout } from '../components/AuthLayout';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { type Fact, FactList } from '../components/FactList';
import { FlowChain } from '../components/FlowChain';
import { ImpersonationBar } from '../components/ImpersonationBar';
import { KeyValue } from '../components/KeyValue';
import { Logo } from '../components/Logo';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { RunList, RunRow } from '../components/RunList';
import { RunTimeline } from '../components/RunTimeline';
import { type RunState, runStatus } from '../components/run-status';
import { SearchField } from '../components/SearchField';
import { SegmentedControl } from '../components/SegmentedControl';
import { ServiceDrop } from '../components/ServiceDrop';
import { SideNav } from '../components/SideNav';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { adminHref, openScreen, screenMeta } from './frame';

type Page = 'areas' | 'runs' | 'run' | 'reviews' | 'store' | 'services' | 'profile' | 'ended';

const closedFacts: readonly Fact[] = [
  { icon: Lock, text: 'See or change their password and second step' },
  { icon: Lock, text: 'See the access tokens of their services' },
  { icon: Lock, text: 'Change their email, delete their account' },
  { icon: Lock, text: 'Send a message or run an AREA in their place' },
];

interface Run {
  id: string;
  day: string;
  time: string;
  title: string;
  subtitle: string;
  marks: readonly string[];
  state: RunState;
  label: string;
  detail: string;
}

const release = ['Gh', 'Si', 'Di', 'Gm', 'Gc', 'Td'];

const runs: readonly Run[] = [
  {
    id: '1',
    day: 'Today',
    time: '14:32',
    title: 'Release published',
    subtitle: 'Release v2.4.0',
    marks: release,
    state: 'running',
    label: 'Running',
    detail: 'Step 4 of 6',
  },
  {
    id: '2',
    day: 'Today',
    time: '14:20',
    title: 'Issue triage',
    subtitle: 'Issue #212 “Crash at start”',
    marks: ['Gh', 'Si', 'Di', 'Gh'],
    state: 'succeeded',
    label: 'Succeeded',
    detail: '2.1 s',
  },
  {
    id: '3',
    day: 'Today',
    time: '09:10',
    title: 'Release published',
    subtitle: 'Release v2.3.9',
    marks: release,
    state: 'failed',
    label: 'Failed',
    detail: 'Gmail refused to send',
  },
  {
    id: '4',
    day: 'Yesterday',
    time: '18:04',
    title: 'My artist of the moment',
    subtitle: '“Ta reine”, Angèle',
    marks: ['Sp', 'Di'],
    state: 'succeeded',
    label: 'Succeeded',
    detail: '0.9 s',
  },
  {
    id: '5',
    day: 'Monday 14 December',
    time: '20:15',
    title: 'Twitch live',
    subtitle: 'Live of lea_live',
    marks: ['Tw', 'Di'],
    state: 'failed',
    label: 'Failed',
    detail: 'Twitch asks for a new authorization',
  },
];

const href = (page: Page) => `#app/${page}`;

interface ScreenProps {
  initialPage?: Page;
  onNavigate?: (href: string) => void;
}

/** The application of the user, as a team member sees it during a read-only access. */
function Session({ initialPage = 'runs', onNavigate }: ScreenProps) {
  const [page, setPage] = useState<Page>(initialPage);
  const [seconds, setSeconds] = useState(24 * 60 + 12);
  const [isBlocked, setBlocked] = useState(false);
  const [isClosed, setClosed] = useState(false);
  const [query, setQuery] = useState('');
  const [state, setState] = useState('all');

  useEffect(() => {
    const timer = setInterval(() => setSeconds((left) => Math.max(0, left - 1)), 1000);
    return () => clearInterval(timer);
  }, []);
  const current: Page = seconds === 0 ? 'ended' : page;

  const navigate = (to: string) => {
    if (to.startsWith('#app/')) {
      setPage(to.slice(5) as Page);
      setBlocked(false);
    } else if (onNavigate) onNavigate(to);
    else void openScreen(to);
  };
  const block = () => setBlocked(true);

  if (current === 'ended')
    return (
      <RouterProvider navigate={navigate}>
        <AuthLayout isCentered logo={<Logo />} cardLabel="Session ended">
          <div className="flex flex-col items-start gap-4">
            <span className="flex [&_svg]:size-5">
              <ServiceDrop mark="" icon={LogOut} color="curacao" size="lg" />
            </span>
            <h1 className="poster-section [font-size:3rem]">Session ended</h1>
            <Text>
              You no longer have access to the account of Léa Martin. The summary is written to the
              audit log and to their record.
            </Text>
            <KeyValue
              rows={[
                { label: 'Duration', value: '14 min, closed by Nadia Benali' },
                { label: 'Pages opened', value: '6: History, one run, Services, Twitch' },
                { label: 'Changes', value: 'None' },
                { label: 'Blocked attempts', value: '1: run again a failed run' },
                { label: 'Léa', value: 'Told at the opening, then a summary at the end' },
              ]}
            />
            <div className="flex flex-wrap gap-3">
              <Button label="Back to the record of Léa" icon={ArrowLeft} href={adminHref('user')} />
              <Button
                label="Audit log"
                icon={ScrollText}
                variant="soft"
                href={adminHref('audit')}
              />
            </div>
          </div>
        </AuthLayout>
      </RouterProvider>
    );

  const clock = `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
  const shown = runs.filter(
    (run) =>
      (state === 'all' || run.state === state) &&
      `${run.title} ${run.subtitle}`.toLowerCase().includes(query.toLowerCase()),
  );

  return (
    <RouterProvider navigate={navigate}>
      <ImpersonationBar
        title="AREA team · account of Léa Martin"
        detail="Read only · reason SUP-2318 · Nadia Benali"
        timeLeft={clock}
        timeLabel="Time left:"
        endLabel="End"
        onEnd={() => setPage('ended')}
      >
        <div className="flex flex-1 bg-ground text-ink max-md:flex-col">
          <SideNav
            label="Main"
            header={<Logo />}
            current={current === 'run' ? 'runs' : current}
            items={[
              { id: 'areas', label: 'My AREA', icon: Layers, href: href('areas') },
              { id: 'runs', label: 'History', icon: History, href: href('runs') },
              {
                id: 'reviews',
                label: 'Reviews',
                icon: ClipboardCheck,
                href: href('reviews'),
                count: 2,
              },
              { id: 'store', label: 'Store', icon: Store, href: href('store') },
              { id: 'services', label: 'Services', icon: Plug, href: href('services') },
            ]}
            secondaryItems={[
              { id: 'profile', label: 'Settings', icon: Settings, href: href('profile') },
            ]}
            account={{
              name: 'Léa Martin',
              detail: 'lea@example.com',
              initials: 'LM',
              href: href('profile'),
            }}
          />
          <main className="flex min-w-0 flex-1 flex-col gap-5 px-[clamp(16px,3vw,48px)] pt-6 pb-[96px]">
            {isBlocked && (
              <Banner icon={Eye} isLive>
                Read only: nothing was run again. Ask for access with changes from the back-office.
              </Banner>
            )}
            {current === 'runs' && (
              <>
                <PageHeader
                  title="History"
                  intro="Each time an AREA runs, you find here what it received, what it did and how long it took."
                />
                <div className="flex flex-wrap items-end gap-4">
                  <div className="w-full max-w-[380px]">
                    <SearchField
                      label="Search"
                      isLabelVisible
                      placeholder="AREA, service or value"
                      clearLabel="Clear the search"
                      value={query}
                      onChange={setQuery}
                    />
                  </div>
                  <SegmentedControl
                    label="State"
                    isLabelVisible
                    options={[
                      { id: 'all', label: 'All', count: runs.length },
                      {
                        id: 'succeeded',
                        label: 'Succeeded',
                        count: runs.filter((run) => run.state === 'succeeded').length,
                      },
                      {
                        id: 'failed',
                        label: 'Failed',
                        count: runs.filter((run) => run.state === 'failed').length,
                      },
                    ]}
                    selected={[state]}
                    onChange={([next]) => setState(next ?? 'all')}
                  />
                </div>
                {shown.length === 0 && (
                  <EmptyState size="compact" title="No run" body="No run matches these filters." />
                )}
                {[...new Set(shown.map((run) => run.day))].map((day) => (
                  <RunList key={day} title={day}>
                    {shown
                      .filter((run) => run.day === day)
                      .map((run) => (
                        <RunRow
                          key={run.id}
                          title={run.title}
                          subtitle={run.subtitle}
                          time={run.time}
                          chain={
                            <FlowChain
                              size="sm"
                              summary={`Services of ${run.title}: ${run.marks.join(', ')}`}
                              steps={run.marks.map((mark, index) => ({
                                id: `${mark}${index}`,
                                mark,
                              }))}
                              {...(run.state === 'failed' && { reached: 2 })}
                              {...(run.state === 'running' && { activeIndex: 3 })}
                            />
                          }
                          status={
                            <StatusBadge
                              kind={runStatus[run.state].kind}
                              icon={runStatus[run.state].icon}
                              label={run.label}
                            />
                          }
                          detail={run.detail}
                          href={href('run')}
                        />
                      ))}
                  </RunList>
                ))}
              </>
            )}
            {current === 'run' && (
              <>
                <PageHeader
                  title="Release published"
                  back={{ href: href('runs'), label: 'History' }}
                  meta={
                    <>
                      <StatusBadge
                        kind="bad"
                        icon={runStatus.failed.icon}
                        label="Failed at step 3 of 4"
                      />
                      <span>Thursday 17 December at 09:10 · 6 min 2 s · ex_7Hq2kV9</span>
                    </>
                  }
                  actions={<Button label="Run again" onPress={block} />}
                />
                <RunTimeline
                  label="Steps of the run"
                  steps={[
                    {
                      id: '1',
                      title: 'A release is published',
                      subtitle: 'GitHub · lea-martin/area',
                      mark: <ServiceDrop mark="Gh" color="cassis" />,
                      state: 'succeeded',
                      stateLabel: 'Succeeded',
                      time: '0.3 s',
                      attempts: '1 attempt',
                      panels: [
                        { title: 'Received', rows: [{ label: 'Version', value: 'v2.4.0' }] },
                      ],
                    },
                    {
                      id: '2',
                      title: 'Send a message',
                      subtitle: 'Discord · #announcements',
                      mark: <ServiceDrop mark="Di" color="mandarine" />,
                      state: 'succeeded',
                      stateLabel: 'Succeeded',
                      time: '0.8 s',
                      attempts: '1 attempt',
                    },
                    {
                      id: '3',
                      title: 'Send an email',
                      subtitle: 'Gmail · testers',
                      mark: <ServiceDrop mark="Gm" color="grenadine" />,
                      state: 'failed',
                      stateLabel: 'Failed',
                      attempts: '3 attempts',
                      detail: (
                        <Text>Gmail refused to send: the mailbox reached its daily limit.</Text>
                      ),
                    },
                    {
                      id: '4',
                      title: 'Create an event',
                      subtitle: 'Google Calendar',
                      mark: <ServiceDrop mark="Gc" />,
                      state: 'queued',
                      stateLabel: 'Not run',
                    },
                  ]}
                />
              </>
            )}
            {current === 'profile' && (
              <>
                <PageHeader title="Profile" />
                <Panel title="Password">
                  <Text>Changed 3 months ago.</Text>
                  <div>
                    <Button
                      label="Change the password"
                      icon={KeyRound}
                      variant="soft"
                      onPress={() => setClosed(true)}
                    />
                  </div>
                </Panel>
                <Panel title="Linked identities">
                  <DividedList label="Linked identities">
                    <DividedRow
                      title="Google"
                      subtitle="lea@example.com"
                      leading={<ServiceDrop mark="Go" />}
                      trailing={
                        <Button
                          label="Unlink"
                          icon={Link2}
                          variant="soft"
                          size="sm"
                          onPress={() => setClosed(true)}
                        />
                      }
                    />
                  </DividedList>
                </Panel>
                <Panel title="My data">
                  <div className="flex flex-wrap gap-3">
                    <Button
                      label="Export my data"
                      icon={Download}
                      variant="soft"
                      onPress={() => setClosed(true)}
                    />
                    <Button
                      label="Delete my account"
                      icon={Trash2}
                      variant="danger"
                      onPress={() => setClosed(true)}
                    />
                  </div>
                </Panel>
              </>
            )}
            {(current === 'areas' ||
              current === 'reviews' ||
              current === 'store' ||
              current === 'services') && (
              <EmptyState
                title="Not part of this prototype"
                body="The team member sees the page of the user, read only."
              />
            )}
          </main>
        </div>
      </ImpersonationBar>
      <Dialog
        isOpen={isClosed}
        onOpenChange={setClosed}
        title="Closed during the access"
        icon={Lock}
        color="curacao"
        size="md"
        actions={<Button label="I understand" onPress={() => setClosed(false)} />}
      >
        <Text>
          During an access of the AREA team, what touches the security of the account stays closed,
          even with changes allowed.
        </Text>
        <FactList facts={closedFacts} />
        <Text variant="caption">
          If Léa must make one of these changes, send them the link from the ticket: they will do it
          themselves.
        </Text>
      </Dialog>
    </RouterProvider>
  );
}

const meta: Meta = { title: 'Back-office/Screens/Session', ...screenMeta };

export default meta;

export const Default: StoryObj<ScreenProps> = { render: (args) => <Session {...args} /> };
export const BlockedRun: StoryObj = { render: () => <Session initialPage="run" /> };
export const ClosedAction: StoryObj = { render: () => <Session initialPage="profile" /> };
export const Ended: StoryObj = { render: () => <Session initialPage="ended" /> };
