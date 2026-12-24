import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Ban,
  BookmarkPlus,
  CircleCheck,
  Download,
  Link2,
  Mail,
  Monitor,
  RotateCw,
  SearchX,
  Smartphone,
  TabletSmartphone,
  TriangleAlert,
  UserCog,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Avatar } from '../components/Avatar';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { Code } from '../components/Code';
import { type DataColumn, DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { Icon } from '../components/Icon';
import { Identity } from '../components/Identity';
import { Kbd } from '../components/Kbd';
import { KeyValue } from '../components/KeyValue';
import { PageHeader } from '../components/PageHeader';
import { Pagination } from '../components/Pagination';
import { RadioGroup } from '../components/RadioGroup';
import { SavedViews } from '../components/SavedViews';
import { SearchField } from '../components/SearchField';
import { StatusBadge } from '../components/StatusBadge';
import { TextField } from '../components/TextField';
import { createToasts, ToastRegion } from '../components/Toast';
import { AdminFrame, type AdminRole, adminHref, openScreen, screenMeta } from './frame';

const toasts = createToasts();

type Platform = 'web' | 'ios' | 'android';
type State = 'active' | 'disabled' | 'unconfirmed';

interface Account {
  id: string;
  name: string;
  email: string;
  role: string;
  state: State;
  platforms: readonly Platform[];
  joined: string;
  joinedLabel: string;
  seen: number;
  seenLabel: string;
  areas: number;
  tags: readonly string[];
}

const account = (
  name: string,
  email: string,
  role: string,
  state: State,
  platforms: readonly Platform[],
  joined: string,
  joinedLabel: string,
  seen: number,
  seenLabel: string,
  areas: number,
  tags: readonly string[] = [],
): Account => ({
  id: email,
  name,
  email,
  role,
  state,
  platforms,
  joined,
  joinedLabel,
  seen,
  seenLabel,
  areas,
  tags,
});

const accounts: readonly Account[] = [
  account(
    'Léa Martin',
    'lea@example.com',
    'User',
    'active',
    ['web', 'ios'],
    '2026-09-02',
    '2 Sep 2026',
    3,
    '3 min ago',
    4,
    ['watch', 'beta'],
  ),
  account(
    'Hugo Bernard',
    'hugo.b@example.com',
    'User',
    'active',
    ['web', 'android'],
    '2026-09-14',
    '14 Sep 2026',
    60,
    '1 h ago',
    2,
    ['beta'],
  ),
  account(
    'Sarah Cohen',
    'sarah.cohen@example.com',
    'User',
    'active',
    ['web'],
    '2026-10-03',
    '3 Oct 2026',
    1500,
    'yesterday',
    6,
    ['watch'],
  ),
  account(
    'Théo Lambert',
    'theo@example.com',
    'User',
    'disabled',
    ['web', 'ios'],
    '2026-07-21',
    '21 Jul 2026',
    48960,
    '34 d ago',
    0,
  ),
  account(
    'Inès Moreau',
    'ines.m@example.com',
    'User',
    'unconfirmed',
    ['android'],
    '2026-12-20',
    'Today',
    8,
    '8 min ago',
    0,
  ),
  account(
    'Malik Diallo',
    'malik@example.com',
    'User',
    'active',
    ['web', 'ios', 'android'],
    '2026-08-09',
    '9 Aug 2026',
    120,
    '2 h ago',
    11,
    ['beta'],
  ),
  account(
    'Camille Roux',
    'camille.roux@area.example',
    'Administrator',
    'active',
    ['web'],
    '2026-06-04',
    '4 Jun 2026',
    0,
    'now',
    3,
  ),
  account(
    'Nadia Benali',
    'nadia.benali@area.example',
    'Support',
    'active',
    ['web'],
    '2026-12-14',
    '14 Dec 2026',
    20,
    '20 min ago',
    0,
  ),
  account(
    'Jules Petit',
    'jules.p@example.com',
    'User',
    'active',
    ['ios'],
    '2026-12-01',
    '1 Dec 2026',
    7200,
    '5 d ago',
    1,
  ),
  account(
    'Emma Girard',
    'emma.g@example.com',
    'User',
    'active',
    ['web', 'android'],
    '2026-11-18',
    '18 Nov 2026',
    12,
    '12 min ago',
    3,
    ['beta'],
  ),
  account(
    'Yanis Kaci',
    'yanis.kaci@area.example',
    'Product',
    'active',
    ['web'],
    '2026-06-12',
    '12 Jun 2026',
    45,
    '45 min ago',
    1,
  ),
  account(
    'Hugo Petit',
    'hugo.petit@area.example',
    'Ops',
    'active',
    ['web'],
    '2026-06-12',
    '12 Jun 2026',
    300,
    '5 h ago',
    0,
  ),
  account(
    'Chloé Fabre',
    'chloe.f@example.com',
    'User',
    'active',
    ['ios'],
    '2026-12-18',
    '18 Dec 2026',
    90,
    '1 h ago',
    2,
  ),
  account(
    'Adam Roussel',
    'adam.r@example.com',
    'User',
    'disabled',
    ['android'],
    '2026-10-22',
    '22 Oct 2026',
    20000,
    '14 d ago',
    1,
    ['watch'],
  ),
];

// The identifiers the search also finds.
const identifiers: Record<string, string> = {
  'lea@example.com': 'usr_4Kq9mL2',
  'sarah.cohen@example.com': 'usr_8Tn2pQ5',
  'ines.m@example.com': 'usr_9Wn2cX4',
};

const stateBadges = {
  active: <StatusBadge kind="ok" icon={CircleCheck} label="Active" />,
  disabled: <StatusBadge kind="neutral" icon={Ban} label="Disabled" />,
  unconfirmed: <StatusBadge kind="warn" icon={Mail} label="Email not confirmed" />,
};

const platforms = {
  web: { icon: Monitor, label: 'Web' },
  ios: { icon: Smartphone, label: 'iOS' },
  android: { icon: TabletSmartphone, label: 'Android' },
};

const columns: readonly DataColumn[] = [
  { key: 'user', label: 'User', isSortable: true },
  { key: 'role', label: 'Role', isSortable: true, isHiddenOnSmall: true },
  { key: 'state', label: 'State', isSortable: true },
  { key: 'platforms', label: 'Platforms', isSortable: true, isHiddenOnMedium: true },
  { key: 'joined', label: 'Signed up', isSortable: true, isHiddenOnMedium: true },
  { key: 'seen', label: 'Last activity', isSortable: true, isHiddenOnSmall: true },
  { key: 'areas', label: 'AREAs', isSortable: true, align: 'end', isHiddenOnSmall: true },
];

const orders: Record<string, (a: Account, b: Account) => number> = {
  user: (a, b) => a.name.localeCompare(b.name),
  role: (a, b) => a.role.localeCompare(b.role),
  state: (a, b) => a.state.localeCompare(b.state),
  platforms: (a, b) => a.platforms.length - b.platforms.length,
  joined: (a, b) => a.joined.localeCompare(b.joined),
  // The most recent first when going down.
  seen: (a, b) => b.seen - a.seen,
  areas: (a, b) => a.areas - b.areas,
};

interface Filters {
  query: string;
  role: string;
  state: string;
  since: string;
  platform: string;
}

const noFilter: Filters = { query: '', role: 'all', state: 'all', since: 'all', platform: 'all' };

interface View {
  id: string;
  label: string;
  filters: Filters;
  tag?: string;
  isSaved?: boolean;
}

const builtInViews: readonly View[] = [
  { id: 'all', label: 'All', filters: noFilter },
  { id: 'week', label: 'Signed up this week', filters: { ...noFilter, since: 'week' } },
  { id: 'disabled', label: 'Disabled', filters: { ...noFilter, state: 'disabled' } },
  { id: 'watch', label: 'To watch', filters: noFilter, tag: 'watch', isSaved: true },
  { id: 'beta', label: 'Android widgets beta', filters: noFilter, tag: 'beta', isSaved: true },
];

const sinceDates: Record<string, string> = {
  all: '',
  today: '2026-12-20',
  week: '2026-12-14',
  month: '2026-11-20',
};

const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();

const matches = (user: Account, filters: Filters, tag: string | undefined) =>
  plain(`${user.name} ${user.email} ${identifiers[user.id] ?? ''}`).includes(
    plain(filters.query),
  ) &&
  (filters.role === 'all' || user.role === filters.role) &&
  (filters.state === 'all' || user.state === filters.state) &&
  (filters.platform === 'all' || user.platforms.includes(filters.platform as Platform)) &&
  user.joined >= (sinceDates[filters.since] ?? '') &&
  (tag === undefined || user.tags.includes(tag));

const options = (all: string, entries: readonly (readonly [string, string])[]) => [
  { id: 'all', label: all },
  ...entries.map(([id, label]) => ({ id, label })),
];

const selects = [
  {
    key: 'role',
    label: 'Role',
    options: options(
      'All',
      ['User', 'Administrator', 'Support', 'Ops', 'Product'].map((r) => [r, r] as const),
    ),
  },
  {
    key: 'state',
    label: 'State',
    options: options('All', [
      ['active', 'Active'],
      ['disabled', 'Disabled'],
      ['unconfirmed', 'Email not confirmed'],
    ]),
  },
  {
    key: 'since',
    label: 'Signed up',
    options: options('Any date', [
      ['today', 'Today'],
      ['week', 'This week'],
      ['month', 'Last 30 days'],
    ]),
  },
  {
    key: 'platform',
    label: 'Platform',
    options: options('All', [
      ['web', 'Web'],
      ['ios', 'iOS'],
      ['android', 'Android'],
    ]),
  },
] as const;

const banners: Partial<Record<AdminRole, { title: string; text: string }>> = {
  support: {
    title: 'Support role.',
    text: 'You see users, AREAs and runs, and you can act on them. The other sections are hidden; what asks for another role stays visible, disabled, with the reason.',
  },
  readonly: {
    title: 'Read-only role.',
    text: 'You can read everything except GDPR and the team. No action is possible: they stay visible, disabled, with the reason.',
  },
};

const pageSize = 10;

interface ScreenProps {
  viewer?: AdminRole;
  data?: 'ready' | 'loading' | 'error';
  initialFilters?: Partial<Filters>;
  onNavigate?: (href: string) => void;
}

function Users({ viewer = 'admin', data = 'ready', initialFilters, onNavigate }: ScreenProps) {
  const [filters, setFilters] = useState<Filters>({ ...noFilter, ...initialFilters });
  const [views, setViews] = useState(builtInViews);
  const [view, setView] = useState('all');
  const [sort, setSort] = useState<Sort>({ key: 'seen', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [status, setStatus] = useState(data);
  const [saving, setSaving] = useState<{ name: string; audience: string } | null>(null);
  const search = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== '/' || event.defaultPrevented) return;
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest('input, textarea, [role="dialog"]')) return;
      event.preventDefault();
      search.current?.querySelector('input')?.focus();
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, []);

  const tag = views.find((entry) => entry.id === view)?.tag;
  const change = (next: Partial<Filters>) => {
    setFilters({ ...filters, ...next });
    setPage(0);
  };
  const open = (href: string) => {
    const id = href.startsWith('?view=') ? href.slice(6) : undefined;
    const found = views.find((entry) => entry.id === id);
    if (found) {
      setView(found.id);
      setFilters(found.filters);
      setPage(0);
    } else if (onNavigate) onNavigate(href);
    else void openScreen(href);
  };

  const sorted = accounts
    .filter((user) => matches(user, filters, tag))
    .sort((a, b) => (orders[sort.key]?.(a, b) ?? 0) * (sort.direction === 'ascending' ? 1 : -1));
  const shown = sorted.slice(page * pageSize, (page + 1) * pageSize);
  const filtered = Object.entries(filters).some(
    ([key, value]) => value !== noFilter[key as keyof Filters],
  );
  const savedFilters = selects
    .filter((select) => filters[select.key] !== 'all')
    .map(
      (select) =>
        `${select.label}: ${select.options.find((o) => o.id === filters[select.key])?.label}`,
    )
    .join(' · ');
  const banner = banners[viewer];

  return (
    <AdminFrame current="users" viewer={viewer} onNavigate={open}>
      {banner && (
        <Banner icon={UserCog}>
          <b>{banner.title}</b> {banner.text}
        </Banner>
      )}
      <PageHeader
        title="Users"
        intro={`${accounts.length} accounts · ${accounts.filter((u) => u.joined >= '2026-12-14').length} signed up this week`}
        actions={
          viewer === 'admin' ? (
            <Button
              label="Export the list"
              icon={Download}
              variant="soft"
              onPress={() =>
                toasts.show({
                  kind: 'success',
                  message: `Export of ${sorted.length} users started. You will get it by email.`,
                })
              }
            />
          ) : (
            <DisabledWithReason reason="Reserved to the Privacy role, through a GDPR request">
              {(id) => (
                <Button
                  label="Export the list"
                  icon={Download}
                  variant="soft"
                  isDisabled
                  aria-describedby={id}
                />
              )}
            </DisabledWithReason>
          )
        }
      />
      <SavedViews
        label="Views"
        current={view}
        views={views.map((entry) => ({
          id: entry.id,
          label: entry.label,
          href: `?view=${entry.id}`,
          count: String(accounts.filter((u) => matches(u, entry.filters, entry.tag)).length),
          ...(entry.isSaved && { isSaved: true }),
        }))}
        actions={
          <>
            <Button
              label="Save the view"
              icon={BookmarkPlus}
              variant="soft"
              size="sm"
              onPress={() => setSaving({ name: '', audience: 'team' })}
            />
            <Button
              label="Copy the link"
              icon={Link2}
              variant="soft"
              size="sm"
              onPress={() => {
                void navigator.clipboard?.writeText(`${window.location.href}#view=${view}`);
                toasts.show({
                  kind: 'success',
                  message:
                    'Link copied. It opens the same filters for anyone with access to users.',
                });
              }}
            />
          </>
        }
      />
      <FilterBar label="Filters">
        <div ref={search} className="contents">
          <SearchField
            label="Name, email or identifier"
            placeholder="Name, email or identifier"
            clearLabel="Clear the search"
            shortcut="/"
            value={filters.query}
            onChange={(query) => change({ query })}
          />
        </div>
        {selects.map((select) => (
          <FilterSelect
            key={select.key}
            label={select.label}
            options={select.options}
            value={filters[select.key]}
            isActive={filters[select.key] !== 'all'}
            onChange={(value) => change({ [select.key]: value })}
          />
        ))}
      </FilterBar>

      {status === 'error' ? (
        <EmptyState
          icon={TriangleAlert}
          title="The users could not be loaded"
          body="The admin server did not answer (error 503). Nothing was changed."
          lead="Reference: adm-u81q0"
          action={<Button label="Try again" icon={RotateCw} onPress={() => setStatus('ready')} />}
        />
      ) : status === 'ready' && sorted.length === 0 ? (
        <EmptyState
          icon={SearchX}
          title="No user"
          body={
            filtered
              ? `Nobody matches ${[filters.query && `“${filters.query}”`, savedFilters].filter(Boolean).join(' with ')}.`
              : 'Nobody is in this view.'
          }
          action={
            <Button
              label="Clear the filters"
              variant="soft"
              onPress={() => {
                setFilters(noFilter);
                setView('all');
              }}
            />
          }
        />
      ) : (
        <DataTable
          label="Users"
          columns={columns}
          isLoading={status === 'loading'}
          loadingLabel="Loading the users"
          emptyLabel="No user"
          sort={sort}
          onSortChange={setSort}
          onRowAction={() => open(adminHref('user'))}
          rows={
            status === 'loading'
              ? []
              : shown.map((user) => ({
                  id: user.id,
                  cells: {
                    user: (
                      <Identity
                        name={user.name}
                        detail={user.email}
                        leading={
                          <Avatar
                            initials={user.name
                              .split(' ')
                              .map((part) => part[0])
                              .join('')}
                            color="litchi"
                          />
                        }
                      />
                    ),
                    role: user.role,
                    state: stateBadges[user.state],
                    platforms: (
                      <span className="flex gap-2 text-ink-2">
                        {user.platforms.map((key) => (
                          <Icon
                            key={key}
                            icon={platforms[key].icon}
                            label={platforms[key].label}
                            size="sm"
                          />
                        ))}
                      </span>
                    ),
                    joined: user.joinedLabel,
                    seen: user.seenLabel,
                    areas: user.areas,
                  },
                }))
          }
          footer={
            status === 'ready' && (
              <Pagination
                summary={`${page * pageSize + 1}–${page * pageSize + shown.length} of ${sorted.length}`}
                hints={
                  <>
                    <Kbd>J</Kbd>
                    <Kbd>K</Kbd> move · <Kbd>Enter</Kbd> open
                  </>
                }
                previousLabel="Previous page"
                nextLabel="Next page"
                {...(page > 0 && { onPrevious: () => setPage(page - 1) })}
                {...((page + 1) * pageSize < sorted.length && { onNext: () => setPage(page + 1) })}
              />
            )
          }
        />
      )}

      <Dialog
        isOpen={saving !== null}
        onOpenChange={() => setSaving(null)}
        title="Save the view"
        size="md"
        actions={
          <>
            <Button label="Cancel" variant="soft" onPress={() => setSaving(null)} />
            <Button
              label="Save the view"
              isDisabled={!saving?.name.trim()}
              onPress={() => {
                if (!saving) return;
                const id = plain(saving.name).trim().replace(/\W+/g, '-');
                setViews([
                  ...views.filter((entry) => entry.id !== id),
                  { id, label: saving.name.trim(), filters, isSaved: true, ...(tag && { tag }) },
                ]);
                setView(id);
                setSaving(null);
                toasts.show({ kind: 'success', message: `View “${saving.name.trim()}” saved.` });
              }}
            />
          </>
        }
      >
        <TextField
          label="Name of the view"
          value={saving?.name ?? ''}
          onChange={(name) => setSaving((now) => now && { ...now, name })}
        />
        <RadioGroup
          label="Who sees it"
          value={saving?.audience ?? 'team'}
          onChange={(audience) => setSaving((now) => now && { ...now, audience })}
          options={[
            { id: 'me', label: 'Only me' },
            { id: 'team', label: 'Everyone in the team who has access to users' },
          ]}
        />
        <KeyValue
          rows={[
            { label: 'Saved filters', value: savedFilters || 'None' },
            {
              label: 'Address',
              value: (
                <Code>{`admin.area.example/users?view=${plain(saving?.name ?? '')
                  .trim()
                  .replace(/\W+/g, '-')}`}</Code>
              ),
            },
          ]}
        />
      </Dialog>
      <ToastRegion toasts={toasts} label="Notifications" closeLabel="Close" />
    </AdminFrame>
  );
}

const meta: Meta = { title: 'Back-office/Screens/Users', ...screenMeta };

export default meta;

export const Default: StoryObj<ScreenProps> = { render: (args) => <Users {...args} /> };
export const Loading: StoryObj = { render: () => <Users data="loading" /> };
export const Failed: StoryObj = { render: () => <Users data="error" /> };
export const Empty: StoryObj = {
  render: () => <Users initialFilters={{ query: 'nadia', role: 'Support', state: 'disabled' }} />,
};
export const Support: StoryObj = { render: () => <Users viewer="support" /> };
export const ReadOnly: StoryObj = { render: () => <Users viewer="readonly" /> };
