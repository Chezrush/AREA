import { CircleSlash, Info, RotateCw, ScrollText } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { Code } from '../components/Code';
import type { Sort } from '../components/DataTable';
import { EmptyState } from '../components/EmptyState';
import { Kbd } from '../components/Kbd';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { Pagination } from '../components/Pagination';
import { Text } from '../components/Text';
import { createToasts, ToastRegion } from '../components/Toast';
import { type AdminRole, adminHref } from './frame';

/** What a screen shows: its data, the wait for it, nothing, or a failed load. */
export type View = 'ready' | 'loading' | 'empty' | 'error';

/** The view of a screen, which "Try again" brings back to the data. */
export function useView(initial: View) {
  const [view, setView] = useState(initial);
  return { view, retry: () => setView('ready') };
}

/** "/" focuses the search field of the page. */
export function useSlash() {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target instanceof Element ? event.target : null;
      if (event.key !== '/' || target?.closest('input, textarea, [role="dialog"]')) return;
      const field = document.querySelector<HTMLInputElement>('main input[type="search"]');
      if (!field) return;
      event.preventDefault();
      field.focus();
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, []);
}

/** The toasts of one screen, and the region that shows them. */
export function useToasts() {
  const [toasts] = useState(createToasts);
  return {
    say: (message: string) => toasts.show({ message, kind: 'success' }),
    region: <ToastRegion toasts={toasts} label="Messages" closeLabel="Close the message" />,
  };
}

type Value = string | number;

/** The items in the order of the sort; `value` reads what a column compares. */
export function sorted<T>(items: readonly T[], sort: Sort, value: (item: T, key: string) => Value) {
  const sign = sort.direction === 'ascending' ? 1 : -1;
  return [...items].sort((left, right) => {
    const a = value(left, sort.key);
    const b = value(right, sort.key);
    const order =
      typeof a === 'number' && typeof b === 'number' ? a - b : String(a).localeCompare(String(b));
    return order * sign;
  });
}

/** Whether every word typed is in the text, without case nor accents. */
export function matches(text: string, query: string) {
  const plain = (value: string) =>
    value
      .normalize('NFD')
      .replace(/\p{Diacritic}/gu, '')
      .toLowerCase();
  return plain(text).includes(plain(query.trim()));
}

/** "Any" first, then the values found in the data. */
export function options(all: string, values: readonly string[]) {
  return [
    { id: '', label: all },
    ...[...new Set(values)].sort().map((value) => ({ id: value, label: value })),
  ];
}

/** One page of a list, and its foot. */
export function paginate<T>(
  items: readonly T[],
  page: number,
  setPage: (page: number) => void,
  { size, noun, isSelectable = false }: { size: number; noun: string; isSelectable?: boolean },
) {
  const last = Math.max(0, Math.ceil(items.length / size) - 1);
  const at = Math.min(page, last);
  const shown = items.slice(at * size, (at + 1) * size);
  return {
    shown,
    footer: (
      <Pagination
        summary={
          items.length === 0
            ? `No ${noun}`
            : `${at * size + 1}–${at * size + shown.length} of ${items.length} ${noun}`
        }
        hints={
          <>
            <Kbd>J</Kbd>
            <Kbd>K</Kbd> move · <Kbd>Enter</Kbd> open
            {isSelectable && (
              <>
                {' · '}
                <Kbd>Space</Kbd> select
              </>
            )}
          </>
        }
        previousLabel="Previous page"
        nextLabel="Next page"
        {...(at > 0 && { onPrevious: () => setPage(at - 1) })}
        {...(at < last && { onNext: () => setPage(at + 1) })}
      />
    ),
  };
}

/** A failed load, with the reference to give and a way to try again. */
export function LoadError({
  what,
  reference,
  onRetry,
}: {
  what: string;
  reference: string;
  onRetry: () => void;
}) {
  return (
    <Notice
      kind="danger"
      title={`${what} could not be loaded`}
      body={
        <>
          The administration server did not answer (error 503). Nothing was changed. Reference:{' '}
          <Code>{reference}</Code>
        </>
      }
      action={<Button label="Try again" icon={RotateCw} size="sm" onPress={onRetry} />}
    />
  );
}

/** What the reader of this role may do, above the page. Nothing for the other roles. */
export function RoleBanner({ role }: { role: AdminRole }) {
  if (role === 'support')
    return (
      <Banner icon={Info}>
        Support role. You see users, AREAs and runs, and can act on them. The other sections are
        hidden; what needs another role stays visible, disabled, with the reason.
      </Banner>
    );
  if (role === 'readonly')
    return (
      <Banner icon={Info}>
        Read only role. You can see everything except GDPR and the team. No action is possible: they
        stay visible, disabled, with the reason.
      </Banner>
    );
  return null;
}

/** A section reached by its address, by someone whose role does not open it. */
export function NotInRole({ section, roles }: { section: string; roles: string }) {
  return (
    <>
      <PageHeader title={section} />
      <EmptyState
        size="compact"
        icon={CircleSlash}
        title="Not in your role"
        lead={`${section} is reserved for the ${roles} roles.`}
        body="Your Support role gives access to users, AREAs and runs. So this section does not show in your navigation; you got here through a direct link."
        action={
          <>
            <Button label="Back to the overview" href={adminHref('overview')} />
            <AskAccess />
          </>
        }
      />
    </>
  );
}

function AskAccess() {
  const [isAsked, setAsked] = useState(false);
  return (
    <Button
      variant="soft"
      label={isAsked ? 'Access asked to an administrator' : 'Ask an administrator for access'}
      isDisabled={isAsked}
      onPress={() => setAsked(true)}
    />
  );
}

/** Under the form of an action, what will be kept of it. */
export function AuditNote({ name = 'Camille Roux' }: { name?: string }) {
  return (
    <Text variant="caption" tone="muted" icon={ScrollText}>
      Written to the audit log: {name}, this action, now, the reason.
    </Text>
  );
}
