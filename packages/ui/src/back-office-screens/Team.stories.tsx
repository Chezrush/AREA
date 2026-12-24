import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Bell,
  KeyRound,
  LogOut,
  Plus,
  ShieldAlert,
  ShieldCheck,
  ShieldPlus,
  Stamp,
  UserPlus,
  Users,
} from 'lucide-react';
import { useState } from 'react';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { Checkbox } from '../components/Checkbox';
import { CheckboxGroup } from '../components/CheckboxGroup';
import { DataTable, type Sort } from '../components/DataTable';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { Identity } from '../components/Identity';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { PermissionMatrix } from '../components/PermissionMatrix';
import { Select } from '../components/Select';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import { AdminFrame, screenMeta } from './frame';
import {
  LoadError,
  NotInRole,
  RoleBanner,
  sorted,
  useToasts,
  useView,
  type View,
} from './list-kit';
import { atWidth, ConfirmDialog } from './screen-kit';

interface Member {
  id: string;
  name: string;
  email: string;
  role: string;
  seen: string;
  order: number;
  sessions: number;
  hasSecondStep: boolean;
  isPending?: boolean;
}

const members: readonly Member[] = (
  [
    ['camille', 'Camille Roux', 'Administrator', 'now', 2, true],
    ['nadia', 'Nadia Benali', 'Support', '20 min ago', 1, true],
    ['hugo', 'Hugo Petit', 'Ops', '2 h ago', 2, true],
    ['sofia', 'Sofia Alves', 'Privacy', '25 min ago', 1, true],
    ['yanis', 'Yanis Kaci', 'Product', 'yesterday', 1, true],
    ['antoine', 'Antoine Faure', 'Read only', '12 d ago', 0, false],
  ] as const
).map(([id, name, role, seen, sessions, hasSecondStep], order) => ({
  id,
  name,
  email: `${name.toLowerCase().replace(' ', '.')}@area.example`,
  role,
  seen,
  order,
  sessions,
  hasSecondStep,
}));

const roleNames = ['Read only', 'Support', 'Ops', 'Privacy', 'Product', 'Administrator'];

const permissions = [
  {
    label: 'Pilot',
    rows: [
      ['See the overview and incidents', 'Read only,Support,Ops,Privacy,Product'],
      ['Declare an incident, maintenance mode', 'Ops'],
      ['Approve a request', ''],
    ],
  },
  {
    label: 'Clients',
    rows: [
      ['See users, AREAs, runs', 'Read only,Support,Privacy'],
      ['Access the web account, read only', 'Support'],
      ['Access the web account with changes, two-person approval', ''],
      ['Disable, close sessions, pause, run again', 'Support'],
      ['Delete an account, export its data', 'Privacy'],
    ],
  },
  {
    label: 'Product',
    rows: [
      ['Services: interval and quotas', 'Ops'],
      ['Feature flags, beta, store', 'Product'],
      ['Notifications', 'Product'],
    ],
  },
  {
    label: 'Compliance',
    rows: [
      ['GDPR requests, register', 'Privacy'],
      ['Read the audit log', 'Read only,Ops,Privacy'],
    ],
  },
  {
    label: 'Platform',
    rows: [
      ['Infrastructure, configuration', 'Read only,Ops'],
      ['Team and roles, links', ''],
    ],
  },
] as const;

const initials = (name: string) =>
  name
    .split(' ')
    .map((word) => word[0])
    .join('')
    .slice(0, 2)
    .toUpperCase();

/** The buttons of a member: their icons alone on a phone, where the words do not fit. */
function MemberActions({
  member,
  onChange,
  onClose,
}: {
  member: Member;
  onChange: () => void;
  onClose: () => void;
}) {
  return (
    <>
      <span className="flex flex-wrap justify-end max-sm:hidden">
        <ToolButton icon={ShieldCheck} label="Change role" onPress={onChange} />
        {member.sessions > 0 && (
          <ToolButton icon={LogOut} label="Close sessions" onPress={onClose} />
        )}
      </span>
      <span className="flex justify-end sm:hidden">
        <ToolButton
          icon={ShieldCheck}
          aria-label={`Change the role of ${member.name}`}
          onPress={onChange}
        />
        {member.sessions > 0 && (
          <ToolButton
            icon={LogOut}
            aria-label={`Close the sessions of ${member.name}`}
            onPress={onClose}
          />
        )}
      </span>
    </>
  );
}

interface TeamProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialTab?: 'members' | 'roles';
  initialDialog?: 'role' | 'new-role';
}

function TeamScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialTab = 'members',
  initialDialog,
}: TeamProps) {
  const [team, setTeam] = useState<readonly Member[]>(
    initialView === 'empty' ? members.slice(0, 1) : members,
  );
  const [tab, setTab] = useState<string>(initialTab);
  const [custom, setCustom] = useState<readonly { name: string; permissions: readonly string[] }[]>(
    [],
  );
  const [changing, setChanging] = useState<Member | undefined>(
    initialDialog === 'role' ? members[5] : undefined,
  );
  const [nextRole, setNextRole] = useState('Support');
  const [closing, setClosing] = useState<Member>();
  const [isInviting, setInviting] = useState(false);
  const [email, setEmail] = useState('');
  const [isCreating, setCreating] = useState(initialDialog === 'new-role');
  const [name, setName] = useState(initialDialog === 'new-role' ? 'Beta and support' : '');
  const [description, setDescription] = useState('');
  const [granted, setGranted] = useState<string[]>(
    initialDialog === 'new-role'
      ? ['See the overview and incidents', 'See users, AREAs, runs', 'Feature flags, beta, store']
      : [],
  );
  const [sort, setSort] = useState<Sort>({ key: 'name', direction: 'ascending' });
  const [isReminded, setReminded] = useState(false);
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();

  if (viewer === 'support')
    return (
      <AdminFrame current="team" viewer="support">
        <RoleBanner role={viewer} />
        <NotInRole section="Team and roles" roles="Administrator" />
      </AdminFrame>
    );

  const roles = [...roleNames, ...custom.map((item) => item.name)];
  const late = team.find((member) => !member.hasSecondStep);
  const invite = (
    <Button label="Invite a member" icon={UserPlus} size="sm" onPress={() => setInviting(true)} />
  );

  const list =
    view === 'error' ? (
      <LoadError what="The team" reference="adm-t5r8w" onRetry={retry} />
    ) : (
      <div className="flex flex-col gap-4">
        {late && view !== 'loading' && (
          <Notice
            kind="warning"
            title={`${late.name} has not turned on their second step`}
            body="They will have to do it at their next sign-in: the back-office does not open without it."
            action={
              <Button
                label={isReminded ? 'Reminder sent' : 'Remind them'}
                icon={Bell}
                variant="soft"
                size="sm"
                isDisabled={isReminded}
                onPress={() => {
                  setReminded(true);
                  say(`Reminder sent to ${late.name}`);
                }}
              />
            }
          />
        )}
        <DataTable
          label="Members"
          isLoading={view === 'loading'}
          loadingLabel="Loading the team"
          emptyLabel="No member."
          sort={sort}
          onSortChange={setSort}
          columns={[
            { key: 'name', label: 'Member', isSortable: true },
            { key: 'role', label: 'Role', isSortable: true, isHiddenOnSmall: true },
            { key: 'seen', label: 'Last sign-in', isSortable: true, isHiddenOnMedium: true },
            {
              key: 'sessions',
              label: 'Active sessions',
              isSortable: true,
              align: 'end',
              isHiddenOnMedium: true,
            },
            { key: 'step', label: 'Second step', isSortable: true, isHiddenOnSmall: true },
            { key: 'actions', label: 'Actions' },
          ]}
          rows={
            view === 'loading'
              ? []
              : sorted(team, sort, (member, key) =>
                  key === 'name' || key === 'seen'
                    ? member.order
                    : key === 'step'
                      ? String(member.hasSecondStep)
                      : member[key as 'role' | 'sessions'],
                ).map((member) => ({
                  id: member.id,
                  cells: {
                    name: (
                      <Identity
                        leading={<Avatar initials={initials(member.name)} />}
                        name={member.name}
                        detail={member.email}
                      />
                    ),
                    role: member.isPending ? (
                      <StatusBadge kind="warn" icon={Stamp} label={`${member.role} → waiting`} />
                    ) : (
                      member.role
                    ),
                    seen: member.seen,
                    sessions: member.sessions,
                    step: member.hasSecondStep ? (
                      <StatusBadge kind="ok" icon={ShieldCheck} label="On" />
                    ) : (
                      <StatusBadge kind="warn" icon={ShieldAlert} label="Off" />
                    ),
                    actions: team.length > 1 && (
                      <MemberActions
                        member={member}
                        onChange={() => {
                          setNextRole('Support');
                          setChanging(member);
                        }}
                        onClose={() => setClosing(member)}
                      />
                    ),
                  },
                }))
          }
        />
        {view !== 'loading' && team.length === 1 && (
          <EmptyState
            size="compact"
            icon={Users}
            title="You are alone in the team"
            body="Invite at least one other administrator: without them, nobody can approve the serious actions."
            action={invite}
          />
        )}
      </div>
    );

  return (
    <AdminFrame current="team">
      <PageHeader
        title="Team and roles"
        intro={
          tab === 'members'
            ? 'Who has access to the back-office, with which role. Changing a role goes through a two-person approval.'
            : 'What each role sees and does. A section that does not concern it is hidden from its sidebar.'
        }
        actions={
          tab === 'members' ? (
            invite
          ) : (
            <Button label="Create a role" icon={Plus} size="sm" onPress={() => setCreating(true)} />
          )
        }
      />
      <Tabs
        label="Team"
        selected={tab}
        onChange={setTab}
        items={[
          { id: 'members', label: 'Members', count: team.length, content: list },
          {
            id: 'roles',
            label: 'Roles and permissions',
            count: roles.length,
            content: (
              <PermissionMatrix
                label="Permissions of each role"
                permissionLabel="Permission"
                yesLabel="Yes"
                noLabel="No"
                roles={roles.map((id) => ({ id, label: id }))}
                groups={permissions.map((group) => ({
                  label: group.label,
                  permissions: group.rows.map(([label, holders]) => ({
                    id: label,
                    label,
                    roles: [
                      ...holders.split(','),
                      'Administrator',
                      ...custom
                        .filter((item) => item.permissions.includes(label))
                        .map((item) => item.name),
                    ],
                  })),
                }))}
              />
            ),
          },
        ]}
      />
      {changing && (
        <ConfirmDialog
          title={`Change the role of ${changing.name}?`}
          icon={ShieldCheck}
          isTwoPerson
          confirmLabel="Propose the change"
          reasonDefault="Support reinforcement over the holidays"
          onClose={() => setChanging(undefined)}
          onConfirm={() => {
            setTeam((all) =>
              all.map((member) =>
                member.id === changing.id ? { ...member, isPending: true } : member,
              ),
            );
            setChanging(undefined);
            say('Change proposed, waiting for another administrator');
          }}
          facts={[
            { icon: ShieldCheck, text: `${changing.role} → ${nextRole}.` },
            {
              icon: KeyRound,
              text: 'They will have to turn on their second step before their next sign-in.',
            },
          ]}
        >
          <Select
            label="New role"
            placeholder="Choose"
            value={nextRole}
            onChange={setNextRole}
            options={roles.filter((id) => id !== changing.role).map((id) => ({ id, label: id }))}
          />
        </ConfirmDialog>
      )}
      {closing && (
        <ConfirmDialog
          title={`Close the sessions of ${closing.name}?`}
          icon={LogOut}
          confirmLabel="Close the sessions"
          onClose={() => setClosing(undefined)}
          onConfirm={() => {
            setTeam((all) =>
              all.map((member) => (member.id === closing.id ? { ...member, sessions: 0 } : member)),
            );
            setClosing(undefined);
            say('Sessions closed');
          }}
          facts={[
            {
              icon: LogOut,
              text: `${closing.sessions} session(s) end now. They will have to sign in again.`,
            },
          ]}
        />
      )}
      <Dialog
        isOpen={isInviting}
        onOpenChange={setInviting}
        title="Invite a member"
        icon={UserPlus}
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setInviting(false)} />
            <Button
              label="Send the invitation"
              size="sm"
              isDisabled={!email.includes('@')}
              onPress={() => {
                setTeam((all) => [
                  ...all,
                  {
                    id: `new-${all.length}`,
                    name: email.split('@')[0] ?? email,
                    email,
                    role: nextRole,
                    seen: 'invited',
                    order: all.length,
                    sessions: 0,
                    hasSecondStep: false,
                  },
                ]);
                setEmail('');
                setInviting(false);
                say('Invitation sent');
              }}
            />
          </>
        }
      >
        <TextField label="E-mail" type="email" value={email} onChange={setEmail} />
        <Select
          label="Role"
          placeholder="Choose"
          value={nextRole}
          onChange={setNextRole}
          options={roles.map((id) => ({ id, label: id }))}
        />
      </Dialog>
      <Dialog
        isOpen={isCreating}
        onOpenChange={setCreating}
        title="Create a role"
        icon={ShieldPlus}
        size="lg"
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setCreating(false)} />
            <Button
              label="Create the role"
              size="sm"
              isDisabled={name.trim() === '' || granted.length === 0 || roles.includes(name.trim())}
              onPress={() => {
                setCustom((all) => [...all, { name: name.trim(), permissions: granted }]);
                setName('');
                setGranted([]);
                setCreating(false);
                setTab('roles');
                say('Role created');
              }}
            />
          </>
        }
      >
        <TextField label="Name of the role" value={name} onChange={setName} />
        <TextField label="Description" value={description} onChange={setDescription} />
        <div className="grid gap-5 sm:grid-cols-2">
          {permissions.map((group) => (
            <CheckboxGroup
              key={group.label}
              label={group.label}
              value={granted}
              onChange={(next) => {
                // Each group only speaks of its own permissions.
                const own: readonly string[] = group.rows.map(([label]) => label);
                setGranted((all) => [
                  ...all.filter((item) => !own.includes(item)),
                  ...next.filter((item) => own.includes(item)),
                ]);
              }}
            >
              {group.rows.map(([label]) => (
                <Checkbox key={label} value={label} label={label} />
              ))}
            </CheckboxGroup>
          ))}
        </div>
      </Dialog>
      {region}
    </AdminFrame>
  );
}

const meta = { title: 'Back-office/Screens/Team', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <TeamScreen /> };
export const RoleMatrix: Story = { render: () => <TeamScreen initialTab="roles" /> };
export const ChangeRole: Story = { render: () => <TeamScreen initialDialog="role" /> };
export const NewRole: Story = {
  render: () => <TeamScreen initialTab="roles" initialDialog="new-role" />,
};
export const Loading: Story = { render: () => <TeamScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <TeamScreen initialView="error" /> };
export const Empty: Story = { render: () => <TeamScreen initialView="empty" /> };
export const Support: Story = { render: () => <TeamScreen viewer="support" /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <TeamScreen /> };
