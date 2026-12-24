import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Ban,
  Bell,
  BellOff,
  CalendarClock,
  Check,
  Filter,
  Languages,
  Link2,
  Pencil,
  Plus,
  RotateCw,
  Send,
  Smartphone,
  TriangleAlert,
  UserCheck,
  Users,
  X,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { ChoiceCardGroup } from '../components/ChoiceCardGroup';
import { DataTable, type Sort } from '../components/DataTable';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { Notice } from '../components/Notice';
import { NotificationPreview } from '../components/NotificationPreview';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { SearchField } from '../components/SearchField';
import { SegmentedControl } from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { StatTile } from '../components/StatTile';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { TagField } from '../components/TagField';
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

interface Sending {
  id: string;
  title: string;
  to: string;
  status: 'partial' | 'scheduled' | 'sent' | 'cancelled';
  when: string;
  order: number;
  delivered?: number;
  failed?: number;
  opened?: number;
}

const history: readonly Sending[] = [
  {
    id: 'twitch',
    title: 'Twitch: reconnect your account',
    to: 'Segment · Twitch, fr',
    status: 'partial',
    when: 'Today 09:20',
    order: 6,
    delivered: 2104,
    failed: 212,
    opened: 640,
  },
  {
    id: 'maintenance',
    title: 'Maintenance Sunday 6:00',
    to: 'Everyone',
    status: 'scheduled',
    when: 'Sat 20 Dec, 18:00',
    order: 5,
  },
  {
    id: 'reviews',
    title: 'New: reviews',
    to: 'Segment · iOS, inactive 30 d',
    status: 'sent',
    when: 'Tue 15 Dec',
    order: 4,
    delivered: 3980,
    failed: 41,
    opened: 1122,
  },
  {
    id: 'test',
    title: 'Test',
    to: 'Camille Roux · 1 device',
    status: 'sent',
    when: 'Tue 15 Dec',
    order: 3,
    delivered: 1,
    failed: 0,
    opened: 1,
  },
  {
    id: 'release',
    title: 'Your release is online',
    to: 'Chosen users · 3',
    status: 'cancelled',
    when: 'Mon 14 Dec',
    order: 2,
  },
  {
    id: 'android',
    title: 'Welcome on Android',
    to: 'Segment · Android',
    status: 'sent',
    when: '2 Dec',
    order: 1,
    delivered: 8112,
    failed: 96,
  },
];

const badges = {
  partial: <StatusBadge kind="warn" icon={TriangleAlert} label="Partly delivered" />,
  scheduled: <StatusBadge kind="ok" icon={CalendarClock} label="Scheduled" />,
  sent: <StatusBadge kind="ok" icon={Send} label="Sent" />,
  cancelled: <StatusBadge kind="neutral" icon={X} label="Cancelled" />,
};

const number = (value: number | undefined) =>
  value === undefined ? '—' : value.toLocaleString('en-GB').replace(',', ' ');

type Audience = 'everyone' | 'segment' | 'users' | 'devices';

interface Segment {
  platform: string;
  language: string;
  service: string;
  inactive: string;
}

const twitchSegment: Segment = {
  platform: 'both',
  language: 'fr',
  service: 'twitch',
  inactive: '',
};

interface Devices {
  id: string;
  name: string;
  owner: string;
  accepts: boolean;
}

const devices: readonly Devices[] = [
  { id: 'iphone', name: 'iPhone 15 Pro', owner: 'Léa Martin · iOS 26.2', accepts: true },
  {
    id: 'pixel',
    name: 'Pixel 8',
    owner: 'Léa Martin · notifications turned off on Android',
    accepts: false,
  },
];

/** How many devices the criteria reach. The numbers are those of the boards. */
function reach(
  audience: Audience,
  segment: Segment,
  users: readonly string[],
  ids: readonly string[],
) {
  if (audience === 'everyone') return 24902;
  if (audience === 'users')
    return users.length === 0 ? 0 : devices.filter((device) => device.accepts).length;
  if (audience === 'devices') return ids.length;
  if (segment.inactive === '90' && segment.platform === 'android' && segment.language === 'en')
    return 0;
  const platform = { both: 2316, ios: 1410, android: 906 }[segment.platform] ?? 2316;
  return Math.round(
    platform * (segment.language === 'en' ? 0.2 : 1) * (segment.inactive ? 0.3 : 1),
  );
}

