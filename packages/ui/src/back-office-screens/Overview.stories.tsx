import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  ArrowRight,
  Bell,
  Box,
  CircleAlert,
  CircleCheck,
  CircleHelp,
  Clock,
  Database,
  Play,
  RotateCw,
  ScrollText,
  Server,
  Stamp,
  TriangleAlert,
  UserCog,
  Zap,
} from 'lucide-react';
import { useState } from 'react';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { CardGrid } from '../components/CardGrid';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { Heading } from '../components/Heading';
import { HeroCallout } from '../components/HeroCallout';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { ServiceDrop } from '../components/ServiceDrop';
import { Skeleton } from '../components/Skeleton';
import { StatTile } from '../components/StatTile';
import { StatusBadge } from '../components/StatusBadge';
import { StatusCard } from '../components/StatusCard';
import { Timeline } from '../components/Timeline';
import {
  AdminFrame,
  type AdminFrameProps,
  type AdminPage,
  type AdminRole,
  adminHref,
  screenMeta,
} from './frame';

const health = [
  { id: 'api', title: 'API', icon: Server, detail: 'p95 182 ms · 0.02% errors' },
  { id: 'triggers', title: 'Triggers', icon: Zap, detail: '41 checks queued' },
  {
    id: 'reactions',
    title: 'Reactions',
    icon: Play,
    detail: 'The queue is 2 min late',
    isDegraded: true,
  },
  { id: 'push', title: 'Push notifications', icon: Bell, detail: '99.1% delivered today' },
  { id: 'database', title: 'Database', icon: Database, detail: '38% of the space used' },
  { id: 'redis', title: 'Redis queue', icon: Box, detail: '12 MB · 0 rejected' },
];

const actions = [
  {
    id: '1',
    time: '09:41',
    author: 'Camille Roux',
    title: 'ran 3 executions again',
    text: 'Permanent failures · “After the Gmail fix”',
  },
  {
    id: '2',
    time: '09:12',
    author: 'Camille Roux',
    title: 'set the Twitch interval to 60 s',
    text: 'Twitch service',
  },
  {
    id: '3',
    time: 'Yesterday 18:20',
    author: 'Hugo Petit',
    title: 'paused an AREA',
    text: '“Deployment alert”, Sarah Cohen · “Looping webhook, 4,000 calls/h”',
  },
  {
    id: '4',
    time: 'Yesterday 11:02',
    author: 'Nadia Benali',
    title: 'exported the log',
    text: 'Audit log',
  },
];

interface ScreenProps
  extends Pick<
    AdminFrameProps,
    'environment' | 'initialSearch' | 'isMenuDefaultOpen' | 'onNavigate'
  > {
  viewer?: AdminRole;
  data?: 'ready' | 'loading' | 'error' | 'empty';
}

