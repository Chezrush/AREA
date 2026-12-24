import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Activity,
  ArrowDown,
  ArrowUp,
  Bell,
  BookOpen,
  Bug,
  Calendar,
  ChartLine,
  Cloud,
  Database,
  FileText,
  Gauge,
  GitBranch,
  Kanban,
  LifeBuoy,
  Link2,
  type LucideIcon,
  MessageSquare,
  Pencil,
  Plus,
  Server,
  ShieldCheck,
  SquareTerminal,
  Trash2,
} from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { Checkbox } from '../components/Checkbox';
import { CheckboxGroup } from '../components/CheckboxGroup';
import { Code } from '../components/Code';
import { DataTable } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { IconPicker } from '../components/IconPicker';
import { PageHeader } from '../components/PageHeader';
import { SidebarItemPreview } from '../components/PreviewBox';
import { Select } from '../components/Select';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import { AdminFrame, screenMeta } from './frame';
import {
  AuditNote,
  LoadError,
  NotInRole,
  RoleBanner,
  useToasts,
  useView,
  type View,
} from './list-kit';
import { atWidth, ConfirmDialog } from './screen-kit';

const icons: Record<string, LucideIcon> = {
  Chart: ChartLine,
  Bug,
  Activity,
  Book: BookOpen,
  Branch: GitBranch,
  Board: Kanban,
  Server,
  Bell,
  Database,
  Shield: ShieldCheck,
  Help: LifeBuoy,
  Messages: MessageSquare,
  Calendar,
  Document: FileText,
  Gauge,
  Link: Link2,
  Cloud,
  Terminal: SquareTerminal,
};

const roleNames = ['Administrator', 'Ops', 'Support', 'Product', 'Privacy', 'Read only'];

interface LinkItem {
  id: string;
  name: string;
  url: string;
  icon: string;
  group: string;
  roles: string[];
}

const link = (
  id: string,
  name: string,
  url: string,
  icon: string,
  group: string,
  roles = ['Administrator', 'Support'],
): LinkItem => ({ id, name, url, icon, group, roles });

const links: readonly LinkItem[] = [
  link('grafana', 'Grafana', 'https://grafana.area.example', 'Chart', 'Monitoring'),
  link('glitchtip', 'GlitchTip', 'https://glitchtip.area.example', 'Bug', 'Monitoring'),
  link('status', 'Status page', 'https://status.area.example', 'Activity', 'Monitoring'),
  link('docs', 'API documentation', 'https://docs.area.example/api', 'Book', 'Team'),
  link('github', 'GitHub', 'https://github.com/area-app', 'Branch', 'Team'),
  link('kanban', 'Kanban board', 'https://kanban.area.example', 'Board', 'Team', ['Administrator']),
];

function LinkDialog({
  initial,
  isNew,
  onClose,
  onSave,
}: {
  initial: LinkItem;
  isNew: boolean;
  onClose: () => void;
  onSave: (item: LinkItem) => void;
}) {
  const [item, setItem] = useState(initial);
  const change = (next: Partial<LinkItem>) => setItem((all) => ({ ...all, ...next }));
  const error =
    item.url === '' || item.url.startsWith('https://')
      ? undefined
      : 'The address must start with https://. http links are not accepted.';
  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => !isOpen && onClose()}
      title={isNew ? 'Add a link' : `Change ${initial.name}`}
      size="xl"
      actions={
        <>
          <Button label="Cancel" variant="soft" size="sm" onPress={onClose} />
          <Button
            label={isNew ? 'Add the link' : 'Save the link'}
            size="sm"
            isDisabled={
              item.name.trim() === '' || !item.url.startsWith('https://') || item.roles.length === 0
            }
            onPress={() => onSave(item)}
          />
        </>
      }
    >
      <div className="grid items-start gap-5 sm:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div className="flex flex-col gap-4">
          <TextField
            label="Name"
            value={item.name}
            onChange={(name) => change({ name })}
            hint="Short: it fits on one line of the sidebar."
          />
          <TextField
            label="Address"
            icon={Link2}
            value={item.url}
            onChange={(url) => change({ url })}
            hint="https only."
            {...(error && { error })}
          />
          <IconPicker
            label="Icon"
            value={item.icon}
            onChange={(icon) => change({ icon })}
            choices={Object.entries(icons).map(([id, icon]) => ({ id, label: id, icon }))}
          />
          <Select
            label="Group"
            placeholder="Choose"
            value={item.group}
            onChange={(group) => change({ group })}
            options={['Monitoring', 'Team'].map((id) => ({ id, label: id }))}
          />
          <CheckboxGroup
            label="Roles that see it"
            columns={2}
            value={item.roles}
            onChange={(roles) => change({ roles })}
          >
            {roleNames.map((role) => (
              <Checkbox key={role} value={role} label={role} />
            ))}
          </CheckboxGroup>
        </div>
        <SidebarItemPreview
          label="Preview in the sidebar"
          icon={icons[item.icon] ?? Link2}
          itemLabel={item.name || 'Name of the link'}
          note="Opens in a new tab."
        />
      </div>
      <AuditNote />
    </Dialog>
  );
}

interface LinksProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialDialog?: 'add' | 'refused';
}

