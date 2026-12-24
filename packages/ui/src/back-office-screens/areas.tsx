import { BookmarkPlus, CircleAlert, Layers, Link2, X } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect, FilterToggle } from '../components/FilterBar';
import { Link } from '../components/Link';
import { PageHeader } from '../components/PageHeader';
import { SavedViews } from '../components/SavedViews';
import { SearchField } from '../components/SearchField';
import { ServiceStack } from '../components/ServiceStack';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import { AreaBadge, AreaDetail } from './area';
import { type Area, type AreaState, areaStates, areas, drops } from './areas-data';
import { AdminFrame, type AdminRole, adminHref, openScreen } from './frame';
import {
  LoadError,
  matches,
  options,
  paginate,
  RoleBanner,
  sorted,
  useSlash,
  useToasts,
  useView,
  type View,
} from './list-kit';

interface Filters {
  query: string;
  owner: string;
  service: string;
  state: string;
  onlyErrors: boolean;
  minErrors: number;
}

const noFilter: Filters = {
  query: '',
  owner: '',
  service: '',
  state: '',
  onlyErrors: false,
  minErrors: 0,
};

const builtIn = [
  { id: 'all', label: 'All', filters: noFilter },
  { id: 'errors', label: 'In error', filters: { ...noFilter, onlyErrors: true } },
  { id: 'team', label: 'Paused by the team', filters: { ...noFilter, state: 'team' } },
  {
    id: 'noisy',
    label: 'Noisy webhooks',
    isSaved: true,
    filters: { ...noFilter, service: 'Webhook', minErrors: 100 },
  },
];

const keep = (area: Area, filters: Filters) =>
  matches(`${area.name} ${area.owner}`, filters.query) &&
  (filters.owner === '' || area.owner === filters.owner) &&
  (filters.service === '' || area.services.some((mark) => drops[mark]?.name === filters.service)) &&
  (filters.state === '' || area.state === filters.state) &&
  (!filters.onlyErrors || area.errors > 0) &&
  area.errors >= filters.minErrors;

const value = (area: Area, key: string) =>
  ({
    name: area.name,
    owner: area.owner,
    services: area.services.length,
    state: areaStates[area.state].label,
    last: area.age,
    errors: area.errors,
  })[key] ?? '';

export interface AreasScreenProps {
  role?: AdminRole;
  view?: View;
}

