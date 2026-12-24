import type { Meta, StoryObj } from '@storybook/react-vite';
import { Plus, RefreshCw, UserPlus } from 'lucide-react';
import { useState } from 'react';
import { Avatar, AvatarStack } from '../components/Avatar';
import { Button } from '../components/Button';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { EmptyState } from '../components/EmptyState';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { ServiceDrop } from '../components/ServiceDrop';
import { Skeleton } from '../components/Skeleton';
import { Stale } from '../components/Stale';
import { Tabs } from '../components/Tabs';
import { createToasts, ToastRegion } from '../components/Toast';
import { atWidth, openScreen, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';
import { History } from './History.stories';
import {
  type Connection,
  connections,
  type Invitation,
  initialsOf,
  invitations,
  type Member,
  me,
  members,
  type Role,
  serviceMarks,
  teamAreas,
} from './team-data';
import {
  ConnectDialog,
  CreateTeamDialog,
  DeleteTeamDialog,
  handleError,
  InviteDialog,
  ManageConnectionDialog,
  type NewTeam,
  RemoveMemberDialog,
  TransferDialog,
} from './team-dialogs';
import {
  AreasPanel,
  ConnectionsPanel,
  MembersPanel,
  offlineNotice,
  RolesPanel,
  SettingsPanel,
  type TeamSettings,
} from './team-panels';
import { teamWords } from './team-words';

export type TeamTab = 'areas' | 'members' | 'connections' | 'roles' | 'settings';
export type TeamDialogName = 'invite' | 'create' | 'delete' | 'transfer';

export interface TeamProps {
  lang?: WebLang;
  data?: 'list' | 'empty' | 'loading' | 'error' | 'offline';
  tab?: TeamTab;
  myRole?: Role;
  dialog?: TeamDialogName;
  /** What the invitation dialog starts with. */
  emails?: readonly string[];
  /** What the confirmation field of a dialog starts with. */
  confirm?: string;
  /** A team just created: its name, and nothing in it yet. */
  created?: NewTeam;
  onNavigate?: (href: string) => void;
}

const studio: TeamSettings = { name: 'Studio Léa', handle: 'studio-lea', color: 'curacao' };
const cine: TeamSettings = { name: 'Asso Ciné-club', handle: 'asso-cine-club', color: 'pistache' };

export function Team({
  lang: forced,
  data = 'list',
  tab: initialTab = 'areas',
  myRole = 'owner',
  dialog: initialDialog,
  emails = [],
  confirm = '',
  created,
  onNavigate = (href) => void openScreen(href),
}: TeamProps) {
  const [lang] = useWebLang(forced);
  const t = teamWords[lang];
  const [space, setSpace] = useState<'studio' | 'cine' | 'new'>(created ? 'new' : 'studio');
  const [team, setTeam] = useState<TeamSettings>(created ?? studio);
  const [draft, setDraft] = useState<TeamSettings>(created ?? studio);
  const [errors, setErrors] = useState<{ name?: string; handle?: string }>({});
  const [role, setRole] = useState<Role>(myRole);
  const [tab, setTab] = useState<TeamTab>(initialTab);
  const [view, setView] = useState(data);
  const [dialog, setDialog] = useState<TeamDialogName | 'connect' | undefined>(initialDialog);
  const [people, setPeople] = useState<readonly Member[]>(
    created || data === 'empty' ? members.slice(0, 1) : members,
  );
  const [pending, setPending] = useState<readonly Invitation[]>(
    created || data === 'empty' ? [] : invitations,
  );
  const [links, setLinks] = useState<readonly Connection[]>(
    created || data === 'empty' ? [] : connections,
  );
  const [connecting, setConnecting] = useState<string>();
  const [managed, setManaged] = useState<string>();
  const [removed, setRemoved] = useState<Member>();
  const [proposal, setProposal] = useState<string>();
  const [gone, setGone] = useState<'deleted' | 'left'>();
  const [query, setQuery] = useState('');
  const [by, setBy] = useState('all');
  const [toasts] = useState(createToasts);
  const say = (message: string) => toasts.show({ message, kind: 'success' });

  const areas = view === 'empty' || space === 'new' ? [] : teamAreas;
  const isEmpty = areas.length === 0;
  const isOffline = view === 'offline';
  const manages = role === 'owner' || role === 'admin';
  const isBroken = links.some((item) => item.isBroken);
  const taken = [...people.map((p) => p.email), ...pending.map((p) => p.email)];
  const managedConnection = links.find((item) => item.id === managed);

  /** Puts a team in front: the one picked in the switcher, or the one just created. */
  const show = (next: 'studio' | 'cine' | 'new', settings: TeamSettings, as: Role) => {
    setSpace(next);
    setTeam(settings);
    setDraft(settings);
    setRole(as);
    setTab('areas');
    setGone(undefined);
    setView('list');
    setProposal(undefined);
    const first = next === 'new' ? members.slice(0, 1) : members;
    setPeople(first);
    setPending(next === 'new' ? [] : invitations);
    setLinks(next === 'new' ? [] : connections);
  };
  const navigate = (href: string) => {
    // The switcher asks for a new team this way.
    if (href === `${webHref('team')}/create`) setDialog('create');
    else onNavigate(href);
  };
  const create = (next: NewTeam) => {
    show('new', next, 'owner');
    setDialog(undefined);
    say(t.created(next.name));
  };
  const save = () => {
    const name = draft.name.trim() === '' ? t.needName : undefined;
    const handle = handleError(draft.handle, t);
    setErrors({ ...(name && { name }), ...(handle && { handle }) });
    if (name || handle) return;
    setTeam(draft);
    say(t.saved);
  };
  const reconnect = (id: string) => {
    setConnecting(id);
    window.setTimeout(() => {
      setLinks((all) => all.map((c) => (c.id === id ? { ...c, isBroken: false } : c)));
      setConnecting(undefined);
      say(t.reconnected(serviceMarks[links.find((c) => c.id === id)?.service ?? 'webhook'].name));
    }, 600);
  };

  const createArea = (
    <Button size="sm" icon={Plus} label={t.createArea} href={webHref('builder')} />
  );
  const invite = (variant: 'primary' | 'soft') => (
    <Button
      size="sm"
      variant={variant}
      icon={UserPlus}
      label={t.invite}
      isDisabled={isOffline}
      onPress={() => setDialog('invite')}
    />
  );
  const actions = {
    areas: !manages ? (
      role === 'reader' ? (
        <DisabledWithReason reason={t.readerCannotCreate}>
          {(id) => (
            <Button size="sm" icon={Plus} label={t.createArea} isDisabled aria-describedby={id} />
          )}
        </DisabledWithReason>
      ) : (
        createArea
      )
    ) : (
      <>
        {!isEmpty && createArea}
        {invite('soft')}
      </>
    ),
    members: manages && invite('primary'),
    connections: manages && (
      <Button
        size="sm"
        icon={Plus}
        label={t.connect}
        isDisabled={isOffline}
        onPress={() => setDialog('connect')}
      />
    ),
    roles: manages && (
      <Button size="sm" icon={UserPlus} label={t.changeRole} onPress={() => setTab('members')} />
    ),
    settings: false,
  }[tab];

  const panel = (content: React.ReactNode) => (
    <div className="flex flex-col gap-[36px] pt-4 max-md:gap-5">
      {isOffline &&
        offlineNotice(t, () => {
          toasts.show({ message: t.stillOffline });
        })}
      <Stale isStale={isOffline}>
        {view === 'loading' ? (
          <div aria-busy="true">
            <p role="status" className="sr-only">
              {t.loading}
            </p>
            <Skeleton height="item" rows={5} />
          </div>
        ) : view === 'error' ? (
          <Notice
            kind="danger"
            title={t.errorTitle}
            body={t.errorBody}
            action={
              <Button
                variant="soft"
                size="sm"
                icon={RefreshCw}
                label={t.retry}
                onPress={() => setView('list')}
              />
            }
          />
        ) : (
          content
        )}
      </Stale>
    </div>
  );

  return (
    <WebFrame
      current="areas"
      lang={lang}
      space={space === 'cine' ? 'cine' : 'studio'}
      onNavigate={navigate}
      onSpaceChange={(id) => {
        if (id === 'me') onNavigate(webHref('areas'));
        else if (id === 'studio') show('studio', studio, myRole);
        else show('cine', cine, 'reader');
      }}
    >
      {gone ? (
        <EmptyState
          title={gone === 'deleted' ? t.deletedTitle(team.name) : t.leftTitle(team.name)}
          body={gone === 'deleted' ? t.deletedBody : t.leftBody}
          illustration={null}
          level={1}
          action={
            <>
              {gone === 'deleted' && (
                <Button size="sm" label={t.undoDelete} onPress={() => setGone(undefined)} />
              )}
              <Button variant="soft" size="sm" label={t.goToAreas} href={webHref('areas')} />
            </>
          }
        />
      ) : (
        <>
          <PageHeader
            overline={t.team}
            size="page"
            actionsAlign="center"
            title={team.name}
            leading={
              <Avatar
                initials={initialsOf(team.name)}
                color={team.color as 'curacao'}
                shape="team"
                size="xl"
              />
            }
            meta={
              <>
                <AvatarStack>
                  {people.slice(0, 4).map((p) => (
                    <Avatar key={p.id} initials={initialsOf(p.name)} color={p.color} />
                  ))}
                </AvatarStack>
                <span>{t.meta(people.length, t.roles[role])}</span>
              </>
            }
            {...(actions && { actions })}
          />
          <Tabs
            label={t.sections}
            selected={tab}
            onChange={(id) => setTab(id as TeamTab)}
            items={[
              {
                id: 'areas',
                label: t.areas,
                count: areas.length,
                content: panel(
                  isEmpty ? (
                    <EmptyState
                      title={t.firstTitle}
                      body={t.firstBody}
                      illustration={
                        <div className="flex items-center">
                          <ServiceDrop mark="Gh" provider="github" size="lg" />
                          <span className="-ml-3 flex">
                            <ServiceDrop mark="Di" provider="discord" size="lg" />
                          </span>
                          <span className="-ml-3 flex">
                            <ServiceDrop mark="Tw" provider="twitch" size="lg" />
                          </span>
                        </div>
                      }
                      action={
                        role !== 'reader' && (
                          <>
                            {createArea}
                            {manages && invite('soft')}
                          </>
                        )
                      }
                    />
                  ) : (
                    <AreasPanel
                      t={t}
                      lang={lang}
                      areas={areas}
                      people={people}
                      query={query}
                      onQuery={setQuery}
                      by={by}
                      onBy={setBy}
                      isBroken={isBroken}
                      onSeeConnections={() => setTab('connections')}
                    />
                  ),
                ),
              },
              {
                id: 'members',
                label: t.members,
                count: people.length,
                content: panel(
                  <MembersPanel
                    t={t}
                    lang={lang}
                    people={people}
                    pending={pending}
                    myRole={role}
                    onRole={(id, next) => {
                      setPeople((all) => all.map((p) => (p.id === id ? { ...p, role: next } : p)));
                      const name = people.find((p) => p.id === id)?.name ?? '';
                      say(t.roleChanged(name, t.roles[next]));
                    }}
                    onRemove={setRemoved}
                    onResend={(email) => {
                      setPending((all) =>
                        all.map((p) =>
                          p.email === email ? { ...p, isExpired: false, days: 7 } : p,
                        ),
                      );
                      say(t.resent(email));
                    }}
                    onCancel={(email) => {
                      setPending((all) => all.filter((p) => p.email !== email));
                      say(t.cancelled(email));
                    }}
                  />,
                ),
              },
              {
                id: 'connections',
                label: t.connections,
                count: links.length,
                content: panel(
                  <ConnectionsPanel
                    t={t}
                    lang={lang}
                    items={links}
                    canManage={manages}
                    {...(connecting !== undefined && { connecting })}
                    onReconnect={reconnect}
                    onAccess={(id, access) =>
                      setLinks((all) => all.map((c) => (c.id === id ? { ...c, access } : c)))
                    }
                    onManage={setManaged}
                  />,
                ),
              },
              { id: 'roles', label: t.rolesTab, content: panel(<RolesPanel t={t} />) },
              {
                id: 'settings',
                label: t.settings,
                content: panel(
                  <SettingsPanel
                    t={t}
                    draft={draft}
                    onDraft={(next) => {
                      setDraft(next);
                      setErrors({});
                    }}
                    errors={errors}
                    onSave={save}
                    myRole={role}
                    areas={areas.length}
                    {...(proposal !== undefined && { proposal })}
                    onWithdraw={() => setProposal(undefined)}
                    onLeave={() => setGone('left')}
                    onTransfer={() => setDialog('transfer')}
                    onDelete={() => setDialog('delete')}
                  />,
                ),
              },
            ]}
          />
        </>
      )}
      {dialog === 'invite' && (
        <InviteDialog
          t={t}
          onClose={() => setDialog(undefined)}
          teamName={team.name}
          initial={emails}
          initialWord={initialDialog === 'invite' ? t.defaultWord : ''}
          taken={taken}
          onSend={(sent, as) => {
            setPending((all) => [
              ...sent.map((email) => ({
                email,
                role: as,
                by: members[0]?.name ?? '',
                age: { fr: 'à l’instant', en: 'just now' },
                isExpired: false,
                days: 7,
              })),
              ...all,
            ]);
            setDialog(undefined);
            setTab('members');
            say(t.sent(sent.length));
          }}
        />
      )}
      {dialog === 'create' && (
        <CreateTeamDialog
          t={t}
          onClose={() => setDialog(undefined)}
          initialName=""
          onCreate={create}
        />
      )}
      {dialog === 'delete' && (
        <DeleteTeamDialog
          t={t}
          onClose={() => setDialog(undefined)}
          teamName={team.name}
          areas={areas.length}
          connectionNames={links.map((c) =>
            c.service === 'webhook' ? t.theWebhook : serviceMarks[c.service].name,
          )}
          others={people.filter((p) => p.id !== me).length}
          initialConfirm={confirm}
          onDelete={() => {
            setDialog(undefined);
            setGone('deleted');
          }}
        />
      )}
      {dialog === 'transfer' && (
        <TransferDialog
          t={t}
          onClose={() => setDialog(undefined)}
          teamName={team.name}
          admins={people.filter((p) => p.role === 'admin')}
          initialConfirm={confirm}
          onPropose={(person) => {
            setDialog(undefined);
            setProposal(person.name.split(' ')[0] ?? person.name);
          }}
        />
      )}
      {dialog === 'connect' && (
        <ConnectDialog
          t={t}
          onClose={() => setDialog(undefined)}
          onConnect={(service) => {
            const { name } = serviceMarks[service];
            setLinks((all) => [
              ...all.filter((c) => c.service !== service),
              {
                id: service,
                service,
                account: { fr: t.newAccount, en: t.newAccount },
                by: members[0]?.name ?? '',
                since: { fr: t.today, en: t.today },
                uses: 0,
                access: 'members',
                isBroken: false,
              },
            ]);
            setDialog(undefined);
            setTab('connections');
            say(t.connected(name));
          }}
        />
      )}
      {removed && (
        <RemoveMemberDialog
          t={t}
          onClose={() => setRemoved(undefined)}
          name={removed.name}
          onRemove={() => {
            setPeople((all) => all.filter((p) => p.id !== removed.id));
            say(t.removed(removed.name));
            setRemoved(undefined);
          }}
        />
      )}
      {managedConnection && (
        <ManageConnectionDialog
          t={t}
          onClose={() => setManaged(undefined)}
          connection={managedConnection}
          onAccess={(access) =>
            setLinks((all) => all.map((c) => (c.id === managed ? { ...c, access } : c)))
          }
          onDisconnect={() => {
            setLinks((all) => all.filter((c) => c.id !== managed));
            setManaged(undefined);
            say(t.disconnected(serviceMarks[managedConnection.service].name));
          }}
        />
      )}
      <ToastRegion toasts={toasts} label={t.notifications} closeLabel={t.close} />
    </WebFrame>
  );
}

/** Creating a team from one's own space, over the history. */
function CreateFromSpace({ lang }: { lang?: WebLang }) {
  const [current] = useWebLang(lang);
  const [isOpen, setOpen] = useState(true);
  const [created, setCreated] = useState<NewTeam>();
  const t = teamWords[current];
  if (created) return <Team lang={current} created={created} />;
  return (
    <>
      <History lang={current} />
      {isOpen && (
        <CreateTeamDialog
          t={t}
          onClose={() => setOpen(false)}
          initialName="Studio Léa"
          onCreate={setCreated}
        />
      )}
    </>
  );
}

const meta: Meta<TeamProps> = { title: 'Web/Screens/Team', ...webMeta, excludeStories: ['Team'] };
export default meta;

type Story = StoryObj<TeamProps>;
const render = (props: TeamProps) => () => <Team {...props} />;

export const Default: Story = { render: (args) => <Team {...args} /> };
export const Members: Story = { render: render({ tab: 'members' }) };
export const Connections: Story = { render: render({ tab: 'connections' }) };
export const Roles: Story = { render: render({ tab: 'roles' }) };
export const Settings: Story = { render: render({ tab: 'settings' }) };
export const Invite: Story = { render: render({ tab: 'members', dialog: 'invite' }) };
export const InviteError: Story = {
  render: render({
    tab: 'members',
    dialog: 'invite',
    emails: ['marc@studio-lea.example.com', 'julie.p@example'],
  }),
};
export const Create: Story = { render: () => <CreateFromSpace /> };
export const Delete: Story = {
  render: render({ tab: 'settings', dialog: 'delete', confirm: 'Studio L' }),
};
export const Transfer: Story = {
  render: render({ tab: 'settings', dialog: 'transfer', confirm: 'Studio Léa' }),
};
export const Selector: Story = {
  render: render({}),
  play: ({ canvasElement }) => {
    const switcher = [...canvasElement.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Studio Léa'),
    );
    switcher?.click();
  },
};
export const Reader: Story = { render: render({ myRole: 'reader' }) };
export const Empty: Story = { render: render({ data: 'empty' }) };
export const Loading: Story = { render: render({ data: 'loading' }) };
export const Failed: Story = { render: render({ data: 'error' }) };
export const Offline: Story = { render: render({ data: 'offline' }) };
export const English: Story = { render: render({ lang: 'en' }) };
export const Tablet: Story = { render: render({}), ...atWidth('tablet820') };
export const Phone: Story = { render: render({ tab: 'members' }), ...atWidth('phone390') };
export const Narrow: Story = { render: render({}), ...atWidth('phone320') };
