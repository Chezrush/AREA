import {
  BadgeCheck,
  Ban,
  Check,
  CircleCheck,
  EyeOff,
  Layers,
  Link2,
  Pencil,
  Plus,
  RotateCcw,
  Star,
  Upload,
  X,
} from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { KeyValue } from '../components/KeyValue';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { SearchField } from '../components/SearchField';
import { ServiceStack } from '../components/ServiceStack';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { drops } from './areas-data';
import { AdminFrame, type AdminRole } from './frame';
import {
  LoadError,
  matches,
  NotInRole,
  options,
  paginate,
  sorted,
  useSlash,
  useToasts,
  useView,
  type View,
} from './list-kit';
import { ConfirmDialog } from './screen-kit';

const templateStates = {
  published: { label: 'Published', kind: 'ok', icon: CircleCheck },
  draft: { label: 'Draft', kind: 'neutral', icon: Pencil },
  withdrawn: { label: 'Withdrawn', kind: 'neutral', icon: EyeOff },
} as const;

interface Template {
  id: string;
  name: string;
  services: readonly string[];
  state: keyof typeof templateStates;
  isFeatured: boolean;
  installs: number | undefined;
}

const templates: readonly Template[] = (
  [
    ['Tell everyone', 'Gh Di', 'published', true, 4812],
    ['Share your song', 'Sp Di', 'published', false, 1204],
    ['One mail, one task', 'Gm Td', 'published', true, 3330],
    ['Block the hour', 'Gh Gc', 'draft', false, undefined],
    ['Twitch live', 'Tw Di', 'withdrawn', false, 902],
  ] as const
).map(([name, marks, state, isFeatured, installs]) => ({
  id: name,
  name,
  services: marks.split(' '),
  state,
  isFeatured,
  installs,
}));

const storeStates = {
  official: { label: 'Official', kind: 'neutral', icon: BadgeCheck },
  allowed: { label: 'Allowed', kind: 'ok', icon: CircleCheck },
  blocked: { label: 'Blocked', kind: 'bad', icon: Ban },
} as const;

interface ExternalStore {
  id: string;
  name: string;
  address: string;
  state: keyof typeof storeStates;
  templates: number | undefined;
  by: string;
}

const externals: readonly ExternalStore[] = (
  [
    ['Official store', 'https://store.area.example', 'official', 212, '—'],
    [
      'AREA community',
      'https://community.area-store.example',
      'allowed',
      1044,
      'Camille Roux, 2 Dec',
    ],
    ['Lumen studio', 'https://lumen.example/area', 'allowed', 38, 'Camille Roux, 9 Dec'],
    ['Quick recipes', 'https://recipes.example/store', 'blocked', undefined, 'Hugo Petit, 18 Dec'],
  ] as const
).map(([name, address, state, count, by]) => ({
  id: address,
  name,
  address,
  state,
  templates: count,
  by,
}));

const names = (marks: readonly string[]) => marks.map((mark) => drops[mark]?.name ?? mark);

export type StoreTab = 'templates' | 'stores';

export interface StoreScreenProps {
  tab?: StoreTab;
  role?: AdminRole;
  view?: View;
}