/** Every AREA of the server: searched, filtered and sorted; a row opens its page. */
export function AreasScreen({ role = 'admin', view: initial = 'ready' }: AreasScreenProps) {
  const { view, retry } = useView(initial);
  const [states, setStates] = useState<Record<string, AreaState>>({});
  const [filters, setFilters] = useState<Filters>(
    initial === 'empty' ? { ...noFilter, owner: 'Inès Moreau' } : noFilter,
  );
  const [views, setViews] = useState(builtIn);
  const [current, setCurrent] = useState(initial === 'empty' ? '' : 'all');
  const [sort, setSort] = useState<Sort>({ key: 'errors', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [opened, setOpened] = useState<string>();
  const [viewName, setViewName] = useState<string>();
  const toasts = useToasts();
  useSlash();

  const all = areas.map((area) => ({ ...area, state: states[area.id] ?? area.state }));
  const found = sorted(
    all.filter((area) => keep(area, filters)),
    sort,
    value,
  );
  const { shown, footer } = paginate(found, page, setPage, { size: 8, noun: 'AREAs' });
  const count = (filter: Filters) => String(all.filter((area) => keep(area, filter)).length);
  const record = all.find((area) => area.id === opened);

  const change = (next: Partial<Filters>) => {
    setFilters({ ...filters, ...next });
    setCurrent('');
    setPage(0);
  };
  const show = (id: string) => {
    const next = views.find((item) => item.id === id);
    if (!next) return;
    setFilters(next.filters);
    setCurrent(id);
    setPage(0);
  };
  const navigate = (href: string) => {
    if (href.startsWith('#/areas/view/')) show(href.slice('#/areas/view/'.length));
    else if (href === adminHref('areas') && opened) setOpened(undefined);
    else void openScreen(href);
  };

  return (
    <AdminFrame current="areas" viewer={role} onNavigate={navigate}>
      {record ? (
        <AreaDetail
          area={record}
          role={role}
          onStateChange={(state) => setStates({ ...states, [record.id]: state })}
        />
      ) : (
        <>
          <RoleBanner role={role} />
          <PageHeader
            title="AREAs"
            intro={`${all.length} AREAs · ${count({ ...noFilter, state: 'active' })} active · ${count({ ...noFilter, onlyErrors: true })} in error`}
          />
          <SavedViews
            label="Saved views"
            current={current}
            views={views.map((item) => ({
              id: item.id,
              label: item.label,
              href: `#/areas/view/${item.id}`,
              count: count(item.filters),
              ...('isSaved' in item && { isSaved: item.isSaved }),
            }))}
            actions={
              <>
                <ToolButton
                  icon={BookmarkPlus}
                  label="Save the view"
                  onPress={() => setViewName('')}
                />
                <ToolButton
                  icon={Link2}
                  label="Copy the link"
                  onPress={() => {
                    const link = `${window.location.href.split('#')[0]}#/areas/view/${current || 'all'}`;
                    void navigator.clipboard?.writeText(link).catch(() => {});
                    toasts.say('Link to the view copied');
                  }}
                />
              </>
            }
          />
          <FilterBar label="Filters">
            <SearchField
              label="Search an AREA"
              placeholder="AREA name or owner"
              clearLabel="Clear the search"
              shortcut="/"
              value={filters.query}
              onChange={(query) => change({ query })}
            />
            <FilterSelect
              label="Owner"
              options={options('Any', [...all.map((area) => area.owner), 'Inès Moreau'])}
              value={filters.owner}
              isActive={filters.owner !== ''}
              onChange={(owner) => change({ owner })}
            />
            <FilterSelect
              label="Service"
              options={options(
                'Any',
                all.flatMap((area) => area.services.map((mark) => drops[mark]?.name ?? mark)),
              )}
              value={filters.service}
              isActive={filters.service !== ''}
              onChange={(service) => change({ service })}
            />
            <FilterSelect
              label="State"
              options={[
                { id: '', label: 'Any' },
                ...Object.entries(areaStates).map(([id, { label }]) => ({ id, label })),
              ]}
              value={filters.state}
              isActive={filters.state !== ''}
              onChange={(state) => change({ state })}
            />
            <FilterToggle
              label="In error"
              icon={CircleAlert}
              isSelected={filters.onlyErrors}
              onChange={(onlyErrors) => change({ onlyErrors })}
            />
          </FilterBar>
          {view === 'error' ? (
            <LoadError what="The AREAs" reference="adm-a20c4" onRetry={retry} />
          ) : view !== 'loading' && found.length === 0 ? (
            <EmptyState
              size="compact"
              icon={Layers}
              title="No AREA"
              body={
                filters.owner === 'Inès Moreau'
                  ? 'Inès Moreau has not created any AREA yet. AREAs are created in the application, by their owner.'
                  : 'No AREA matches these filters.'
              }
              action={
                <Button
                  label="Clear the filters"
                  icon={X}
                  onPress={() => {
                    change(noFilter);
                    setCurrent('all');
                  }}
                />
              }
            />
          ) : (
            <DataTable
              label="AREAs"
              emptyLabel="No AREA"
              isLoading={view === 'loading'}
              loadingLabel="Loading…"
              sort={sort}
              onSortChange={setSort}
              onRowAction={setOpened}
              columns={[
                { key: 'name', label: 'AREA', isSortable: true },
                { key: 'owner', label: 'Owner', isSortable: true, isHiddenOnSmall: true },
                { key: 'services', label: 'Services', isSortable: true, isHiddenOnMedium: true },
                { key: 'state', label: 'State', isSortable: true },
                { key: 'last', label: 'Last run', isSortable: true, isHiddenOnSmall: true },
                { key: 'errors', label: 'Errors 24 h', isSortable: true, align: 'end' },
              ]}
              rows={(view === 'loading' ? [] : shown).map((area) => ({
                id: area.id,
                cells: {
                  name: (
                    <Text as="span" variant="strong">
                      {area.name}
                    </Text>
                  ),
                  owner: <Link href={adminHref('user')}>{area.owner}</Link>,
                  services: (
                    <ServiceStack
                      label={area.services.map((mark) => drops[mark]?.name).join(', ')}
                      services={area.services.map((mark) => ({
                        id: mark,
                        mark,
                        color: drops[mark]?.color ?? 'off',
                      }))}
                    />
                  ),
                  state: <AreaBadge state={area.state} />,
                  last: area.last,
                  errors:
                    area.errors > 0 ? (
                      <Text as="span" variant="strong" tone="danger">
                        {area.errors.toLocaleString('en')}
                      </Text>
                    ) : (
                      0
                    ),
                },
              }))}
              footer={footer}
            />
          )}
          <Dialog
            isOpen={viewName !== undefined}
            onOpenChange={() => setViewName(undefined)}
            title="Save this view"
            icon={BookmarkPlus}
            actions={
              <>
                <Button variant="soft" label="Cancel" onPress={() => setViewName(undefined)} />
                <Button
                  label="Save"
                  isDisabled={!viewName?.trim()}
                  onPress={() => {
                    const id = `saved-${views.length}`;
                    setViews([
                      ...views,
                      { id, label: viewName?.trim() ?? '', isSaved: true, filters },
                    ]);
                    setCurrent(id);
                    setViewName(undefined);
                    toasts.say('View saved');
                  }}
                />
              </>
            }
          >
            <TextField label="Name of the view" value={viewName ?? ''} onChange={setViewName} />
          </Dialog>
          {toasts.region}
        </>
      )}
    </AdminFrame>
  );
}
