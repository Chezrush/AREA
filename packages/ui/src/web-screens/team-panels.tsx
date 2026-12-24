import {
  AtSign,
  Check,
  CircleCheck,
  CirclePause,
  Clock,
  Crown,
  Info,
  Lock,
  LogOut,
  Mail,
  Plug,
  RefreshCw,
  Send,
  ShieldCheck,
  SlidersHorizontal,
  Trash2,
  Unplug,
  UserMinus,
  Users,
  WifiOff,
  X,
} from 'lucide-react';
import { type ReactNode, useSyncExternalStore } from 'react';
import { Button as AriaButton } from 'react-aria-components';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { ColorSwatchGroup } from '../components/ColorSwatchGroup';
import { DataTable } from '../components/DataTable';
import { DividedList, DividedRow, type DividedRowProps } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { FeatureCard } from '../components/FeatureCard';
import { FlowChain } from '../components/FlowChain';
import { Heading } from '../components/Heading';
import { Icon } from '../components/Icon';
import { Identity } from '../components/Identity';
import { List, ListRow } from '../components/ListRow';
import { Menu } from '../components/Menu';
import { Notice } from '../components/Notice';
import { Panel } from '../components/Panel';
import { PermissionMatrix } from '../components/PermissionMatrix';
import { SearchField } from '../components/SearchField';
import { SegmentedControl } from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import type { Tone } from '../components/tones';
import { type WebLang, webHref } from './frame';
import {
  type Access,
  type AreaState,
  members as allMembers,
  type Connection,
  chainOf,
  type Invitation,
  initialsOf,
  type Member,
  me,
  type Role,
  serviceMarks,
  type TeamArea,
} from './team-data';
import { roleIcons, swatchesOf } from './team-dialogs';
import type { TeamWords } from './team-words';

const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();

/** On a phone, what stands beside a line goes under it. */
function useIsPhone() {
  const query = '(max-width: 639px)';
  return useSyncExternalStore(
    (onChange) => {
      const media = window.matchMedia?.(query);
      media?.addEventListener('change', onChange);
      return () => media?.removeEventListener('change', onChange);
    },
    () => window.matchMedia?.(query).matches ?? false,
    () => false,
  );
}

/** A DividedRow whose side goes under the text on a phone. */
function Line({ trailing, ...row }: DividedRowProps) {
  return useIsPhone() ? (
    <DividedRow {...row}>{trailing}</DividedRow>
  ) : (
    <DividedRow {...row} trailing={trailing} />
  );
}

const note = (icon: typeof Info, text: string) => (
  <p className="flex items-start gap-2 type-label text-ink-2">
    <Icon icon={icon} size="sm" />
    {text}
  </p>
);

export function AreasPanel({
  t,
  lang,
  areas,
  people,
  query,
  onQuery,
  by,
  onBy,
  isBroken,
  onSeeConnections,
}: {
  t: TeamWords;
  lang: WebLang;
  areas: readonly TeamArea[];
  people: readonly Member[];
  query: string;
  onQuery: (query: string) => void;
  by: string;
  onBy: (by: string) => void;
  isBroken: boolean;
  onSeeConnections: () => void;
}) {
  const isPhone = useIsPhone();
  const nameOf = (id: string) =>
    people.find((p) => p.id === id)?.name ?? allMembers.find((p) => p.id === id)?.name ?? '';
  const stateOf = (area: TeamArea): AreaState =>
    area.state === 'broken' && !isBroken ? 'on' : area.state;
  const shown = areas.filter(
    (area) =>
      (by === 'all' || area.by === me) &&
      plain(
        [area.name[lang], nameOf(area.by), ...area.services.map((s) => serviceMarks[s].name)].join(
          ' ',
        ),
      ).includes(plain(query.trim())),
  );
  return (
    <>
      {isBroken && (
        <Notice
          kind="warning"
          icon={Unplug}
          title={t.reconnectTitle}
          body={t.reconnectBody}
          action={
            <Button
              variant="soft"
              size="sm"
              icon={Plug}
              label={t.seeConnections}
              onPress={onSeeConnections}
            />
          }
        />
      )}
      <div className="flex flex-wrap items-end gap-4">
        <div className="min-w-0 flex-[1_1_300px]">
          <SearchField
            label={t.search}
            isLabelVisible
            placeholder={t.searchPlaceholder}
            clearLabel={t.clear}
            value={query}
            onChange={onQuery}
          />
        </div>
        <SegmentedControl
          label={t.createdBy}
          isLabelVisible
          options={[
            { id: 'all', label: t.everyone, count: areas.length },
            { id: 'me', label: t.mine, count: areas.filter((a) => a.by === me).length },
          ]}
          selected={[by]}
          onChange={([next]) => next && onBy(next)}
        />
      </div>
      {shown.length === 0 ? (
        <EmptyState
          size="compact"
          title={t.noResult}
          body={t.noResultBody}
          action={
            <Button
              variant="soft"
              size="sm"
              label={t.reset}
              onPress={() => {
                onQuery('');
                onBy('all');
              }}
            />
          }
        />
      ) : (
        <List label={t.list}>
          {shown.map((area) => {
            const state = stateOf(area);
            const names = area.services.map((s) => serviceMarks[s].name).join(' → ');
            const status =
              state === 'on' ? (
                <StatusBadge kind="ok" icon={CircleCheck} label={t.on} />
              ) : state === 'paused' ? (
                <StatusBadge kind="neutral" icon={CirclePause} label={t.paused} />
              ) : (
                <StatusBadge kind="bad" icon={Unplug} label={t.broken} />
              );
            const by = t.by(nameOf(area.by), area.edited[lang]);
            return (
              <ListRow
                key={area.id}
                href={webHref('builder')}
                title={area.name[lang]}
                subtitle={
                  isPhone ? (
                    <span className="flex flex-col items-start gap-1">
                      {by}
                      {status}
                    </span>
                  ) : (
                    by
                  )
                }
                {...(!isPhone && {
                  trailing: (
                    <span className="flex items-center gap-4 lg:w-[490px]">
                      <span className="flex flex-1 items-center max-lg:hidden">
                        <FlowChain steps={chainOf(area.services)} summary={names} size="sm" />
                      </span>
                      <span className="flex w-[150px]">{status}</span>
                    </span>
                  ),
                })}
              />
            );
          })}
        </List>
      )}
    </>
  );
}

