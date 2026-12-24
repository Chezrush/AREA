import { History, ListChecks, RotateCw, Stamp, Users, X } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { DataTable, type Sort } from '../components/DataTable';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { Identity } from '../components/Identity';
import { KeyValue } from '../components/KeyValue';
import { Link } from '../components/Link';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { SearchField } from '../components/SearchField';
import { SelectionBar } from '../components/SelectionBar';
import { ServiceStack } from '../components/ServiceStack';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { ToolButton } from '../components/ToolButton';
import { drops } from './areas-data';
import { AdminFrame, type AdminRole, adminHref } from './frame';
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
import { duration, type Run, type RunState, runStates, runs as sample } from './runs-data';
import { ConfirmDialog } from './screen-kit';

export type RunsTab = 'search' | 'failed';

const periods = [
  { id: '0', label: 'Today' },
  { id: '6', label: 'Last 7 days' },
  { id: '29', label: 'Last 30 days' },
];

const noSearch = { query: '', area: '', owner: '', state: '', service: '', period: '0' };
const noFailedSearch = { query: '', service: '', cause: '', period: '6' };

const value = (run: Run, key: string) =>
  ({
    time: `${99 - run.day} ${run.time}`,
    area: run.area,
    owner: run.owner,
    state: runStates[run.state].label,
    where: run.where,
    seconds: run.seconds ?? -1,
    service: run.service,
    cause: run.cause ?? '',
  })[key] ?? '';

const badge = (state: RunState) => <StatusBadge {...runStates[state]} />;

const when = (run: Run) =>
  run.day === 0 ? run.time : run.day === 1 ? `Yesterday ${run.time}` : `${run.day} days ago`;

/** "Malik Diallo (2), Léa Martin (1)". */
const owners = (chosen: readonly Run[]) =>
  [...new Set(chosen.map((run) => run.owner))]
    .map((owner) => `${owner} (${chosen.filter((run) => run.owner === owner).length})`)
    .join(', ');

const plural = (count: number) => `${count} ${count === 1 ? 'run' : 'runs'}`;

function RunDetail({
  run,
  canAct,
  onClose,
  onRetry,
}: {
  run: Run;
  canAct: boolean;
  onClose: () => void;
  onRetry: () => void;
}) {
  const isFailed = run.state === 'failed';
  return (
    <Panel
      title={run.area}
      eyebrow={`Run ${run.id}`}
      actions={<ToolButton icon={X} aria-label="Close the run" onPress={onClose} />}
    >
      <span>{badge(run.state)}</span>
      <KeyValue
        rows={[
          { label: 'Owner', value: <Link href={adminHref('user')}>{run.owner}</Link> },
          { label: 'Started', value: when(run) },
          { label: 'Trigger', value: `An event of the AREA "${run.area}"` },
          ...(run.cause !== undefined
            ? [{ label: 'Cause', value: `${run.service} refused: ${run.cause.toLowerCase()}` }]
            : [{ label: 'Where', value: run.where }]),
        ]}
      />
      <DividedList label="Steps">
        <DividedRow
          title={`${run.service}, first reaction${isFailed ? ' · 5 attempts' : ''}`}
          leading={<StatusBadge {...runStates[run.state]} label="Step 1" />}
        />
        <DividedRow
          title={`Next reaction${run.state === 'succeeded' ? '' : ' · not started'}`}
          leading={
            <StatusBadge
              {...runStates[run.state === 'succeeded' ? 'succeeded' : 'queued']}
              label="Step 2"
            />
          }
        />
      </DividedList>
      <Link href={adminHref('area')}>Open in the history</Link>
      {isFailed && canAct && (
        <span>
          <Button label="Run again" icon={RotateCw} onPress={onRetry} />
        </span>
      )}
    </Panel>
  );
}

export interface RunsScreenProps {
  tab?: RunsTab;
  role?: AdminRole;
  view?: View;
}