interface ComposeProps {
  isBlank: boolean;
  initialAudience: Audience;
  initialSegment: Segment;
  isConfirming: boolean;
  say: (message: string) => void;
  onSent: (sending: Sending) => void;
}

function Compose({
  isBlank,
  initialAudience,
  initialSegment,
  isConfirming,
  say,
  onSent,
}: ComposeProps) {
  const [language, setLanguage] = useState('fr');
  const [languages, setLanguages] = useState(['fr', 'en']);
  const [texts, setTexts] = useState<Record<string, { title: string; body: string }>>(
    isBlank
      ? {}
      : {
          fr: {
            title: 'Twitch : reconnecte ton compte',
            body: 'Twitch a retiré l’accès d’AREA. Tes AREA Twitch sont en pause : reconnecte-le en 10 secondes.',
          },
          en: {
            title: 'Twitch: reconnect your account',
            body: 'Twitch removed the access of AREA. Your Twitch AREAs are paused: reconnect it in 10 seconds.',
          },
        },
  );
  const [target, setTarget] = useState('twitch');
  const [audience, setAudience] = useState<Audience>(initialAudience);
  const [segment, setSegment] = useState(initialSegment);
  const [hasPlan, setHasPlan] = useState(false);
  const [plan, setPlan] = useState('any');
  const [users, setUsers] = useState(['Léa Martin']);
  const [ids, setIds] = useState<string[]>([]);
  const [timing, setTiming] = useState('now');
  const [date, setDate] = useState('2026-12-26T18:00');
  const [confirming, setConfirming] = useState(isConfirming);

  const text = texts[language] ?? { title: '', body: '' };
  const write = (change: Partial<typeof text>) =>
    setTexts((all) => ({ ...all, [language]: { ...text, ...change } }));
  const count = reach(audience, segment, users, ids);
  const isEmpty = text.title.trim() === '' || text.body.trim() === '';
  const isEveryone = audience === 'everyone';
  const criterion = (key: keyof Segment, value: string) =>
    setSegment((all) => ({ ...all, [key]: value }));
  const names: Record<string, string> = { fr: 'French', en: 'English', es: 'Spanish' };

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-5 min-[1100px]:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <div className="flex flex-col gap-5">
        <Panel title="Write">
          <div className="flex flex-wrap items-center gap-2">
            <SegmentedControl
              label="Language"
              selected={[language]}
              onChange={([next]) => next && setLanguage(next)}
              options={languages.map((id) => ({
                id,
                label: names[id] ?? id,
                ...(texts[id]?.title && { icon: Check }),
              }))}
            />
            {!languages.includes('es') && (
              <Button
                label="Language"
                icon={Plus}
                variant="soft"
                size="sm"
                onPress={() => {
                  setLanguages([...languages, 'es']);
                  setLanguage('es');
                }}
              />
            )}
          </div>
          <TextField
            label="Title"
            value={text.title}
            onChange={(title) => write({ title })}
            hint={`${text.title.length} / 50 characters`}
          />
          <TextField
            label="Text"
            isMultiline
            placeholder="What the person reads on their screen"
            value={text.body}
            onChange={(body) => write({ body })}
            hint={`${text.body.length} / 178 characters · beyond that, iOS cuts the text`}
          />
          <Select
            label="Opens in the app"
            icon={Link2}
            placeholder="Choose a place"
            value={target}
            onChange={setTarget}
            options={[
              { id: 'twitch', label: 'My services, on Twitch' },
              { id: 'areas', label: 'My AREAs' },
              { id: 'home', label: 'Home' },
            ]}
          />
        </Panel>
        <Panel title="Recipients">
          <ChoiceCardGroup
            label="Who receives it"
            columns={2}
            value={audience}
            onChange={(next) => setAudience(next as Audience)}
            choices={[
              {
                id: 'everyone',
                title: 'Everyone',
                description: 'All registered devices',
                icon: Users,
              },
              {
                id: 'segment',
                title: 'A segment',
                description: 'Platform, language, service, inactivity',
                icon: Filter,
              },
              {
                id: 'users',
                title: 'Chosen users',
                description: 'By name or e-mail',
                icon: UserCheck,
              },
              {
                id: 'devices',
                title: 'Precise devices',
                description: 'By device identifier',
                icon: Smartphone,
              },
            ]}
          />
          {audience === 'segment' && (
            <>
              <Text variant="caption" tone="muted">
                The segment: all these criteria at once
              </Text>
              <FilterBar label="Criteria of the segment">
                <FilterSelect
                  label="Platform"
                  isActive
                  value={segment.platform}
                  onChange={(value) => criterion('platform', value)}
                  options={[
                    { id: 'both', label: 'iOS and Android' },
                    { id: 'ios', label: 'iOS' },
                    { id: 'android', label: 'Android' },
                  ]}
                />
                <FilterSelect
                  label="Language"
                  isActive
                  value={segment.language}
                  onChange={(value) => criterion('language', value)}
                  options={[
                    { id: 'fr', label: 'French' },
                    { id: 'en', label: 'English' },
                  ]}
                />
                <FilterSelect
                  label="Connected service"
                  isActive
                  value={segment.service}
                  onChange={(value) => criterion('service', value)}
                  options={[
                    { id: 'twitch', label: 'Twitch' },
                    { id: 'github', label: 'GitHub' },
                    { id: 'discord', label: 'Discord' },
                  ]}
                />
                <FilterSelect
                  label="Inactive for"
                  isActive={segment.inactive !== ''}
                  value={segment.inactive}
                  onChange={(value) => criterion('inactive', value)}
                  options={[
                    { id: '', label: '—' },
                    { id: '30', label: '30 days' },
                    { id: '90', label: '90 days' },
                  ]}
                />
                {hasPlan && (
                  <FilterSelect
                    label="Plan"
                    value={plan}
                    onChange={setPlan}
                    options={[
                      { id: 'any', label: '—' },
                      { id: 'free', label: 'Free' },
                      { id: 'team', label: 'Team' },
                    ]}
                  />
                )}
              </FilterBar>
              {!hasPlan && (
                <div>
                  <Button
                    label="Criterion"
                    icon={Plus}
                    variant="soft"
                    size="sm"
                    onPress={() => setHasPlan(true)}
                  />
                </div>
              )}
            </>
          )}
          {audience === 'users' && (
            <>
              <TagField
                label="Users"
                values={users}
                onChange={setUsers}
                removeLabel={(value) => `Remove ${value}`}
                placeholder="Add someone"
              />
              {users.length > 0 && (
                <DividedList label="Their devices">
                  {devices.map((device) => (
                    <DividedRow
                      key={device.id}
                      title={device.name}
                      subtitle={device.owner}
                      trailing={
                        device.accepts ? (
                          <StatusBadge kind="ok" icon={Bell} label="Will receive" />
                        ) : (
                          <StatusBadge kind="neutral" icon={BellOff} label="Will not receive" />
                        )
                      }
                    />
                  ))}
                </DividedList>
              )}
            </>
          )}
          {audience === 'devices' && (
            <TagField
              label="Device identifiers"
              values={ids}
              onChange={setIds}
              removeLabel={(value) => `Remove ${value}`}
              placeholder="dev_…"
            />
          )}
        </Panel>
      </div>
      <div className="flex flex-col gap-5">
        <Panel title="Targeted devices">
          <p className="poster-section [font-size:3.4rem] tabular-nums">{number(count)}</p>
          {count === 0 ? (
            <Notice
              kind="warning"
              title="No device matches"
              body="Nobody matches all the criteria at once. Remove a criterion."
            />
          ) : (
            <Text variant="label" tone="muted">
              {audience === 'users'
                ? 'Léa Martin turned notifications off on one device: it is not contacted, and nothing forces the sending.'
                : '203 devices excluded: notifications turned off by their owner.'}
            </Text>
          )}
          <SegmentedControl
            label="When"
            selected={[timing]}
            onChange={([next]) => next && setTiming(next)}
            options={[
              { id: 'now', label: 'Now' },
              { id: 'later', label: 'Schedule', icon: CalendarClock },
            ]}
          />
          {timing === 'later' && (
            <TextField
              label="Date and time"
              type="datetime-local"
              value={date}
              onChange={setDate}
            />
          )}
          <Button
            label="Send me a test"
            icon={Smartphone}
            variant="soft"
            size="sm"
            isDisabled={isEmpty}
            onPress={() => say('Test sent to your devices')}
          />
          <Button
            label={
              count === 0 || isEmpty
                ? 'Send'
                : timing === 'later'
                  ? 'Schedule the sending'
                  : `Send to ${number(count)} device${count === 1 ? '' : 's'}`
            }
            icon={Send}
            size="sm"
            isDisabled={count === 0 || isEmpty}
            onPress={() => setConfirming(true)}
          />
          {(count === 0 || isEmpty) && (
            <Text variant="caption" tone="muted">
              {isEmpty
                ? 'Add a title and a text to be able to send.'
                : 'Change the recipients to reach at least one device.'}
            </Text>
          )}
        </Panel>
        <Panel title="Preview">
          <NotificationPreview
            platform="ios"
            caption="iOS · lock screen, 361 pt"
            appName="AREA"
            time="now"
            title={text.title || 'Title of the notification'}
            body={text.body || 'The text will show here.'}
          />
          <NotificationPreview
            platform="android"
            caption="Android · notification shade, 380 dp"
            appName="AREA"
            time="now"
            title={text.title || 'Title of the notification'}
            body={text.body || 'The text will show here.'}
          />
        </Panel>
      </div>
      {confirming && (
        <ConfirmDialog
          title={isEveryone ? 'Send to all users?' : `Send to ${number(count)} devices?`}
          icon={isEveryone ? TriangleAlert : Send}
          isDanger={isEveryone}
          isTwoPerson={isEveryone}
          {...(isEveryone && {
            typeToConfirm: 'All users',
            reasonDefault: 'Maintenance planned on Sunday 27 December at 06:00',
          })}
          confirmLabel={isEveryone ? 'Propose the sending' : 'Send'}
          onClose={() => setConfirming(false)}
          onConfirm={() => {
            setConfirming(false);
            onSent({
              id: `new-${Date.now()}`,
              title: text.title,
              to: isEveryone ? 'Everyone' : `${number(count)} devices`,
              status: timing === 'later' || isEveryone ? 'scheduled' : 'sent',
              when: timing === 'later' ? date.replace('T', ' ') : 'Just now',
              order: 100,
              ...(timing === 'now' && !isEveryone && { delivered: count, failed: 0 }),
            });
            say(
              isEveryone
                ? 'Sending proposed, waiting for another administrator'
                : 'Notification sent',
            );
          }}
          facts={[
            {
              icon: Send,
              text: isEveryone
                ? '18 240 users, 24 902 devices: iOS 15 118, Android 9 784.'
                : `${number(count)} devices receive it.`,
            },
            { icon: Languages, text: 'Everyone gets the version of their language.' },
            { icon: Ban, text: 'Cannot be called back once sent.' },
          ]}
        />
      )}
    </div>
  );
}