export function MembersPanel({
  t,
  lang,
  people,
  pending,
  myRole,
  onRole,
  onRemove,
  onResend,
  onCancel,
}: {
  t: TeamWords;
  lang: WebLang;
  people: readonly Member[];
  pending: readonly Invitation[];
  myRole: Role;
  onRole: (id: string, role: Role) => void;
  onRemove: (member: Member) => void;
  onResend: (email: string) => void;
  onCancel: (email: string) => void;
}) {
  const manages = myRole === 'owner' || myRole === 'admin';
  const isPhone = useIsPhone();
  return (
    <>
      <DataTable
        label={t.members}
        emptyLabel={t.members}
        columns={[
          { key: 'member', label: t.member },
          ...(isPhone
            ? []
            : [
                { key: 'role', label: t.role },
                { key: 'last', label: t.lastSeen },
                ...(manages ? [{ key: 'actions', label: t.actions, align: 'end' as const }] : []),
              ]),
        ]}
        rows={people.map((person) => {
          const isMe = person.id === me;
          const fixed = isMe || person.role === 'owner' || !manages;
          const who = (
            <Identity
              key="who"
              leading={<Avatar initials={initialsOf(person.name)} color={person.color} />}
              name={isMe ? `${person.name} · ${t.you}` : person.name}
              detail={person.email}
            />
          );
          const role = fixed ? (
            <StatusBadge
              key="role"
              kind="neutral"
              icon={roleIcons[isMe ? myRole : person.role]}
              label={t.roles[isMe ? myRole : person.role]}
            />
          ) : (
            <div key="role" className="w-[190px]">
              <Select
                label={t.roleOf(person.name)}
                isLabelVisible={false}
                placeholder={t.role}
                value={person.role}
                onChange={(value) => onRole(person.id, value as Role)}
                options={(['admin', 'member', 'reader'] as const).map((id) => ({
                  id,
                  label: t.roles[id],
                }))}
              />
            </div>
          );
          const remove = fixed ? null : (
            <ToolButton
              key="remove"
              icon={UserMinus}
              label={t.remove}
              context={t.fromTeam(person.name)}
              onPress={() => onRemove(person)}
            />
          );
          return {
            id: person.id,
            textValue: person.name,
            cells: {
              member: isPhone ? (
                <span className="flex flex-col items-start gap-2">
                  {who}
                  <span className="type-caption text-ink-2">{person.last[lang]}</span>
                  {role}
                  {remove}
                </span>
              ) : (
                who
              ),
              role,
              last: <span className="text-ink-2">{person.last[lang]}</span>,
              actions: remove,
            },
          };
        })}
      />
      {note(Info, t.rule)}
      <Panel title={t.pending(pending.length)}>
        {pending.length === 0 && <Text tone="muted">{t.noPending}</Text>}
        <DividedList label={t.pending(pending.length)}>
          {pending.map((invitation) => (
            <Line
              key={invitation.email}
              leading={<ServiceDrop mark="" icon={Mail} size="sm" />}
              title={invitation.email}
              subtitle={t.invitedBy(t.roles[invitation.role], invitation.by, invitation.age[lang])}
              trailing={
                <span className="flex flex-wrap items-center gap-1 sm:justify-end sm:gap-3">
                  {invitation.isExpired ? (
                    <StatusBadge kind="bad" icon={Clock} label={t.expired} />
                  ) : (
                    <StatusBadge kind="neutral" icon={Clock} label={t.expiresIn(invitation.days)} />
                  )}
                  {manages && (
                    <>
                      <ToolButton
                        icon={Send}
                        label={t.resend}
                        context={t.toEmail(invitation.email)}
                        onPress={() => onResend(invitation.email)}
                      />
                      <ToolButton
                        icon={X}
                        label={t.cancel}
                        context={t.toEmail(invitation.email)}
                        onPress={() => onCancel(invitation.email)}
                      />
                    </>
                  )}
                </span>
              }
            />
          ))}
        </DividedList>
        <Text tone="muted" variant="label">
          {t.validity}
        </Text>
      </Panel>
    </>
  );
}

