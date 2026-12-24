import {
  Bell,
  Boxes,
  CircleAlert,
  CircleCheck,
  Container,
  Database,
  FlaskConical,
  type LucideIcon,
  Server,
  TriangleAlert,
  Zap,
} from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { CardGrid } from '../components/CardGrid';
import { Code } from '../components/Code';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { KeyValue } from '../components/KeyValue';
import { Link } from '../components/Link';
import { Meter } from '../components/Meter';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { SegmentedControl } from '../components/SegmentedControl';
import { StatusBadge } from '../components/StatusBadge';
import { StatusCard } from '../components/StatusCard';
import { Text } from '../components/Text';
import { AdminFrame, type AdminRole, openScreen } from './frame';
import { LoadError, NotInRole, sorted, useView, type View } from './list-kit';

const nodes = [
  { id: 'node-a1', isUnderPressure: false, version: 'v1.31.4', cpu: 42, memory: 61 },
  { id: 'node-a2', isUnderPressure: false, version: 'v1.31.4', cpu: 38, memory: 57 },
  { id: 'node-b1', isUnderPressure: true, version: 'v1.31.4', cpu: 71, memory: 88 },
];

const deployments = [
  { id: 'api', version: '1.4.2', ready: 3, wanted: 3 },
  { id: 'web', version: '1.4.2', ready: 2, wanted: 2 },
  { id: 'worker-triggers', version: '1.4.2', ready: 4, wanted: 4 },
  { id: 'worker-reactions', version: '1.4.2', ready: 3, wanted: 4 },
  { id: 'notifier', version: '1.4.1', ready: 2, wanted: 2 },
  { id: 'redis', version: '7.4', ready: 1, wanted: 1 },
];

const suffixes = ['x2kq', 'm8tn', 'p4cz', 'q7wb'];

const podsOf = ({ id, ready, wanted }: (typeof deployments)[number]) =>
  suffixes.slice(0, wanted).map((suffix, index) => {
    const isDown = index >= ready;
    return {
      id: `${id}-7d9f-${suffix}`,
      isDown,
      restarts: isDown ? 14 : index === 2 ? 1 : 0,
      age: isDown ? 42 : 4320,
    };
  });

const health: readonly {
  id: string;
  title: string;
  icon: LucideIcon;
  isDegraded?: boolean;
  detail: string;
  facts: readonly [string, string][];
}[] = [
  {
    id: 'api',
    title: 'API',
    icon: Server,
    detail: 'p95 182 ms · 0.02% of errors',
    facts: [
      ['p95', '182 ms'],
      ['Errors', '0.02%'],
    ],
  },
  {
    id: 'triggers',
    title: 'Triggers',
    icon: Zap,
    detail: '41 checks queued',
    facts: [
      ['Queued', '41'],
      ['Oldest', '12 s'],
    ],
  },
  {
    id: 'reactions',
    title: 'Reactions',
    icon: Boxes,
    isDegraded: true,
    detail: 'The queue is 2 min late',
    facts: [
      ['Lateness', '2 min'],
      ['Queued', '318'],
    ],
  },
  {
    id: 'push',
    title: 'Push notifications',
    icon: Bell,
    detail: '99.1% delivered today',
    facts: [
      ['Delivered', '99.1%'],
      ['Refused', '41'],
    ],
  },
  {
    id: 'database',
    title: 'Database',
    icon: Database,
    detail: '38% of the space used',
    facts: [
      ['Space', '38%'],
      ['Connections', '24 / 100'],
    ],
  },
  {
    id: 'redis',
    title: 'Redis queue',
    icon: Container,
    detail: '12 MB · 0 rejected',
    facts: [
      ['Memory', '12 MB'],
      ['Rejected', '0'],
    ],
  },
];

const up = { id: 'ascending' as const };

export interface InfrastructureScreenProps {
  role?: AdminRole;
  view?: View;
  /** A server run with Docker Compose has no node nor pod to show. */
  isCompose?: boolean;
}

