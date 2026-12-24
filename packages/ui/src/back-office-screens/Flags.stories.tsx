import type { Meta, StoryObj } from '@storybook/react-vite';
import { Plus, ToggleRight, ZapOff } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { Identity } from '../components/Identity';
import { PageHeader } from '../components/PageHeader';
import { SearchField } from '../components/SearchField';
import { TextField } from '../components/TextField';
import { type Flag, FlagBadge, FlagDetail, flags, KillDialog } from './flag-detail';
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
import { Action, atWidth } from './screen-kit';

interface FlagsScreenProps {
  initialView?: View;
  viewer?: 'admin' | 'readonly' | 'support';
}

const columns = [
  { key: 'name', label: 'Feature', isSortable: true },
  { key: 'production', label: 'Production', isSortable: true },
  { key: 'staging', label: 'Staging', isSortable: true, isHiddenOnMedium: true },
  { key: 'targeting', label: 'Targeting in production', isSortable: true, isHiddenOnSmall: true },
  { key: 'changed', label: 'Last change', isSortable: true, isHiddenOnMedium: true },
  { key: 'action', label: 'Actions', isHiddenOnSmall: true },
];

function FlagsScreen({ initialView = 'ready', viewer = 'admin' }: FlagsScreenProps) {
  const [items, setItems] = useState<readonly Flag[]>(initialView === 'empty' ? [] : flags);
  const [query, setQuery] = useState('');
  const [production, setProduction] = useState('all');
  const [targeting, setTargeting] = useState('all');
  const [sort, setSort] = useState<Sort>({ key: 'name', direction: 'ascending' });
  const [open, setOpen] = useState<string>();
  const [killing, setKilling] = useState<Flag>();
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState('');
  const { view, retry } = useView(initialView);
  const [page, setPage] = useState(0);
  useSlash();
  const { say, region } = useToasts();
  const isReadOnly = viewer === 'readonly';

  const found = items.filter(
    (flag) =>
      matches(`${flag.name} ${flag.id}`, query) &&
      (production === 'all' || flag.production === production) &&
      (targeting === 'all' || flag.kind === targeting),
  );
  // The first list is in the order of the boards, newest features first.
  const ordered = sorted(found, sort, (flag, key) =>
    key === 'name' ? flag.order : String(flag[key as keyof Flag] ?? ''),
  );
  const { shown, footer } = paginate(ordered, page, setPage, { size: 10, noun: 'flags' });

  const frame = (children: React.ReactNode) => (
    <AdminFrame
      current="flags"
      viewer={viewer}
      onNavigate={(href) => {
        if (href === adminHref('flags')) setOpen(undefined);
        else void openScreen(href);
      }}
    >
      {children}
    </AdminFrame>
  );

  if (viewer === 'support')
    return frame(<NotInRole section="Feature flags" roles="Product and Administrator" />);
  if (open !== undefined) return frame(<FlagDetail flagId={open} isReadOnly={isReadOnly} />);

  const newFlag = (
    <Action
      label="New flag"
      icon={Plus}
      size="sm"
      lockedReason={isReadOnly ? 'Reserved for the Product role' : undefined}
      onPress={() => setCreating(true)}
    />
  );

  return frame(
    <>
      {isReadOnly && <RoleBanner role={viewer} />}
      <PageHeader
        title="Feature flags"
        intro="The features we turn on, partly or for everyone, without a new version of the app."
        actions={newFlag}
      />
      {items.length === 0 && view !== 'loading' && view !== 'error' ? (
        <EmptyState
          size="compact"
          icon={ToggleRight}
          title="No flag"
          body="No feature is driven by a flag yet. Create one to turn something new on for 5 % of people, a platform or a beta cohort."
          action={newFlag}
        />
      ) : (
        <>
          <FilterBar label="Filter the flags">
            <SearchField
              label="Search a flag"
              clearLabel="Clear the search"
              placeholder="Name or key of the flag"
              shortcut="/"
              value={query}
              onChange={setQuery}
            />
            <FilterSelect
              label="Production"
              value={production}
              onChange={setProduction}
              isActive={production !== 'all'}
              options={[
                { id: 'all', label: 'All' },
                { id: 'on', label: 'On' },
                { id: 'killed', label: 'Killed' },
                { id: 'off', label: 'Off' },
              ]}
            />
            <FilterSelect
              label="Targeting"
              value={targeting}
              onChange={setTargeting}
              isActive={targeting !== 'all'}
              options={[
                { id: 'all', label: 'All' },
                { id: 'everyone', label: 'Everyone' },
                { id: 'percentage', label: 'Percentage' },
                { id: 'cohort', label: 'Beta cohort' },
                { id: 'users', label: 'Chosen users' },
                { id: 'platform', label: 'Platform' },
              ]}
            />
          </FilterBar>
          {view === 'error' ? (
            <LoadError what="The feature flags" reference="adm-f7g2n" onRetry={retry} />
          ) : (
            <DataTable
              label="Feature flags"
              isLoading={view === 'loading'}
              loadingLabel="Loading the feature flags"
              emptyLabel="No flag matches these filters."
              sort={sort}
              onSortChange={setSort}
              onRowAction={setOpen}
              columns={columns}
              rows={
                view === 'loading'
                  ? []
                  : shown.map((flag) => ({
                      id: flag.id,
                      cells: {
                        name: <Identity name={flag.name} detail={flag.id} />,
                        production: <FlagBadge state={flag.production} share={flag.share} />,
                        staging: <FlagBadge state="on" share="" />,
                        targeting: flag.targeting,
                        changed: flag.changed,
                        action: flag.production === 'on' && (
                          <Action
                            label="Kill"
                            icon={ZapOff}
                            variant="danger"
                            size="sm"
                            lockedReason={isReadOnly ? 'Reserved for the Product role' : undefined}
                            onPress={() => setKilling(flag)}
                          />
                        ),
                      },
                    }))
              }
              footer={footer}
            />
          )}
        </>
      )}
      {killing && (
        <KillDialog
          flag={killing}
          onClose={() => setKilling(undefined)}
          onConfirm={() => {
            setItems((all) =>
              all.map((flag) =>
                flag.id === killing.id
                  ? { ...flag, production: 'killed', changed: 'Camille Roux · now' }
                  : flag,
              ),
            );
            say(`${killing.name} killed in production`);
            setKilling(undefined);
          }}
        />
      )}
      <Dialog
        isOpen={creating}
        onOpenChange={setCreating}
        title="New flag"
        icon={ToggleRight}
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setCreating(false)} />
            <Button
              label="Create the flag"
              size="sm"
              isDisabled={name.trim() === ''}
              onPress={() => {
                const id = name.trim().toLowerCase().replace(/\s+/g, '-');
                setItems((all) => [
                  ...all,
                  {
                    id,
                    name: name.trim(),
                    production: 'off',
                    share: '',
                    staging: true,
                    targeting: '—',
                    kind: 'none',
                    changed: 'Camille Roux · now',
                    order: all.length,
                  },
                ]);
                setName('');
                setCreating(false);
                say('Flag created, off in production');
              }}
            />
          </>
        }
      >
        <TextField
          label="Name"
          value={name}
          onChange={setName}
          hint="The key is made from the name."
        />
      </Dialog>
      {region}
    </>,
  );
}

const meta = { title: 'Back-office/Screens/Flags', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <FlagsScreen /> };
export const Loading: Story = { render: () => <FlagsScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <FlagsScreen initialView="error" /> };
export const Empty: Story = { render: () => <FlagsScreen initialView="empty" /> };
export const ReadOnly: Story = { render: () => <FlagsScreen viewer="readonly" /> };
export const Support: Story = { render: () => <FlagsScreen viewer="support" /> };
export const Tablet1024: Story = { ...atWidth('tablet1024'), render: () => <FlagsScreen /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <FlagsScreen /> };