const grants: readonly (readonly Role[])[] = [
  ['owner', 'admin', 'member', 'reader'],
  ['owner', 'admin', 'member'],
  ['owner', 'admin', 'member'],
  ['owner', 'admin'],
  ['owner', 'admin', 'member'],
  ['owner', 'admin'],
  ['owner', 'admin'],
  ['owner', 'admin'],
  ['owner', 'admin'],
  ['owner'],
];
const roleTones: Record<Role, Tone> = {
  owner: 'mandarine',
  admin: 'curacao',
  member: 'pistache',
  reader: 'litchi',
};
const roles: readonly Role[] = ['owner', 'admin', 'member', 'reader'];

export function RolesPanel({ t }: { t: TeamWords }) {
  return (
    <>
      <div className="grid max-w-[610px] gap-[14px] sm:grid-cols-2">
        {roles.map((role) => (
          <FeatureCard
            key={role}
            icon={roleIcons[role]}
            tone={roleTones[role]}
            title={t.roles[role]}
          >
            <p className="type-label text-ink-2">{t.about[role]}</p>
          </FeatureCard>
        ))}
      </div>
      <div className="max-w-[720px]">
        <PermissionMatrix
          variant="app"
          label={t.matrix}
          permissionLabel={t.may}
          yesLabel={t.yes}
          noLabel={t.no}
          roles={roles.map((id) => ({ id, label: t.roles[id], icon: roleIcons[id] }))}
          groups={[
            {
              permissions: grants.map((allowed, i) => ({
                id: String(i),
                label: t.permissions[i] ?? '',
                roles: allowed,
              })),
            },
          ]}
        />
      </div>
      {note(Info, t.rolesNote)}
    </>
  );
}

export function ConnectionsPanel({
  t,
  lang,
  items,
  canManage,
  connecting,
  onReconnect,
  onAccess,
  onManage,
}: {
  t: TeamWords;
  lang: WebLang;
  items: readonly Connection[];
  canManage: boolean;
  connecting?: string;
  onReconnect: (id: string) => void;
  onAccess: (id: string, access: Access) => void;
  onManage: (id: string) => void;
}) {
  return (
    <Panel title={t.connectionsTitle(items.length)}>
      {note(Lock, t.tokens)}
      <DividedList label={t.connectionsTitle(items.length)}>
        {items.map((item) => {
          const service = serviceMarks[item.service];
          const title = `${service.name} · ${item.account[lang]}`;
          return (
            <Line
              key={item.id}
              leading={
                <ServiceDrop
                  mark={service.mark}
                  {...('provider' in service && { provider: service.provider })}
                />
              }
              title={title}
              subtitle={
                item.isBroken ? t.silent : t.connectedBy(item.by, item.since[lang], item.uses)
              }
              trailing={
                <span className="flex flex-wrap items-center gap-1 sm:justify-end sm:gap-3">
                  {item.isBroken ? (
                    <>
                      <StatusBadge kind="bad" icon={Unplug} label={t.broken} />
                      {canManage && (
                        <Button
                          size="sm"
                          icon={Plug}
                          label={t.reconnect}
                          isPending={connecting === item.id}
                          pendingLabel={t.loading}
                          onPress={() => onReconnect(item.id)}
                        />
                      )}
                    </>
                  ) : canManage ? (
                    <>
                      <Menu
                        trigger={
                          <AriaButton className="inline-flex min-h-target cursor-pointer items-center gap-[7px] rounded-[12px] px-3 type-label hover:bg-s2">
                            <Icon icon={item.access === 'admins' ? ShieldCheck : Users} size="sm" />
                            {t.access[item.access]}{' '}
                            <span className="sr-only">{t.accessOf(service.name)}</span>
                          </AriaButton>
                        }
                        items={(['members', 'admins'] as const).map((id) => ({
                          id,
                          label: t.access[id],
                          ...(item.access === id && { icon: Check }),
                        }))}
                        onAction={(id) => onAccess(item.id, id as Access)}
                      />
                      <ToolButton
                        icon={SlidersHorizontal}
                        label={t.manage}
                        context={service.name}
                        onPress={() => onManage(item.id)}
                      />
                    </>
                  ) : (
                    <StatusBadge
                      kind="neutral"
                      icon={item.access === 'admins' ? ShieldCheck : Users}
                      label={t.access[item.access]}
                    />
                  )}
                </span>
              }
            />
          );
        })}
      </DividedList>
    </Panel>
  );
}

