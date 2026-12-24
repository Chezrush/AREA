import { Blocks, ChevronRight } from 'lucide-react';
import { useState } from 'react';
import { DataTable, type Sort } from '../components/DataTable';
import { EmptyState } from '../components/EmptyState';
import { Identity } from '../components/Identity';
import { PageHeader } from '../components/PageHeader';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { ToolButton } from '../components/ToolButton';
import { AdminFrame, type AdminRole, adminHref, openScreen } from './frame';
import { LoadError, NotInRole, paginate, RoleBanner, sorted, useView, type View } from './list-kit';
import { ServiceDetail } from './service';
import { every, type Service, serviceStates, services } from './services-data';

const value = (service: Service, key: string) =>
  ({
    name: service.name,
    state: { failing: 0, degraded: 1, ok: 2 }[service.state],
    users: service.users ?? -1,
    areas: service.areas,
    interval: service.interval ?? -1,
    quota: service.quota,
  })[key] ?? '';

export interface ServicesScreenProps {
  role?: AdminRole;
  view?: View;
}

/** The providers AREA connects to; a row opens its settings. */
export function ServicesScreen({ role = 'admin', view: initial = 'ready' }: ServicesScreenProps) {
  const { view, retry } = useView(initial);
  const [sort, setSort] = useState<Sort>({ key: 'name', direction: 'ascending' });
  const [page, setPage] = useState(0);
  const [opened, setOpened] = useState<string>();
  const record = services.find((service) => service.id === opened);
  const { shown, footer } = paginate(sorted(services, sort, value), page, setPage, {
    size: 7,
    noun: 'services',
  });
  const navigate = (href: string) => {
    if (href === adminHref('services') && opened) setOpened(undefined);
    else void openScreen(href);
  };

  let content = (
    <DataTable
      label="Services"
      emptyLabel="No service"
      isLoading={view === 'loading'}
      loadingLabel="Loading…"
      sort={sort}
      onSortChange={setSort}
      onRowAction={setOpened}
      columns={[
        { key: 'name', label: 'Service', isSortable: true },
        { key: 'state', label: 'State', isSortable: true },
        {
          key: 'users',
          label: 'Connected users',
          isSortable: true,
          align: 'end',
          isHiddenOnSmall: true,
        },
        { key: 'areas', label: 'Dependent AREAs', isSortable: true, align: 'end' },
        { key: 'interval', label: 'Interval', isSortable: true, isHiddenOnMedium: true },
        { key: 'quota', label: 'Quota', isSortable: true, isHiddenOnMedium: true },
        { key: 'open', label: 'Settings', align: 'end', isHiddenOnSmall: true },
      ]}
      rows={(view === 'loading' ? [] : shown).map((service) => ({
        id: service.id,
        cells: {
          name: (
            <Identity
              leading={<ServiceDrop mark={service.mark} color={service.color} size="sm" />}
              name={service.name}
            />
          ),
          state: <StatusBadge {...serviceStates[service.state]} />,
          users: service.users?.toLocaleString('en') ?? '—',
          areas: service.areas.toLocaleString('en'),
          interval: every(service.interval),
          quota: service.quota,
          open: (
            <ToolButton
              icon={ChevronRight}
              aria-label={`Settings of ${service.name}`}
              onPress={() => setOpened(service.id)}
            />
          ),
        },
      }))}
      footer={footer}
    />
  );
  if (view === 'error')
    content = <LoadError what="The services" reference="adm-s3m1x" onRetry={retry} />;
  if (view === 'empty')
    content = (
      <EmptyState
        size="compact"
        icon={Blocks}
        title="No service"
        body="This server has no provider configured yet. Services are added in the configuration of the server, then appear here."
      />
    );

  return (
    <AdminFrame current="services" viewer={role} onNavigate={navigate}>
      {role === 'support' ? (
        <NotInRole section="Services" roles="Ops and Administrator" />
      ) : record ? (
        <ServiceDetail service={record} role={role} />
      ) : (
        <>
          <RoleBanner role={role} />
          <PageHeader
            title="Services"
            intro="The providers AREA connects to. A disabled service stops starting its AREAs."
          />
          {content}
        </>
      )}
    </AdminFrame>
  );
}