function LinksScreen({ initialView = 'ready', viewer = 'admin', initialDialog }: LinksProps) {
  const [items, setItems] = useState<readonly LinkItem[]>(initialView === 'empty' ? [] : links);
  const [edited, setEdited] = useState<LinkItem | undefined>(
    initialDialog &&
      link(
        'new',
        'Grafana',
        initialDialog === 'refused'
          ? 'http://grafana.internal:3000'
          : 'https://grafana.area.example',
        'Chart',
        'Monitoring',
        ['Administrator', 'Ops', 'Support'],
      ),
  );
  const [removed, setRemoved] = useState<LinkItem>();
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();

  if (viewer === 'support')
    return (
      <AdminFrame current="links" viewer="support">
        <RoleBanner role={viewer} />
        <NotInRole section="Links" roles="Administrator" />
      </AdminFrame>
    );

  const order = (ids: string[]) =>
    setItems(ids.flatMap((id) => items.find((item) => item.id === id) ?? []));
  const move = (index: number, step: number) => {
    const ids = items.map((item) => item.id);
    const [moved] = ids.splice(index, 1);
    if (moved) ids.splice(index + step, 0, moved);
    order(ids);
  };
  const add = (
    <Button
      label="Add a link"
      icon={Plus}
      size="sm"
      onPress={() =>
        setEdited(link(`link-${Date.now()}`, '', '', 'Link', 'Monitoring', ['Administrator']))
      }
    />
  );

  return (
    <AdminFrame current="links">
      <PageHeader
        title="Links"
        intro="The buttons at the bottom of the sidebar. They open in a new tab."
        actions={add}
      />
      {view === 'error' ? (
        <LoadError what="The links" reference="adm-l2n6v" onRetry={retry} />
      ) : items.length === 0 && view !== 'loading' ? (
        <EmptyState
          size="compact"
          icon={Link2}
          title="No link"
          body="Add the tools the team opens every day: Grafana, GlitchTip, the API documentation, the GitHub repository, the Kanban board."
          action={add}
        />
      ) : (
        <>
          <DataTable
            label="Links"
            isLoading={view === 'loading'}
            loadingLabel="Loading the links"
            emptyLabel="No link."
            reorder={{ onReorder: order, handleLabel: 'Move', columnLabel: 'Order' }}
            columns={[
              { key: 'name', label: 'Link' },
              { key: 'url', label: 'Address', isHiddenOnMedium: true },
              { key: 'group', label: 'Group', isHiddenOnSmall: true },
              { key: 'roles', label: 'Seen by', isHiddenOnMedium: true },
              { key: 'actions', label: 'Actions', align: 'end' },
            ]}
            rows={
              view === 'loading'
                ? []
                : items.map((item, index) => ({
                    id: item.id,
                    cells: {
                      name: (
                        <span className="inline-flex items-center gap-2">
                          <Icon icon={icons[item.icon] ?? Link2} size="sm" />
                          {item.name}
                        </span>
                      ),
                      url: <Code>{item.url}</Code>,
                      group: item.group,
                      roles: item.roles.join(', '),
                      actions: (
                        <span className="inline-grid grid-cols-2 justify-end sm:flex">
                          <ToolButton
                            icon={ArrowUp}
                            aria-label={`Move ${item.name} up`}
                            isDisabled={index === 0}
                            onPress={() => move(index, -1)}
                          />
                          <ToolButton
                            icon={ArrowDown}
                            aria-label={`Move ${item.name} down`}
                            isDisabled={index === items.length - 1}
                            onPress={() => move(index, 1)}
                          />
                          <ToolButton
                            icon={Pencil}
                            aria-label={`Change ${item.name}`}
                            onPress={() => setEdited(item)}
                          />
                          <ToolButton
                            icon={Trash2}
                            aria-label={`Remove ${item.name}`}
                            onPress={() => setRemoved(item)}
                          />
                        </span>
                      ),
                    },
                  }))
            }
          />
          <Text variant="caption" tone="muted">
            Drag a row to move it, or use Up and Down. The order is that of the sidebar.
          </Text>
        </>
      )}
      {edited && (
        <LinkDialog
          initial={edited}
          isNew={!items.some((item) => item.id === edited.id)}
          onClose={() => setEdited(undefined)}
          onSave={(saved) => {
            setItems((all) =>
              all.some((item) => item.id === saved.id)
                ? all.map((item) => (item.id === saved.id ? saved : item))
                : [...all, saved],
            );
            setEdited(undefined);
            say(`${saved.name} saved`);
          }}
        />
      )}
      {removed && (
        <ConfirmDialog
          title={`Remove ${removed.name}?`}
          icon={Trash2}
          isDanger
          reason="none"
          confirmLabel="Remove"
          facts={[{ icon: Trash2, text: 'The button leaves the sidebar of everyone who saw it.' }]}
          onClose={() => setRemoved(undefined)}
          onConfirm={() => {
            setItems((all) => all.filter((item) => item.id !== removed.id));
            setRemoved(undefined);
            say(`${removed.name} removed`);
          }}
        />
      )}
      {region}
    </AdminFrame>
  );
}

const meta = { title: 'Back-office/Screens/Links', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <LinksScreen /> };
export const AddALink: Story = { render: () => <LinksScreen initialDialog="add" /> };
export const RefusedAddress: Story = { render: () => <LinksScreen initialDialog="refused" /> };
export const Loading: Story = { render: () => <LinksScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <LinksScreen initialView="error" /> };
export const Empty: Story = { render: () => <LinksScreen initialView="empty" /> };
export const Support: Story = { render: () => <LinksScreen viewer="support" /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <LinksScreen /> };