export interface TeamSettings {
  name: string;
  handle: string;
  color: Tone;
}

function Row({ title, body, action }: { title: string; body: string; action: ReactNode }) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-3 border-t border-line py-3">
      <div className="min-w-0 flex-[1_1_260px]">
        <p className="type-body-strong">{title}</p>
        <p className="type-label text-ink-2">{body}</p>
      </div>
      {action}
    </li>
  );
}

export function SettingsPanel({
  t,
  draft,
  onDraft,
  errors,
  onSave,
  myRole,
  areas,
  proposal,
  onWithdraw,
  onLeave,
  onTransfer,
  onDelete,
}: {
  t: TeamWords;
  draft: TeamSettings;
  onDraft: (draft: TeamSettings) => void;
  errors: { name?: string; handle?: string };
  onSave: () => void;
  myRole: Role;
  areas: number;
  proposal?: string;
  onWithdraw: () => void;
  onLeave: () => void;
  onTransfer: () => void;
  onDelete: () => void;
}) {
  const canEdit = myRole === 'owner' || myRole === 'admin';
  const isOwner = myRole === 'owner';
  return (
    <>
      {proposal !== undefined && (
        <Notice
          title={t.proposed(proposal)}
          body={t.proposedBody}
          action={<Button variant="soft" size="sm" label={t.withdraw} onPress={onWithdraw} />}
        />
      )}
      <Panel title={t.theTeam} size="poster">
        <div className="grid items-start gap-4 md:grid-cols-2">
          <TextField
            label={t.teamName}
            value={draft.name}
            isReadOnly={!canEdit}
            onChange={(name) => onDraft({ ...draft, name })}
            {...(errors.name !== undefined && { error: errors.name })}
          />
          <TextField
            label={t.address}
            icon={AtSign}
            value={draft.handle}
            isReadOnly={!canEdit}
            onChange={(handle) => onDraft({ ...draft, handle })}
            hint={t.publicOnly(draft.handle)}
            {...(errors.handle !== undefined && { error: errors.handle })}
          />
        </div>
        {canEdit && (
          <>
            <ColorSwatchGroup
              label={t.color}
              swatches={swatchesOf(t)}
              value={draft.color}
              onChange={(color) => onDraft({ ...draft, color })}
            />
            <div>
              <Button size="sm" icon={Check} label={t.save} onPress={onSave} />
            </div>
          </>
        )}
      </Panel>
      <Card variant="alert">
        <div className="flex flex-col gap-3 px-2">
          <Heading level={2} size="card">
            {t.danger}
          </Heading>
          <ul aria-label={t.danger} className="flex flex-col">
            <Row
              title={t.leave}
              body={isOwner ? t.leaveOwner : t.leaveMember}
              action={
                <Button
                  variant="soft"
                  size="sm"
                  icon={LogOut}
                  label={t.quit}
                  isDisabled={isOwner}
                  onPress={onLeave}
                />
              }
            />
            {isOwner ? (
              <>
                <Row
                  title={t.transferTitle}
                  body={t.transferBody}
                  action={
                    <Button
                      variant="soft"
                      size="sm"
                      icon={Crown}
                      label={t.transfer}
                      onPress={onTransfer}
                    />
                  }
                />
                <Row
                  title={t.deleteTeam}
                  body={t.deleteBody(areas)}
                  action={
                    <Button
                      variant="danger"
                      size="sm"
                      icon={Trash2}
                      label={t.deleteTeam}
                      onPress={onDelete}
                    />
                  }
                />
              </>
            ) : (
              <li className="border-t border-line py-3 type-label text-ink-2">{t.ownerOnly}</li>
            )}
          </ul>
        </div>
      </Card>
    </>
  );
}

export const offlineNotice = (t: TeamWords, onRetry: () => void) => (
  <Notice
    kind="warning"
    icon={WifiOff}
    title={t.offlineTitle}
    body={t.offlineBody}
    action={<Button variant="soft" size="sm" icon={RefreshCw} label={t.retry} onPress={onRetry} />}
  />
);