/** What runs, read only. */
export function InfrastructureScreen({
  role = 'admin',
  view: initial = 'ready',
  isCompose = false,
}: InfrastructureScreenProps) {
  const { view, retry } = useView(initial);
  const [space, setSpace] = useState(initial === 'empty' ? 'staging' : 'production');
  const [nodeSort, setNodeSort] = useState<Sort>({ key: 'name', direction: up.id });
  const [sort, setSort] = useState<Sort>({ key: 'name', direction: up.id });
  const [podSort, setPodSort] = useState<Sort>({ key: 'name', direction: up.id });
  const [chosen, setChosen] = useState('worker-reactions');
  const [card, setCard] = useState<string>();
  const isLoading = view === 'loading';
  const deployment = deployments.find((item) => item.id === chosen);
  const opened = health.find((item) => item.id === card);

  const kubernetes = (
    <>
      <Panel title={`Nodes · ${nodes.length}`} isBare>
        <DataTable
          label="Nodes"
          emptyLabel="No node"
          isLoading={isLoading}
          loadingLabel="Loading…"
          sort={nodeSort}
          onSortChange={setNodeSort}
          columns={[
            { key: 'name', label: 'Node', isSortable: true },
            { key: 'state', label: 'State', isSortable: true },
            { key: 'version', label: 'Version', isSortable: true, isHiddenOnMedium: true },
            { key: 'cpu', label: 'CPU', isSortable: true, isHiddenOnSmall: true },
            { key: 'memory', label: 'Memory', isSortable: true },
          ]}
          rows={(isLoading
            ? []
            : sorted(nodes, nodeSort, (node, key) =>
                key === 'cpu' || key === 'memory'
                  ? node[key]
                  : key === 'state'
                    ? Number(node.isUnderPressure)
                    : node.id,
              )
          ).map((node) => ({
            id: node.id,
            cells: {
              name: (
                <Text as="span" variant="strong">
                  {node.id}
                </Text>
              ),
              state: node.isUnderPressure ? (
                <StatusBadge kind="warn" icon={TriangleAlert} label="Memory pressure" />
              ) : (
                <StatusBadge kind="ok" icon={CircleCheck} label="Ready" />
              ),
              version: node.version,
              cpu: (
                <Meter label={`CPU of ${node.id}`} layout="inline" isLabelHidden value={node.cpu} />
              ),
              memory: (
                <Meter
                  label={`Memory of ${node.id}`}
                  layout="inline"
                  isLabelHidden
                  value={node.memory}
                  dangerFrom={85}
                  dangerLabel="high"
                />
              ),
            },
          }))}
        />
      </Panel>
      <Panel
        title="Deployments"
        subtitle={`Namespace area-${space}`}
        isBare
        actions={
          <SegmentedControl
            label="Environment"
            selected={[space]}
            onChange={([next]) => next !== undefined && setSpace(next)}
            options={[
              { id: 'production', label: 'Production', icon: Server },
              { id: 'staging', label: 'Staging', icon: FlaskConical },
            ]}
          />
        }
      >
        {space === 'staging' ? (
          <EmptyState
            size="compact"
            icon={FlaskConical}
            title="Nothing in staging"
            body="No deployment in the namespace area-staging. The next deployment of the main branch will appear here."
          />
        ) : (
          <DataTable
            label="Deployments"
            emptyLabel="No deployment"
            isLoading={isLoading}
            loadingLabel="Loading…"
            sort={sort}
            onSortChange={setSort}
            onRowAction={setChosen}
            current={{ id: chosen, label: 'pods shown' }}
            columns={[
              { key: 'name', label: 'Deployment', isSortable: true },
              { key: 'version', label: 'Version', isSortable: true, isHiddenOnSmall: true },
              { key: 'ready', label: 'Ready replicas', isSortable: true, align: 'end' },
              { key: 'state', label: 'State', isSortable: true },
            ]}
            rows={(isLoading
              ? []
              : sorted(deployments, sort, (item, key) =>
                  key === 'ready'
                    ? item.ready
                    : key === 'state'
                      ? item.wanted - item.ready
                      : key === 'version'
                        ? item.version
                        : item.id,
                )
            ).map((item) => ({
              id: item.id,
              cells: {
                name: (
                  <Text as="span" variant="strong">
                    {item.id}
                  </Text>
                ),
                version: <Code>{item.version}</Code>,
                ready: `${item.ready} / ${item.wanted}`,
                state:
                  item.ready === item.wanted ? (
                    <StatusBadge kind="ok" icon={CircleCheck} label="All ready" />
                  ) : (
                    <StatusBadge
                      kind="warn"
                      icon={TriangleAlert}
                      label={`${item.wanted - item.ready} not ready`}
                    />
                  ),
              },
            }))}
          />
        )}
      </Panel>
      {space === 'production' && deployment && !isLoading && (
        <Panel title={`Pods of ${deployment.id}`} isBare>
          <DataTable
            label={`Pods of ${deployment.id}`}
            emptyLabel="No pod"
            sort={podSort}
            onSortChange={setPodSort}
            columns={[
              { key: 'name', label: 'Pod', isSortable: true },
              { key: 'state', label: 'State', isSortable: true },
              { key: 'restarts', label: 'Restarts', isSortable: true, align: 'end' },
              { key: 'age', label: 'Age', isSortable: true, align: 'end', isHiddenOnSmall: true },
            ]}
            rows={sorted(podsOf(deployment), podSort, (pod, key) =>
              key === 'restarts'
                ? pod.restarts
                : key === 'age'
                  ? pod.age
                  : key === 'state'
                    ? Number(pod.isDown)
                    : pod.id,
            ).map((pod) => ({
              id: pod.id,
              cells: {
                name: <Code>{pod.id}</Code>,
                state: pod.isDown ? (
                  <StatusBadge kind="bad" icon={CircleAlert} label="CrashLoopBackOff" />
                ) : (
                  <StatusBadge kind="ok" icon={CircleCheck} label="Running" />
                ),
                restarts: pod.restarts,
                age: pod.age < 60 ? `${pod.age} min` : `${Math.round(pod.age / 1440)} d`,
              },
            }))}
          />
        </Panel>
      )}
    </>
  );

  const compose = (
    <>
      <Notice
        kind="warning"
        icon={Container}
        title="Kubernetes not detected"
        body="This server runs with Docker Compose. There is no node nor pod to show: here is the health of each service."
      />
      <CardGrid size="sm">
        {health.map((item) => (
          <StatusCard
            key={item.id}
            icon={item.icon}
            tone={item.isDegraded ? 'orgeat' : 'pistache'}
            title={item.title}
            badge={
              item.isDegraded ? (
                <StatusBadge kind="warn" icon={TriangleAlert} label="Degraded" />
              ) : (
                <StatusBadge kind="ok" icon={CircleCheck} label="OK" />
              )
            }
            detail={item.detail}
            href={`#/infrastructure/${item.id}`}
          />
        ))}
      </CardGrid>
    </>
  );

  return (
    <AdminFrame
      current="infrastructure"
      viewer={role}
      onNavigate={(href) => {
        if (href.startsWith('#/infrastructure/')) setCard(href.split('/')[2]);
        else void openScreen(href);
      }}
    >
      {role === 'support' ? (
        <NotInRole section="Infrastructure" roles="Ops, Read only and Administrator" />
      ) : (
        <>
          <PageHeader
            title="Infrastructure"
            intro="Read only. To act, go through Grafana or the operations documentation."
            actions={
              <>
                <Link href="https://grafana.example.com" external newTabLabel="(new tab)">
                  Open in Grafana
                </Link>
                <Link href="https://docs.example.com/operations" external newTabLabel="(new tab)">
                  Operations documentation
                </Link>
              </>
            }
          />
          {view === 'error' ? (
            <LoadError what="The state of the cluster" reference="adm-k8s-502" onRetry={retry} />
          ) : isCompose ? (
            compose
          ) : (
            kubernetes
          )}
          <Dialog
            isOpen={opened !== undefined}
            onOpenChange={() => setCard(undefined)}
            title={opened?.title ?? ''}
            {...(opened && { icon: opened.icon })}
            actions={<Button label="Close" onPress={() => setCard(undefined)} />}
          >
            <KeyValue rows={(opened?.facts ?? []).map(([label, value]) => ({ label, value }))} />
          </Dialog>
        </>
      )}
    </AdminFrame>
  );
}