function Overview({ viewer = 'admin', data = 'ready', ...frame }: ScreenProps) {
  const [status, setStatus] = useState(data);
  const seesPlatform = viewer !== 'support';
  const to = (page: AdminPage) => adminHref(page);

  return (
    <AdminFrame current="overview" viewer={viewer} {...frame}>
      {viewer === 'support' && (
        <Banner icon={UserCog}>
          <b>Support role.</b> You see users, AREAs and runs, and you can act on them. The other
          sections are hidden; what asks for another role stays visible, disabled, with the reason.
        </Banner>
      )}
      <PageHeader title="Overview" intro="Sunday 20 December, 09:41 · updated 12 s ago" />
      {status === 'error' && (
        <EmptyState
          size="compact"
          icon={TriangleAlert}
          title="The overview could not be loaded"
          body="The admin server did not answer (error 503). Nothing was changed."
          lead="Reference: adm-7f3k2"
          action={<Button label="Try again" icon={RotateCw} onPress={() => setStatus('ready')} />}
        />
      )}
      {status === 'loading' ? (
        <>
          <p role="status" className="sr-only">
            Loading the overview
          </p>
          <Skeleton rows={2} height="item" />
          <Skeleton rows={6} height="row" />
        </>
      ) : (
        <>
          {status === 'ready' && (
            <StatusCard
              icon={Stamp}
              tone="orgeat"
              title="3 pending approvals"
              detail="Deletion of an account, message to everyone, Webhook disabled in production"
              href={to('approvals')}
            />
          )}
          <div className="flex flex-wrap items-end justify-between gap-3">
            <Heading level={2}>Server health</Heading>
            {seesPlatform && (
              <Button
                label="Infrastructure"
                icon={Server}
                variant="soft"
                size="sm"
                href={to('infrastructure')}
              />
            )}
          </div>
          <CardGrid size="sm">
            {health.map((part) => (
              <StatusCard
                key={part.id}
                icon={part.icon}
                title={part.title}
                tone={status === 'error' || part.isDegraded ? 'orgeat' : 'pistache'}
                badge={
                  status === 'error' ? (
                    <StatusBadge kind="neutral" icon={CircleHelp} label="Unknown state" />
                  ) : part.isDegraded && status === 'ready' ? (
                    <StatusBadge kind="warn" icon={TriangleAlert} label="Degraded" />
                  ) : (
                    <StatusBadge kind="ok" icon={CircleCheck} label="OK" />
                  )
                }
                detail={
                  status === 'empty'
                    ? 'No call yet'
                    : status === 'error'
                      ? 'No figure'
                      : part.detail
                }
                href={to(seesPlatform ? 'infrastructure' : 'incidents')}
              />
            ))}
          </CardGrid>
        </>
      )}
      {status === 'empty' && (
        <EmptyState
          title="Nothing has run today"
          body="No run, no failure to handle, no admin action. The figures appear with the first AREA triggered."
        />
      )}
      {status === 'ready' && (
        <>
          <Heading level={2}>Runs of the day</Heading>
          <CardGrid size="sm">
            <StatTile
              badge={<StatusBadge kind="ok" icon={CircleCheck} label="Succeeded" />}
              value="18,204"
              linkLabel="See in Runs"
              href={to('runs')}
            />
            <StatTile
              badge={<StatusBadge kind="bad" icon={CircleAlert} label="Failed" />}
              value="312"
              linkLabel="See in Runs"
              href={to('runs')}
            />
            <StatTile
              badge={<StatusBadge kind="neutral" icon={Clock} label="Queued" />}
              value="41"
              linkLabel="See in Runs"
              href={to('runs')}
            />
          </CardGrid>
          <HeroCallout
            value="27"
            title="permanent failures to handle"
            detail="No more attempt planned. 19 come from Gmail (sending limit), 8 from Twitch (expired tokens)."
            action={
              <Button
                label="Handle the failures"
                icon={ArrowRight}
                variant="cassis"
                href={to('runs')}
              />
            }
          />
          <div className="grid items-start gap-4 xl:grid-cols-2">
            <Panel
              title="Third-party services failing"
              {...(seesPlatform && {
                actions: <Button label="Services" variant="soft" size="sm" href={to('services')} />,
              })}
            >
              <DividedList label="Third-party services failing">
                <DividedRow
                  title="Twitch"
                  subtitle="38% of calls refused: expired tokens"
                  leading={<ServiceDrop mark="Tw" color="litchi" />}
                  trailing={<StatusBadge kind="bad" icon={CircleAlert} label="Failing" />}
                />
                <DividedRow
                  title="Discord"
                  subtitle="Slow answers, 4% errors since 08:50"
                  leading={<ServiceDrop mark="Di" color="curacao" />}
                  trailing={<StatusBadge kind="warn" icon={TriangleAlert} label="Degraded" />}
                />
              </DividedList>
            </Panel>
            {seesPlatform && (
              <Panel
                title="Latest actions"
                actions={
                  <Button
                    label="Log"
                    icon={ScrollText}
                    variant="soft"
                    size="sm"
                    href={to('audit')}
                  />
                }
              >
                <Timeline variant="log" days={[{ id: 'latest', events: actions }]} />
              </Panel>
            )}
          </div>
        </>
      )}
    </AdminFrame>
  );
}

const meta: Meta = { title: 'Back-office/Screens/Overview', ...screenMeta };

export default meta;

export const Default: StoryObj<ScreenProps> = { render: (args) => <Overview {...args} /> };
export const Loading: StoryObj = { render: () => <Overview data="loading" /> };
export const Failed: StoryObj = { render: () => <Overview data="error" /> };
export const Empty: StoryObj = { render: () => <Overview data="empty" /> };
export const Support: StoryObj = { render: () => <Overview viewer="support" /> };
export const Staging: StoryObj = { render: () => <Overview environment="staging" /> };
export const Search: StoryObj = { render: () => <Overview initialSearch="léa" /> };
export const SearchWithoutResult: StoryObj = { render: () => <Overview initialSearch="zzq" /> };
export const PhoneMenu: StoryObj = {
  render: () => <Overview isMenuDefaultOpen />,
  globals: { theme: 'system', viewport: { value: 'mobile2' } },
};