/** The templates offered to everybody, and the external stores users may add. */
export function StoreScreen({
  tab: initialTab = 'templates',
  role = 'admin',
  view: initial = 'ready',
}: StoreScreenProps) {
  const { view, retry } = useView(initial);
  const [tab, setTab] = useState<StoreTab>(initialTab);
  const [list, setList] = useState(initial === 'empty' ? [] : templates);
  const [stores, setStores] = useState(externals);
  const [query, setQuery] = useState('');
  const [state, setState] = useState('');
  const [service, setService] = useState('');
  const [sort, setSort] = useState<Sort>({ key: 'installs', direction: 'descending' });
  const [storeSort, setStoreSort] = useState<Sort>({ key: 'name', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [withdrawn, setWithdrawn] = useState<Template>();
  const [opened, setOpened] = useState<string>();
  const [newName, setNewName] = useState<string>();
  const [address, setAddress] = useState('');
  const [addressError, setAddressError] = useState<string>();
  const toasts = useToasts();
  useSlash();

  const update = (id: string, next: Partial<Template>) =>
    setList(list.map((item) => (item.id === id ? { ...item, ...next } : item)));
  const found = sorted(
    list.filter(
      (item) =>
        matches(item.name, query) &&
        (state === '' || item.state === state) &&
        (service === '' || names(item.services).includes(service)),
    ),
    sort,
    (item, key) =>
      ({
        name: item.name,
        services: item.services.length,
        state: templateStates[item.state].label,
        featured: item.isFeatured ? 0 : 1,
        installs: item.installs ?? -1,
      })[key] ?? '',
  );
  const { shown, footer } = paginate(found, page, setPage, { size: 8, noun: 'templates' });
  const record = list.find((item) => item.id === opened);
  const clear = () => {
    setQuery('');
    setState('');
    setService('');
  };
  const newButton = <Button label="New template" icon={Plus} onPress={() => setNewName('')} />;

  const teamTemplates =
    view === 'error' ? (
      <LoadError what="The templates of the store" reference="adm-m2s6v" onRetry={retry} />
    ) : view !== 'loading' && list.length === 0 ? (
      <EmptyState
        size="compact"
        icon={Layers}
        title="No template"
        body="The official store is empty. A template is made from an AREA of the team, without its connected accounts."
        action={newButton}
      />
    ) : (
      <div className="flex flex-col gap-4">
        <FilterBar label="Filters">
          <SearchField
            label="Search a template"
            placeholder="Template name"
            clearLabel="Clear the search"
            shortcut="/"
            value={query}
            onChange={setQuery}
          />
          <FilterSelect
            label="State"
            options={[
              { id: '', label: 'Any' },
              ...Object.entries(templateStates).map(([id, { label }]) => ({ id, label })),
            ]}
            value={state}
            isActive={state !== ''}
            onChange={setState}
          />
          <FilterSelect
            label="Service"
            options={options(
              'Any',
              list.flatMap((item) => names(item.services)),
            )}
            value={service}
            isActive={service !== ''}
            onChange={setService}
          />
        </FilterBar>
        {view !== 'loading' && found.length === 0 ? (
          <EmptyState
            size="compact"
            icon={Layers}
            title="No template"
            body="No template matches these filters."
            action={<Button label="Clear the filters" icon={X} onPress={clear} />}
          />
        ) : (
          <DataTable
            label="Templates of the team"
            emptyLabel="No template"
            isLoading={view === 'loading'}
            loadingLabel="Loading…"
            sort={sort}
            onSortChange={setSort}
            onRowAction={setOpened}
            columns={[
              { key: 'name', label: 'Template', isSortable: true },
              { key: 'services', label: 'Services', isSortable: true, isHiddenOnSmall: true },
              { key: 'state', label: 'State', isSortable: true },
              { key: 'featured', label: 'Featured', isSortable: true, isHiddenOnMedium: true },
              {
                key: 'installs',
                label: 'Installs',
                isSortable: true,
                align: 'end',
                isHiddenOnSmall: true,
              },
              { key: 'action', label: 'Action', align: 'end' },
            ]}
            rows={(view === 'loading' ? [] : shown).map((item) => ({
              id: item.id,
              cells: {
                name: (
                  <Text as="span" variant="strong">
                    {item.name}
                  </Text>
                ),
                services: (
                  <ServiceStack
                    label={names(item.services).join(', ')}
                    services={item.services.map((mark) => ({
                      id: mark,
                      mark,
                      color: drops[mark]?.color ?? 'off',
                    }))}
                  />
                ),
                state: <StatusBadge {...templateStates[item.state]} />,
                featured: item.isFeatured ? (
                  <StatusBadge kind="warn" icon={Star} label="Featured" />
                ) : (
                  <Button
                    label="Feature"
                    icon={Star}
                    variant="soft"
                    size="sm"
                    onPress={() => {
                      update(item.id, { isFeatured: true });
                      toasts.say(`"${item.name}" is featured`);
                    }}
                  />
                ),
                installs: item.installs?.toLocaleString('en') ?? '—',
                action:
                  item.state === 'published' ? (
                    <Button
                      label="Withdraw"
                      icon={EyeOff}
                      variant="soft"
                      size="sm"
                      onPress={() => setWithdrawn(item)}
                    />
                  ) : (
                    <Button
                      label="Publish"
                      icon={Upload}
                      size="sm"
                      onPress={() => {
                        update(item.id, { state: 'published' });
                        toasts.say(`"${item.name}" is published`);
                      }}
                    />
                  ),
              },
            }))}
            footer={footer}
          />
        )}
      </div>
    );

  const externalStores = (
    <div className="flex flex-col gap-4">
      <Text variant="label" tone="muted">
        The same list is also set in Configuration.
      </Text>
      <DataTable
        label="External stores"
        emptyLabel="No store"
        sort={storeSort}
        onSortChange={setStoreSort}
        columns={[
          { key: 'name', label: 'Store', isSortable: true },
          { key: 'address', label: 'Address', isSortable: true, isHiddenOnMedium: true },
          { key: 'state', label: 'State', isSortable: true },
          {
            key: 'templates',
            label: 'Templates',
            isSortable: true,
            align: 'end',
            isHiddenOnSmall: true,
          },
          { key: 'by', label: 'Decided by', isSortable: true, isHiddenOnSmall: true },
          { key: 'action', label: 'Action', align: 'end' },
        ]}
        rows={sorted(stores, storeSort, (item, key) =>
          key === 'templates' ? (item.templates ?? -1) : String(item[key as 'name']),
        ).map((item) => ({
          id: item.id,
          cells: {
            name: (
              <Text as="span" variant="strong">
                {item.name}
              </Text>
            ),
            address: item.address,
            state: <StatusBadge {...storeStates[item.state]} />,
            templates: item.templates?.toLocaleString('en') ?? '—',
            by: item.by,
            action: item.state !== 'official' && (
              <Button
                label={item.state === 'allowed' ? 'Block' : 'Allow'}
                icon={item.state === 'allowed' ? Ban : Check}
                variant="soft"
                size="sm"
                onPress={() => {
                  const next = item.state === 'allowed' ? 'blocked' : 'allowed';
                  setStores(
                    stores.map((store) =>
                      store.id === item.id
                        ? { ...store, state: next, by: 'Camille Roux, today' }
                        : store,
                    ),
                  );
                  toasts.say(`${item.name} is ${next}`);
                }}
              />
            ),
          },
        }))}
      />
      <Panel title="Allow a store">
        <form
          noValidate
          className="flex flex-wrap items-end gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            const url = address.trim();
            if (!/^https:\/\/[^\s/]+\.[^\s]+$/.test(url)) {
              setAddressError(
                'Write a full address starting with https://, such as https://store.example',
              );
              return;
            }
            if (stores.some((store) => store.address === url)) {
              setAddressError('This store is already in the list.');
              return;
            }
            setStores([
              ...stores,
              {
                id: url,
                name: new URL(url).hostname,
                address: url,
                state: 'allowed',
                templates: undefined,
                by: 'Camille Roux, today',
              },
            ]);
            setAddress('');
            setAddressError(undefined);
            toasts.say('Store allowed');
          }}
        >
          <div className="min-w-0 flex-[1_1_300px]">
            <TextField
              label="Address of the store"
              icon={Link2}
              placeholder="https://"
              hint="https only. An external store holds templates only, never accounts."
              value={address}
              onChange={setAddress}
              {...(addressError !== undefined && { error: addressError })}
            />
          </div>
          <Button label="Allow" icon={Check} type="submit" />
        </form>
      </Panel>
    </div>
  );

  return (
    <AdminFrame current="store" viewer={role}>
      {role === 'support' ? (
        <NotInRole section="Store" roles="Product and Administrator" />
      ) : (
        <>
          <PageHeader
            title="Store"
            intro="The templates offered to everybody in the app, and the external stores users may add."
            {...(tab === 'templates' && { actions: newButton })}
          />
          <Tabs
            label="Parts of the store"
            selected={tab}
            onChange={(id) => setTab(id as StoreTab)}
            items={[
              {
                id: 'templates',
                label: 'Team templates',
                count: list.length,
                content: teamTemplates,
              },
              {
                id: 'stores',
                label: 'External stores',
                count: stores.length,
                content: externalStores,
              },
            ]}
          />
          {withdrawn && (
            <ConfirmDialog
              title={`Withdraw "${withdrawn.name}"?`}
              icon={EyeOff}
              confirmLabel="Withdraw from the store"
              onClose={() => setWithdrawn(undefined)}
              onConfirm={() => {
                update(withdrawn.id, { state: 'withdrawn', isFeatured: false });
                setWithdrawn(undefined);
                toasts.say(`"${withdrawn.name}" is withdrawn`);
              }}
              facts={[
                { icon: EyeOff, text: 'The template leaves the store, on the web and on mobile.' },
                {
                  icon: Layers,
                  text: `The ${withdrawn.installs?.toLocaleString('en') ?? 0} AREAs made from it keep running: they belong to their owners.`,
                },
                { icon: RotateCcw, text: 'You can publish it again.' },
              ]}
            />
          )}
          <Dialog
            isOpen={record !== undefined}
            onOpenChange={() => setOpened(undefined)}
            title={record?.name ?? ''}
            icon={Layers}
            actions={<Button label="Close" onPress={() => setOpened(undefined)} />}
          >
            {record && (
              <KeyValue
                rows={[
                  { label: 'Services', value: names(record.services).join(', ') },
                  { label: 'State', value: templateStates[record.state].label },
                  { label: 'Featured', value: record.isFeatured ? 'Yes' : 'No' },
                  { label: 'Installs', value: record.installs?.toLocaleString('en') ?? '—' },
                ]}
              />
            )}
          </Dialog>
          <Dialog
            isOpen={newName !== undefined}
            onOpenChange={() => setNewName(undefined)}
            title="New template"
            icon={Plus}
            actions={
              <>
                <Button variant="soft" label="Cancel" onPress={() => setNewName(undefined)} />
                <Button
                  label="Create the draft"
                  isDisabled={!newName?.trim() || list.some((item) => item.name === newName.trim())}
                  onPress={() => {
                    const name = newName?.trim() ?? '';
                    setList([
                      ...list,
                      {
                        id: name,
                        name,
                        services: ['Gh', 'Di'],
                        state: 'draft',
                        isFeatured: false,
                        installs: undefined,
                      },
                    ]);
                    setNewName(undefined);
                    toasts.say(`Draft "${name}" created`);
                  }}
                />
              </>
            }
          >
            <TextField label="Name of the template" value={newName ?? ''} onChange={setNewName} />
          </Dialog>
          {toasts.region}
        </>
      )}
    </AdminFrame>
  );
}
