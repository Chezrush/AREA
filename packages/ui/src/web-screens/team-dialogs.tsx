import {
  AtSign,
  Clock,
  Crown,
  Eye,
  History,
  Layers,
  Mail,
  Plus,
  Send,
  ShieldCheck,
  Trash2,
  Unplug,
  User,
  UserPlus,
  Users,
} from 'lucide-react';
import { useState } from 'react';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { ChoiceCardGroup } from '../components/ChoiceCardGroup';
import { ColorSwatchGroup } from '../components/ColorSwatchGroup';
import { Dialog } from '../components/Dialog';
import { Icon } from '../components/Icon';
import { PointList } from '../components/PointList';
import { Select } from '../components/Select';
import { TagField } from '../components/TagField';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import type { Tone } from '../components/tones';
import {
  type Access,
  type Connection,
  initialsOf,
  type Member,
  type Role,
  type ServiceId,
  serviceMarks,
} from './team-data';
import type { TeamWords } from './team-words';

export const roleIcons = { owner: Crown, admin: ShieldCheck, member: User, reader: Eye };
export const teamTones = ['mandarine', 'curacao', 'litchi', 'pistache', 'grenadine'] as const;

export const handleOf = (name: string) =>
  name
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '');

/** The message of an address of a team, or none. */
export function handleError(handle: string, t: TeamWords): string | undefined {
  if (handle === 'asso-cine-club') return t.takenHandle;
  return /^[a-z0-9]+(-[a-z0-9]+)*$/.test(handle) ? undefined : t.badHandle;
}

export function emailError(
  emails: readonly string[],
  taken: readonly string[],
  t: TeamWords,
): string | undefined {
  for (const email of emails) {
    if (!email.includes('@')) return t.missingAt(email);
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(email)) return t.missingEnd(email);
    if (taken.includes(email.toLowerCase())) return t.already(email);
  }
  return undefined;
}

export const swatchesOf = (t: TeamWords) => teamTones.map((id) => ({ id, label: t.colors[id] }));

interface Base {
  t: TeamWords;
  onClose: () => void;
}

const close = (onClose: () => void) => (open: boolean) => {
  if (!open) onClose();
};

export function InviteDialog({
  t,
  onClose,
  teamName,
  initial,
  initialWord,
  taken,
  onSend,
}: Base & {
  teamName: string;
  initial: readonly string[];
  initialWord: string;
  taken: readonly string[];
  onSend: (emails: string[], role: Role) => void;
}) {
  const [emails, setEmails] = useState<string[]>([...initial]);
  const [role, setRole] = useState<Role>('member');
  const [word, setWord] = useState(initialWord);
  const error = emailError(emails, taken, t);
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      size="lg"
      icon={UserPlus}
      color="curacao"
      title={t.inviteTitle(teamName)}
      actions={
        <>
          <Button variant="soft" size="sm" label={t.cancel} onPress={onClose} />
          <Button
            size="sm"
            icon={Send}
            label={t.send(emails.length)}
            isDisabled={emails.length === 0 || error !== undefined}
            onPress={() => onSend(emails, role)}
          />
        </>
      }
    >
      <TagField
        label={t.emails}
        type="email"
        values={emails}
        onChange={setEmails}
        removeLabel={t.removeEmail}
        placeholder={t.addEmail}
        {...(error !== undefined && { error })}
      />
      <ChoiceCardGroup
        label={t.role}
        value={role}
        onChange={(value) => setRole(value as Role)}
        choices={(['admin', 'member', 'reader'] as const).map((id) => ({
          id,
          title: t.roles[id],
          description: t.about[id],
          icon: roleIcons[id],
        }))}
      />
      <TextField label={t.word} isMultiline value={word} onChange={setWord} />
      <p className="flex items-start gap-2 type-label text-ink-2">
        <Icon icon={Clock} size="sm" />
        {t.linkExpires}
      </p>
    </Dialog>
  );
}

export interface NewTeam {
  name: string;
  handle: string;
  color: Tone;
}

export function CreateTeamDialog({
  t,
  onClose,
  initialName,
  onCreate,
}: Base & { initialName: string; onCreate: (team: NewTeam) => void }) {
  const [name, setName] = useState(initialName);
  const [typed, setTyped] = useState<string>();
  const [color, setColor] = useState<Tone>('curacao');
  const [wasSent, setSent] = useState(false);
  const handle = typed ?? handleOf(name);
  const nameError = wasSent && name.trim() === '' ? t.needName : undefined;
  const addressError = wasSent || typed !== undefined ? handleError(handle, t) : undefined;
  const submit = () => {
    setSent(true);
    if (name.trim() === '' || handleError(handle, t) !== undefined) return;
    onCreate({ name: name.trim(), handle, color });
  };
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      icon={Users}
      color="curacao"
      title={t.createTitle}
      actions={
        <>
          <Button variant="soft" size="sm" label={t.cancel} onPress={onClose} />
          <Button size="sm" icon={Plus} label={t.create} onPress={submit} />
        </>
      }
    >
      <TextField
        label={t.teamName}
        value={name}
        onChange={setName}
        hint={t.nameHint}
        {...(nameError !== undefined && { error: nameError })}
      />
      <TextField
        label={t.address}
        icon={AtSign}
        value={handle}
        onChange={setTyped}
        hint={t.handleHint(handle)}
        {...(addressError !== undefined && { error: addressError })}
      />
      <ColorSwatchGroup
        label={t.color}
        swatches={swatchesOf(t)}
        value={color}
        onChange={setColor}
      />
      <PointList
        points={[
          { id: 'own', text: t.willOwn, icon: Crown },
          { id: 'stays', text: t.staysYours, icon: Layers },
        ]}
      />
    </Dialog>
  );
}

