import { Download, ScrollText, X } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { FilterBar, FilterSelect } from '../components/FilterBar';
import { KeyValue } from '../components/KeyValue';
import { PageHeader } from '../components/PageHeader';
import { SearchField } from '../components/SearchField';
import { Text } from '../components/Text';
import { AdminFrame, type AdminRole } from './frame';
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

interface Entry {
  id: string;
  when: string;
  /** Days ago. */
  day: number;
  who: string;
  action: string;
  /** The family of the action, to filter. */
  kind: string;
  what: string;
  target: string;
  reason: string;
}

type Row = readonly [string, number, string, string, string, string, string, string?];

const rows: readonly Row[] = [
  [
    '09:41',
    0,
    'Camille Roux',
    'Sign in',
    'signed in to the back-office',
    'Account',
    'Firefox · Paris · second step passed',
  ],
  [
    '09:35',
    0,
    'Camille Roux',
    'Approve a request',
    'approved a request of Sofia Alves',
    'Account',
    'Deletion of the account of Théo Lambert',
    'GDPR request checked',
  ],
  [
    '09:30',
    0,
    'Camille Roux',
    'Run again',
    'ran 3 runs again',
    'Run',
    'Failed for good',
    'After the Gmail fix',
  ],
  [
    '09:12',
    0,
    'Camille Roux',
    'Change a setting',
    'set the interval of Twitch to 60 s',
    'Service',
    'Service Twitch',
  ],
  [
    'Yesterday 18:20',
    1,
    'Hugo Petit',
    'Pause an AREA',
    'paused an AREA',
    'AREA',
    '"Deployment alert", Sarah Cohen',
    'Webhook in a loop, 4,000 calls/h',
  ],
  ['Yesterday 11:02', 1, 'Nadia Benali', 'Export', 'exported the log', 'Log', 'Audit log'],
  [
    'Mon 09:12',
    3,
    'Camille Roux',
    'Change a role',
    'gave the Support role',
    'Account',
    'Nadia Benali',
    'Joined the support team',
  ],
  [
    'Mon 08:47',
    3,
    'Camille Roux',
    'Disable an account',
    'disabled the account',
    'Account',
    'Théo Lambert',
    'Asked by the user, ticket SUP-2240',
  ],
  [
    'Mon 08:30',
    3,
    'Nadia Benali',
    'Sign in',
    'failed to sign in',
    'Account',
    'Wrong second step code, 1 try',
  ],
  ['Sun 22:05', 4, 'System', 'Pause an AREA', 'paused 2 AREAs', 'AREA', 'Twitch, expired tokens'],
  [
    'Sat 16:40',
    5,
    'Sofia Alves',
    'Delete an account',
    'deleted an account',
    'Account',
    'usr_1Wc6rB8',
    'Asked by the user',
  ],
  [
    'Fri 10:15',
    6,
    'Yanis Kaci',
    'Change a setting',
    'turned a flag on for 10%',
    'Flag',
    'builder-v2',
  ],
  [
    '12 Dec 14:00',
    12,
    'Hugo Petit',
    'Change a setting',
    'changed the quota of GitHub',
    'Service',
    'Service GitHub',
    'New limit of the provider',
  ],
];

const sample: readonly Entry[] = rows.map(
  ([when, day, who, kind, action, what, target, reason], index) => ({
    id: String(index),
    when,
    day,
    who,
    kind,
    action,
    what,
    target,
    reason: reason === undefined ? '—' : `"${reason}"`,
  }),
);

const periods = [
  { id: '0', label: 'Today' },
  { id: '6', label: '7 days' },
  { id: '29', label: '30 days' },
];

const none = { query: '', who: '', kind: '', what: '', period: '29' };

const csv = (entries: readonly Entry[]) =>
  [['When', 'Who', 'Action', 'Target', 'Reason']]
    .concat(entries.map((e) => [e.when, e.who, e.action, e.target, e.reason]))
    .map((line) => line.map((cell) => `"${cell.replaceAll('"', '""')}"`).join(','))
    .join('\n');

function download(text: string) {
  const link = document.createElement('a');
  link.href = `data:text/csv;charset=utf-8,${encodeURIComponent(text)}`;
  link.download = 'audit-log.csv';
  link.click();
}

export interface AuditScreenProps {
  role?: AdminRole;
  view?: View;
}