/** Every run, searched; those that failed for good can be run again, one or many at once. */
export function RunsScreen({
  tab: initialTab = 'search',
  role = 'admin',
  view: initial = 'ready',
}: RunsScreenProps) {
  const isEmpty = initial === 'empty';
  const { view, retry } = useView(initial);
  const [tab, setTab] = useState<RunsTab>(initialTab);
  const [runs, setRuns] = useState<readonly Run[]>(
    isEmpty && initialTab === 'failed' ? sample.filter((run) => run.state !== 'failed') : sample,
  );
  const [filters, setFilters] = useState({
    ...noSearch,
    query: isEmpty && initialTab === 'search' ? 'ex_000000' : '',
  });
  const [failedFilters, setFailedFilters] = useState(noFailedSearch);
  const [sort, setSort] = useState<Sort>({ key: 'time', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [opened, setOpened] = useState<string | undefined>(
    initial === 'ready' && initialTab === 'search' ? 'ex_7Hq2kV9' : undefined,
  );
  const [selected, setSelected] = useState<string[]>([]);
  const [retried, setRetried] = useState<readonly string[]>();
  const toasts = useToasts();
  useSlash();
  const canAct = role !== 'readonly';

  const failures = runs.filter((run) => run.state === 'failed');
  const found = sorted(
    tab === 'search'
      ? runs.filter(
          (run) =>
            matches(`${run.id} ${run.area} ${run.owner}`, filters.query) &&
            (filters.area === '' || run.area === filters.area) &&
            (filters.owner === '' || run.owner === filters.owner) &&
            (filters.state === '' || run.state === filters.state) &&
            (filters.service === '' || run.service === filters.service) &&
            run.day <= Number(filters.period),
        )
      : failures.filter(
          (run) =>
            matches(`${run.area} ${run.owner}`, failedFilters.query) &&
            (failedFilters.service === '' || run.service === failedFilters.service) &&
            (failedFilters.cause === '' || run.cause === failedFilters.cause) &&
            run.day <= Number(failedFilters.period),
        ),
    sort,
    value,
  );
  const { shown, footer } = paginate(found, page, setPage, {
    size: 8,
    noun: 'runs',
    isSelectable: tab === 'failed',
  });
  const run = runs.find((item) => item.id === opened);
  const chosen = failures.filter((item) => selected.includes(item.id));
  const causes = new Set(chosen.map((item) => `${item.service}, ${item.cause?.toLowerCase()}`));
  const asked = failures.filter((item) => retried?.includes(item.id));

  const change = (next: Partial<typeof noSearch>) => {
    setFilters({ ...filters, ...next });
    setPage(0);
  };
  const changeFailed = (next: Partial<typeof noFailedSearch>) => {
    setFailedFilters({ ...failedFilters, ...next });
    setPage(0);
  };

  const empty =
    tab === 'failed' && failures.length === 0 ? (
      <EmptyState
        size="compact"
        icon={ListChecks}
        title="No failure to handle"
        body="Every run of the last 7 days succeeded or still has a planned try. Nothing waits for a new run."
      />
    ) : (
      <EmptyState
        size="compact"
        icon={History}
        title="No run"
        body={
          tab === 'search' && filters.query !== ''
            ? `No run matches "${filters.query}" in this period. Check the identifier or widen the period.`
            : 'No run matches these filters.'
        }
        action={
          <Button
            label="Clear the filters"
            icon={X}
            onPress={() => {
              change(noSearch);
              setFailedFilters(noFailedSearch);
            }}
          />
        }
      />
    );

  const content =
    view === 'error' ? (
      <LoadError what="The run history" reference="adm-e5v9t" onRetry={retry} />
    ) : view !== 'loading' && found.length === 0 ? (
      empty
    ) : (
      <DataTable
        label={tab === 'search' ? 'Runs' : 'Runs that failed for good'}
        emptyLabel="No run"
        isLoading={view === 'loading'}
        loadingLabel="Loading…"
        sort={sort}
        onSortChange={setSort}
        onRowAction={setOpened}
        {...(opened !== undefined && { current: { id: opened, label: 'shown' } })}
        {...(tab === 'failed' &&
          canAct && {
            selection: {
              selected,
              onChange: setSelected,
              rowLabel: 'Select the run',
              allLabel: 'Select all runs',
            },
          })}
        columns={
          tab === 'search'
            ? [
                { key: 'time', label: 'Started', isSortable: true },
                { key: 'area', label: 'AREA and owner', isSortable: true },
                { key: 'state', label: 'State', isSortable: true },
                { key: 'where', label: 'Where', isSortable: true, isHiddenOnSmall: true },
                {
                  key: 'seconds',
                  label: 'Duration',
                  isSortable: true,
                  align: 'end' as const,
                  isHiddenOnSmall: true,
                },
              ]
            : [
                { key: 'time', label: 'Failed at', isSortable: true },
                { key: 'area', label: 'AREA', isSortable: true },
                { key: 'owner', label: 'Owner', isSortable: true, isHiddenOnSmall: true },
                { key: 'service', label: 'Service', isSortable: true, isHiddenOnSmall: true },
                { key: 'cause', label: 'Cause', isSortable: true },
                { key: 'history', label: 'History', isHiddenOnSmall: true },
              ]
        }
        rows={(view === 'loading' ? [] : shown).map((item) => ({
          id: item.id,
          cells: {
            time: when(item),
            area:
              tab === 'search' ? (
                <Identity name={item.area} detail={item.owner} />
              ) : (
                <Text as="span" variant="strong">
                  {item.area}
                </Text>
              ),
            state: badge(item.state),
            where: item.where,
            seconds: duration(item.seconds),
            owner: <Link href={adminHref('user')}>{item.owner}</Link>,
            service: (
              <ServiceStack
                label={item.service}
                services={[
                  { id: item.mark, mark: item.mark, color: drops[item.mark]?.color ?? 'off' },
                ]}
              />
            ),
            cause: item.cause,
            history: <Link href={adminHref('area')}>History</Link>,
          },
        }))}
        footer={footer}
      />
    );

  const today = runs.filter((item) => item.day === 0).length;
  const table = (
    <div className="flex flex-col gap-4">
      {tab === 'search' ? (
        <FilterBar label="Filters">
          <SearchField
            label="Search a run"
            placeholder="Identifier, AREA or owner"
            clearLabel="Clear the search"
            shortcut="/"
            value={filters.query}
            onChange={(query) => change({ query })}
          />
          {(
            [
              ['area', 'AREA'],
              ['owner', 'Owner'],
              ['service', 'Service'],
            ] as const
          ).map(([key, label]) => (
            <FilterSelect
              key={key}
              label={label}
              options={options(
                'Any',
                runs.map((item) => item[key]),
              )}
              value={filters[key]}
              isActive={filters[key] !== ''}
              onChange={(next) => change({ [key]: next })}
            />
          ))}
          <FilterSelect
            label="State"
            options={[
              { id: '', label: 'Any' },
              ...Object.entries(runStates).map(([id, { label }]) => ({ id, label })),
            ]}
            value={filters.state}
            isActive={filters.state !== ''}
            onChange={(state) => change({ state })}
          />
          <FilterSelect
            label="Period"
            options={periods}
            value={filters.period}
            isActive
            onChange={(period) => change({ period })}
          />
        </FilterBar>
      ) : (
        <FilterBar label="Filters">
          <SearchField
            label="Search a failure"
            placeholder="AREA or owner"
            clearLabel="Clear the search"
            shortcut="/"
            value={failedFilters.query}
            onChange={(query) => changeFailed({ query })}
          />
          <FilterSelect
            label="Service"
            options={options(
              'Any',
              failures.map((item) => item.service),
            )}
            value={failedFilters.service}
            isActive={failedFilters.service !== ''}
            onChange={(service) => changeFailed({ service })}
          />
          <FilterSelect
            label="Cause"
            options={options(
              'Any',
              failures.map((item) => item.cause ?? ''),
            )}
            value={failedFilters.cause}
            isActive={failedFilters.cause !== ''}
            onChange={(cause) => changeFailed({ cause })}
          />
          <FilterSelect
            label="Period"
            options={periods}
            value={failedFilters.period}
            onChange={(period) => changeFailed({ period })}
          />
        </FilterBar>
      )}
      {run ? (
        <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 min-[1240px]:grid-cols-[minmax(0,1fr)_340px]">
          {content}
          <RunDetail
            run={run}
            canAct={canAct}
            onClose={() => setOpened(undefined)}
            onRetry={() => {
              setRuns(
                runs.map((item) =>
                  item.id === run.id
                    ? { ...item, state: 'queued', where: 'Waiting for a worker' }
                    : item,
                ),
              );
              toasts.say(`Run ${run.id} queued again`);
            }}
          />
        </div>
      ) : (
        content
      )}
      {tab === 'failed' && chosen.length > 0 && (
        <SelectionBar
          countLabel={`${chosen.length} selected`}
          {...(causes.size === 1 && { detail: `All ${[...causes][0]}` })}
          clearLabel="Unselect all"
          onClear={() => setSelected([])}
          actions={
            <Button
              label="Run the selection again"
              icon={RotateCw}
              size="sm"
              onPress={() => setRetried(chosen.map((item) => item.id))}
            />
          }
        />
      )}
    </div>
  );

  return (
    <AdminFrame current="runs" viewer={role}>
      <RoleBanner role={role} />
      <PageHeader
        title="Runs"
        intro={
          tab === 'search'
            ? `${today} today. The full detail opens in the existing history of the application.`
            : 'Failed for good: no more try is planned. Run them again once the cause is fixed.'
        }
        {...(tab === 'failed' &&
          canAct && {
            actions: (
              <Button
                label="Run the selection again"
                icon={RotateCw}
                isDisabled={chosen.length === 0}
                onPress={() => setRetried(chosen.map((item) => item.id))}
              />
            ),
          })}
      />
      <Tabs
        label="Views of the runs"
        selected={tab}
        onChange={(id) => {
          setTab(id as RunsTab);
          setOpened(undefined);
          setPage(0);
          setSort({ key: 'time', direction: 'descending' });
        }}
        items={[
          { id: 'search', label: 'Search', content: table },
          { id: 'failed', label: 'Failed for good', count: failures.length, content: table },
        ]}
      />
      {retried && (
        <ConfirmDialog
          title={`Run ${plural(asked.length)} again?`}
          icon={RotateCw}
          confirmLabel={`Run ${plural(asked.length)} again`}
          onClose={() => setRetried(undefined)}
          onConfirm={() => {
            setRuns(
              runs.map((item) =>
                retried.includes(item.id)
                  ? { ...item, state: 'queued', where: 'Waiting for a worker' }
                  : item,
              ),
            );
            setSelected([]);
            setRetried(undefined);
            toasts.say(`${plural(asked.length)} queued again`);
          }}
          facts={[
            {
              icon: RotateCw,
              text: `${plural(asked.length)} ${asked.length === 1 ? 'starts' : 'start'} again from the step that failed.`,
            },
            {
              icon: Users,
              text: `Owners concerned: ${owners(asked)}. They will see the new tries in their history.`,
            },
            { icon: Stamp, text: 'If the cause is not fixed, they will fail again.' },
          ]}
        />
      )}
      {toasts.region}
    </AdminFrame>
  );
}