export function DeleteTeamDialog({
  t,
  onClose,
  teamName,
  areas,
  connectionNames,
  others,
  initialConfirm,
  onDelete,
}: Base & {
  initialConfirm: string;
  teamName: string;
  areas: number;
  connectionNames: readonly string[];
  others: number;
  onDelete: () => void;
}) {
  const [typed, setTyped] = useState(initialConfirm);
  const names =
    connectionNames.length > 1
      ? `${connectionNames.slice(0, -1).join(', ')} ${t.and} ${connectionNames.at(-1)}`
      : connectionNames.join('');
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      isDanger
      icon={Trash2}
      title={t.deleteQuestion(teamName)}
      actions={
        <>
          <Button variant="soft" size="sm" label={t.cancel} onPress={onClose} />
          <Button
            variant="danger"
            size="sm"
            icon={Trash2}
            label={t.deleteTeam}
            isDisabled={typed !== teamName}
            onPress={onDelete}
          />
        </>
      }
    >
      <PointList
        points={[
          { id: 'areas', text: t.deleteAreas(areas), icon: Layers },
          {
            id: 'connections',
            text: t.deleteConnections(connectionNames.length, names),
            icon: Unplug,
          },
          { id: 'mail', text: t.deleteMail(others), icon: Mail },
          { id: 'undo', text: t.deleteUndo, icon: History },
        ]}
      />
      <TextField
        label={t.confirm(teamName)}
        value={typed}
        onChange={setTyped}
        hint={t.confirmHint}
      />
    </Dialog>
  );
}

export function TransferDialog({
  t,
  onClose,
  teamName,
  admins,
  initialConfirm,
  onPropose,
}: Base & {
  teamName: string;
  admins: readonly Member[];
  initialConfirm: string;
  onPropose: (member: Member) => void;
}) {
  const [chosen, setChosen] = useState(admins[0]?.id ?? '');
  const [typed, setTyped] = useState(initialConfirm);
  const person = admins.find((admin) => admin.id === chosen);
  const first = person?.name.split(' ')[0] ?? '';
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      icon={Crown}
      title={t.transferTitle}
      actions={
        <>
          <Button variant="soft" size="sm" label={t.cancel} onPress={onClose} />
          <Button
            size="sm"
            icon={Crown}
            label={t.propose(first)}
            isDisabled={person === undefined || typed !== teamName}
            onPress={() => person && onPropose(person)}
          />
        </>
      }
    >
      <p className="type-body-strong">{t.transferText}</p>
      {admins.length === 0 ? (
        <Text tone="muted">{t.noAdmin}</Text>
      ) : (
        <ChoiceCardGroup
          label={t.newOwner}
          hint={t.onlyAdmins}
          isMarkBeside
          {...(admins.length === 1 && { columns: 1 as const })}
          value={chosen}
          onChange={setChosen}
          choices={admins.map((admin) => ({
            id: admin.id,
            title: admin.name,
            description: t.roles[admin.role],
            mark: <Avatar initials={initialsOf(admin.name)} color={admin.color} size="sm" />,
          }))}
        />
      )}
      <TextField label={t.confirm(teamName)} value={typed} onChange={setTyped} />
      {person && (
        <p className="flex items-start gap-2 type-label text-ink-2">
          <Icon icon={Mail} size="sm" />
          {t.acceptMail(first)}
        </p>
      )}
    </Dialog>
  );
}

export function RemoveMemberDialog({
  t,
  onClose,
  name,
  onRemove,
}: Base & { name: string; onRemove: () => void }) {
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      isDanger
      title={t.removeTitle(name)}
      actions={
        <>
          <Button variant="soft" size="sm" label={t.cancel} onPress={onClose} />
          <Button variant="danger" size="sm" label={t.remove} onPress={onRemove} />
        </>
      }
    >
      <Text>{t.removeBody}</Text>
    </Dialog>
  );
}

export function ManageConnectionDialog({
  t,
  onClose,
  connection,
  onAccess,
  onDisconnect,
}: Base & {
  connection: Connection;
  onAccess: (access: Access) => void;
  onDisconnect: () => void;
}) {
  const { name } = serviceMarks[connection.service];
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      title={t.manageTitle(name)}
      actions={
        <>
          <Button variant="danger" size="sm" label={t.disconnect} onPress={onDisconnect} />
          <Button variant="soft" size="sm" label={t.close} onPress={onClose} />
        </>
      }
    >
      <Select
        label={t.whoUses}
        placeholder={t.whoUses}
        value={connection.access}
        onChange={(value) => onAccess(value as Access)}
        options={[
          { id: 'members', label: t.access.members },
          { id: 'admins', label: t.access.admins },
        ]}
      />
      <Text tone="muted">{t.disconnectBody(connection.uses)}</Text>
    </Dialog>
  );
}

export function ConnectDialog({
  t,
  onClose,
  onConnect,
}: Base & { onConnect: (service: ServiceId) => void }) {
  const [service, setService] = useState<ServiceId>('spotify');
  return (
    <Dialog
      isOpen
      onOpenChange={close(onClose)}
      size="lg"
      title={t.connectTitle}
      actions={
        <>
          <Button variant="soft" size="sm" label={t.cancel} onPress={onClose} />
          <Button size="sm" label={t.connectIt} onPress={() => onConnect(service)} />
        </>
      }
    >
      <ChoiceCardGroup
        label={t.service}
        value={service}
        onChange={(value) => setService(value as ServiceId)}
        choices={(['spotify', 'google', 'microsoft'] as const).map((id) => ({
          id,
          title: serviceMarks[id].name,
        }))}
      />
    </Dialog>
  );
}