/** Every action of the back-office: searched, filtered, sorted and exported. */
export function AuditScreen({ role = 'admin', view: initial = 'ready' }: AuditScreenProps) {
  const { view, retry } = useView(initial);
  const [entries, setEntries] = useState(sample);
  const [filters, setFilters] = useState(
    initial === 'empty' ? { ...none, who: 'Nadia Benali', kind: 'Delete an account' } : none,
  );
  const [sort, setSort] = useState<Sort>({ key: 'when', direction: 'descending' });
  const [page, setPage] = useState(0);
  const [opened, setOpened] = useState<string>();
  const toasts = useToasts();
  useSlash();

  const found = sorted(
    entries.filter(
      (entry) =>
        matches(`${entry.who} ${entry.action} ${entry.target} ${entry.reason}`, filters.query) &&
        (filters.who === '' || entry.who === filters.who) &&
        (filters.kind === '' || entry.kind === filters.kind) &&
        (filters.what === '' || entry.what === filters.what) &&
        entry.day <= Number(filters.period),
    ),
    sort,
    // The sample is written newest first.
    (entry, key) => (key === 'when' ? -entries.indexOf(entry) : entry[key as 'who']),
  );
  const { shown, footer } = paginate(found, page, setPage, { size: 10, noun: 'entries' });
  const record = entries.find((entry) => entry.id === opened);
  const change = (next: Partial<typeof none>) => {
    setFilters({ ...filters, ...next });
    setPage(0);
  };

  const exportLog = () => {
    download(csv(found));
    toasts.say(`${found.length} entries exported`);
    setEntries([
      {
        id: `export-${entries.length}`,
        when: 'Just now',
        day: 0,
        who: 'Camille Roux',
        kind: 'Export',
        action: 'exported the log',
        what: 'Log',
        target: 'Audit log',
        reason: '—',
      },
      ...entries,
    ]);
  };

  return (
    <AdminFrame current="audit" viewer={role}>
      {role === 'support' ? (
        <NotInRole section="Audit log" roles="Ops, Privacy, Read only and Administrator" />
      ) : (
        <>
          <RoleBanner role={role} />
          <PageHeader
            title="Audit log"
            intro="Every action of the back-office: who, what, when, with which reason. Nothing in it is changed, nothing is erased."
            actions={
              <Button
                label="Export as CSV"
                icon={Download}
                isDisabled={role === 'readonly' || view !== 'ready' || found.length === 0}
                onPress={exportLog}
              />
            }
          />
          <FilterBar label="Filters">
            <SearchField
              label="Search the log"
              placeholder="Search the log"
              clearLabel="Clear the search"
              shortcut="/"
              value={filters.query}
              onChange={(query) => change({ query })}
            />
            {(
              [
                ['who', 'Author'],
                ['kind', 'Action'],
                ['what', 'Target'],
              ] as const
            ).map(([key, label]) => (
              <FilterSelect
                key={key}
                label={label}
                options={options(
                  'Any',
                  entries.map((entry) => entry[key]),
                )}
                value={filters[key]}
                isActive={filters[key] !== ''}
                onChange={(next) => change({ [key]: next })}
              />
            ))}
            <FilterSelect
              label="Period"
              options={periods}
              value={filters.period}
              onChange={(period) => change({ period })}
            />
          </FilterBar>
          {view === 'error' ? (
            <LoadError what="The audit log" reference="adm-j6w3e" onRetry={retry} />
          ) : view !== 'loading' && found.length === 0 ? (
            <EmptyState
              size="compact"
              icon={ScrollText}
              title="Nothing in the log"
              body={
                filters.who === 'Nadia Benali' && filters.kind === 'Delete an account'
                  ? 'Nadia Benali deleted no account in these 30 days. Expected: the Support role cannot do it.'
                  : 'No entry matches these filters.'
              }
              action={<Button label="Clear the filters" icon={X} onPress={() => change(none)} />}
            />
          ) : (
            <DataTable
              label="Audit log"
              emptyLabel="Nothing in the log"
              isLoading={view === 'loading'}
              loadingLabel="Loading…"
              sort={sort}
              onSortChange={setSort}
              onRowAction={setOpened}
              columns={[
                { key: 'when', label: 'When', isSortable: true },
                { key: 'who', label: 'Who', isSortable: true },
                { key: 'action', label: 'Action', isSortable: true },
                { key: 'target', label: 'Target', isSortable: true, isHiddenOnSmall: true },
                { key: 'reason', label: 'Reason', isSortable: true, isHiddenOnMedium: true },
              ]}
              rows={(view === 'loading' ? [] : shown).map((entry) => ({
                id: entry.id,
                cells: {
                  when: entry.when,
                  who: (
                    <Text as="span" variant="strong">
                      {entry.who}
                    </Text>
                  ),
                  action: entry.action,
                  target: entry.target,
                  reason: entry.reason,
                },
              }))}
              footer={footer}
            />
          )}
          <Dialog
            isOpen={record !== undefined}
            onOpenChange={() => setOpened(undefined)}
            title="Entry of the log"
            icon={ScrollText}
            actions={<Button label="Close" onPress={() => setOpened(undefined)} />}
          >
            {record && (
              <KeyValue
                rows={[
                  { label: 'When', value: record.when },
                  { label: 'Who', value: record.who },
                  { label: 'Action', value: record.action },
                  { label: 'Target', value: record.target },
                  { label: 'Reason', value: record.reason },
                ]}
              />
            )}
          </Dialog>
          {toasts.region}
        </>
      )}
    </AdminFrame>
  );
}