interface NotificationsProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialTab?: 'write' | 'history';
  initialDetail?: string;
  initialAudience?: Audience;
  initialSegment?: Segment;
  isBlank?: boolean;
  isConfirming?: boolean;
}

function NotificationsScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialTab = 'write',
  initialDetail,
  initialAudience = 'segment',
  initialSegment = twitchSegment,
  isBlank = false,
  isConfirming = false,
}: NotificationsProps) {
  const [items, setItems] = useState<readonly Sending[]>(initialView === 'empty' ? [] : history);
  const [tab, setTab] = useState<string>(initialTab);
  const [detail, setDetail] = useState(initialDetail);
  const [query, setQuery] = useState('');
  const [status, setStatus] = useState('all');
  const [period, setPeriod] = useState('30');
  const [sort, setSort] = useState<Sort>({ key: 'when', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [isResending, setResending] = useState(false);
  const [isResent, setResent] = useState(false);
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();
  useSlash();

  const frame = (children: ReactNode) => (
    <AdminFrame
      current="notifications"
      viewer={viewer}
      onNavigate={(href) => {
        if (href === adminHref('notifications')) setDetail(undefined);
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
        <NotInRole section="Notifications" roles="Product and Administrator" />
      </>,
    );

  const open = items.find((item) => item.id === detail);
  if (open) {
    return frame(
      <>
        <PageHeader
          title={open.title}
          back={{ href: adminHref('notifications'), label: 'History' }}
          intro={`${open.when} by Camille Roux · ${open.to}`}
          actions={
            open.status === 'partial' && !isResent ? (
              <Button
                label="Send again to the 11 temporary failures"
                icon={RotateCw}
                size="sm"
                onPress={() => setResending(true)}
              />
            ) : undefined
          }
        />
        {open.status === 'partial' && (
          <Notice
            kind={isResent ? 'info' : 'warning'}
            title={
              isResent
                ? 'Sent again to 11 devices'
                : 'Partly delivered: 212 of 2 316 devices received nothing'
            }
            body="Only the 11 temporary refusals can be sent again. The other devices can no longer be reached."
          />
        )}
        <div className="grid gap-3 sm:grid-cols-4">
          <StatTile
            badge={<StatusBadge kind="ok" icon={Send} label="Targeted" />}
            value={number((open.delivered ?? 0) + (open.failed ?? 0))}
          />
          <StatTile
            badge={<StatusBadge kind="ok" icon={Check} label="Delivered" />}
            value={number(open.delivered)}
          />
          <StatTile
            badge={<StatusBadge kind="bad" icon={X} label="Failed" />}
            value={number(open.failed)}
          />
          <StatTile
            badge={<StatusBadge kind="ok" icon={Check} label="Opened" />}
            value={number(open.opened)}
          />
        </div>
        {open.status === 'partial' && (
          <Panel title="Why 212 failures">
            <DividedList>
              <DividedRow
                title="Device unregistered"
                subtitle="The app was removed or reinstalled: the device leaves the list."
                trailing="160"
              />
              <DividedRow
                title="Notifications refused by the system"
                subtitle="The owner turned them off since the last check."
                trailing="41"
              />
              <DividedRow
                title="Temporary refusal of the sending service"
                subtitle={'Apple or Google answered "try again later".'}
                trailing="11"
              />
            </DividedList>
            <Text variant="caption" tone="muted">
              No device identifier nor sending token is shown.
            </Text>
          </Panel>
        )}
        {isResending && (
          <ConfirmDialog
            title="Send again to 11 devices?"
            icon={RotateCw}
            confirmLabel="Send again"
            facts={[{ icon: RotateCw, text: 'Only the temporary refusals are tried again.' }]}
            onClose={() => setResending(false)}
            onConfirm={() => {
              setResending(false);
              setResent(true);
              say('Sent again to 11 devices');
            }}
          />
        )}
      </>,
    );
  }

  const found = items.filter(
    (item) =>
      matches(item.title, query) &&
      (status === 'all' || item.status === status) &&
      (period !== '7' || item.order >= 5),
  );
  const { shown, footer } = paginate(
    sorted(found, sort, (item, key) =>
      key === 'when' ? item.order : (item[key as keyof Sending] ?? -1),
    ),
    page,
    setPage,
    { size: 10, noun: 'sendings' },
  );

  return frame(
    <>
      <PageHeader
        title="Notifications"
        intro={
          tab === 'write'
            ? 'One notification per language. It opens in the application, at the chosen place.'
            : 'Sent, scheduled and cancelled. "Opened" stays empty when the system does not say.'
        }
      />
      <Tabs
        label="Notifications"
        variant="pills"
        selected={tab}
        onChange={setTab}
        items={[
          {
            id: 'write',
            label: 'Write',
            content:
              view === 'error' ? (
                <LoadError what="The recipients" reference="adm-n4p8w" onRetry={retry} />
              ) : view === 'loading' ? (
                <LoadingCards label="Loading the recipients" />
              ) : (
                <Compose
                  isBlank={isBlank}
                  initialAudience={initialAudience}
                  initialSegment={initialSegment}
                  isConfirming={isConfirming}
                  say={say}
                  onSent={(sending) => setItems((all) => [sending, ...all])}
                />
              ),
          },
          {
            id: 'history',
            label: 'History',
            content:
              items.length === 0 && view !== 'loading' && view !== 'error' ? (
                <EmptyState
                  size="compact"
                  icon={Bell}
                  title="No notification"
                  body="Nothing was sent from the back-office yet. Sendings and schedules will show here."
                  action={
                    <Button label="Write" icon={Pencil} size="sm" onPress={() => setTab('write')} />
                  }
                />
              ) : (
                <div className="flex flex-col gap-4">
                  <FilterBar label="Filter the sendings">
                    <SearchField
                      label="Search a title"
                      clearLabel="Clear the search"
                      placeholder="Title"
                      shortcut="/"
                      value={query}
                      onChange={setQuery}
                    />
                    <FilterSelect
                      label="Status"
                      value={status}
                      onChange={setStatus}
                      isActive={status !== 'all'}
                      options={[
                        { id: 'all', label: 'All' },
                        { id: 'sent', label: 'Sent' },
                        { id: 'partial', label: 'Partly delivered' },
                        { id: 'scheduled', label: 'Scheduled' },
                        { id: 'cancelled', label: 'Cancelled' },
                      ]}
                    />
                    <FilterSelect
                      label="Period"
                      value={period}
                      onChange={setPeriod}
                      options={[
                        { id: '7', label: '7 days' },
                        { id: '30', label: '30 days' },
                      ]}
                    />
                    <Button label="Write" icon={Pencil} size="sm" onPress={() => setTab('write')} />
                  </FilterBar>
                  {view === 'error' ? (
                    <LoadError what="The history" reference="adm-n4p8w" onRetry={retry} />
                  ) : (
                    <DataTable
                      label="Sendings"
                      isLoading={view === 'loading'}
                      loadingLabel="Loading the history"
                      emptyLabel="No sending matches these filters."
                      sort={sort}
                      onSortChange={setSort}
                      onRowAction={setDetail}
                      columns={[
                        { key: 'title', label: 'Title', isSortable: true },
                        { key: 'to', label: 'Recipients', isSortable: true, isHiddenOnSmall: true },
                        { key: 'status', label: 'Status', isSortable: true },
                        { key: 'when', label: 'When', isSortable: true, isHiddenOnSmall: true },
                        {
                          key: 'delivered',
                          label: 'Delivered',
                          isSortable: true,
                          align: 'end',
                          isHiddenOnMedium: true,
                        },
                        {
                          key: 'failed',
                          label: 'Failed',
                          isSortable: true,
                          align: 'end',
                          isHiddenOnSmall: true,
                        },
                        {
                          key: 'opened',
                          label: 'Opened',
                          isSortable: true,
                          align: 'end',
                          isHiddenOnMedium: true,
                        },
                      ]}
                      rows={
                        view === 'loading'
                          ? []
                          : shown.map((item) => ({
                              id: item.id,
                              cells: {
                                title: item.title,
                                to: item.to,
                                status: badges[item.status],
                                when: item.when,
                                delivered: number(item.delivered),
                                failed: (
                                  <Text as="span" tone={item.failed ? 'danger' : 'default'}>
                                    {number(item.failed)}
                                  </Text>
                                ),
                                opened: number(item.opened),
                              },
                            }))
                      }
                      footer={footer}
                    />
                  )}
                </div>
              ),
          },
        ]}
      />
      {tab === 'write' && isBlank && (
        <Banner icon={Bell}>Nothing is written yet: the preview shows placeholders.</Banner>
      )}
    </>,
  );
}

const meta = { title: 'Back-office/Screens/Notifications', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <NotificationsScreen /> };
export const BlankForm: Story = { render: () => <NotificationsScreen isBlank /> };
export const NoDevice: Story = {
  render: () => (
    <NotificationsScreen
      initialSegment={{ platform: 'android', language: 'en', service: 'twitch', inactive: '90' }}
    />
  ),
};
export const ChosenUsers: Story = { render: () => <NotificationsScreen initialAudience="users" /> };
export const SendToEveryone: Story = {
  render: () => <NotificationsScreen initialAudience="everyone" isConfirming />,
};
export const History: Story = { render: () => <NotificationsScreen initialTab="history" /> };
export const HistoryEmpty: Story = {
  render: () => <NotificationsScreen initialTab="history" initialView="empty" />,
};
export const PartialDelivery: Story = {
  render: () => <NotificationsScreen initialTab="history" initialDetail="twitch" />,
};
export const Loading: Story = { render: () => <NotificationsScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <NotificationsScreen initialView="error" /> };
export const Support: Story = { render: () => <NotificationsScreen viewer="support" /> };
export const Tablet1024: Story = {
  ...atWidth('tablet1024'),
  render: () => <NotificationsScreen />,
};
export const Phone390: Story = { ...atWidth('phone390'), render: () => <NotificationsScreen /> };
