import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Camera,
  CircleCheck,
  Download,
  KeyRound,
  Laptop,
  Link2,
  Link2Off,
  LogOut,
  Monitor,
  Smartphone,
  Trash2,
} from 'lucide-react';
import { type FormEvent, useState } from 'react';
import { FileTrigger } from 'react-aria-components';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { List, ListRow } from '../components/ListRow';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { PasswordStrength } from '../components/PasswordStrength';
import { PointList } from '../components/PointList';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { createToasts, ToastRegion } from '../components/Toast';
import { atWidth, openScreen, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Profil',
    you: 'Toi',
    photo: 'Changer la photo',
    remove: 'Retirer',
    name: 'Nom',
    email: 'E-mail',
    emailHint: 'Si tu la changes, un lien de confirmation part à la nouvelle adresse.',
    nameMissing: 'Écris ton nom.',
    emailWrong: 'Écris une adresse complète, comme lea@example.com.',
    save: 'Enregistrer',
    saved: 'Profil enregistré.',
    confirmSent: (email: string) => `Un lien de confirmation est parti à ${email}.`,
    password: 'Mot de passe',
    changed: 'Modifié il y a 3 mois.',
    changedNow: 'Modifié à l’instant.',
    changePassword: 'Changer le mot de passe',
    current: 'Mot de passe actuel',
    currentMissing: 'Écris ton mot de passe actuel.',
    next: 'Nouveau mot de passe',
    short: 'Au moins 12 caractères.',
    strength: 'Force du mot de passe',
    weak: 'Trop court : au moins 12 caractères.',
    fair: 'Correct : ajoute des chiffres ou des symboles.',
    strong: 'Solide.',
    cancel: 'Annuler',
    data: 'Mes données',
    dataBody:
      'Un fichier avec tes AREA, ton historique des 90 derniers jours et tes réglages. Sans mots de passe ni jetons d’accès. Il arrive par mail en quelques minutes.',
    exportData: 'Exporter mes données',
    preparing: 'Export en préparation',
    exported: 'Ton fichier arrivera par mail dans quelques minutes.',
    identities: 'Identités liées',
    linked: 'Liée',
    linkedSince: 'lea@example.com · liée depuis le 2 septembre',
    linkedNow: 'lea@example.com · liée depuis aujourd’hui',
    notLinked: 'Pas encore liée',
    unlink: 'Délier',
    link: 'Lier',
    identitiesNote:
      'Tu peux te connecter avec l’une ou l’autre, ou avec ton mot de passe. On garde toujours au moins un moyen de connexion.',
    sessions: 'Sessions ouvertes',
    here: 'Cet appareil',
    signOut: 'Déconnecter',
    signOutOthers: 'Déconnecter les autres sessions',
    signedOut: 'Session fermée.',
    devices: {
      mac: ['Chrome sur Mac', 'Paris · maintenant'],
      phone: ['App AREA sur iPhone', 'Paris · il y a 2 h'],
      windows: ['Firefox sur Windows', 'Lyon · il y a 6 jours'],
    },
    delete: 'Supprimer mon compte',
    deleteBody:
      'Tes AREA s’arrêtent, AREA perd l’accès à tes services et ton historique est effacé. C’est définitif.',
    deleteTitle: 'Supprimer ton compte ?',
    deleteLead: 'C’est définitif. Voici ce qui disparaît :',
    lost: [
      'tes 4 AREA, arrêtés puis supprimés',
      'l’accès d’AREA à tes 6 services',
      'ton historique et tes revues',
    ],
    exportFirst: 'Exporter mes données d’abord',
    typeEmail: 'Pour confirmer, tape ton e-mail',
    mustMatch: 'Il doit correspondre à celui de ton compte.',
    forever: 'Supprimer définitivement',
    messages: 'Messages',
    close: 'Fermer',
  },
  en: {
    title: 'Profile',
    you: 'You',
    photo: 'Change the photo',
    remove: 'Remove',
    name: 'Name',
    email: 'Email',
    emailHint: 'If you change it, a confirmation link goes to the new address.',
    nameMissing: 'Write your name.',
    emailWrong: 'Write a full address, such as lea@example.com.',
    save: 'Save',
    saved: 'Profile saved.',
    confirmSent: (email: string) => `A confirmation link was sent to ${email}.`,
    password: 'Password',
    changed: 'Changed 3 months ago.',
    changedNow: 'Changed just now.',
    changePassword: 'Change the password',
    current: 'Current password',
    currentMissing: 'Write your current password.',
    next: 'New password',
    short: 'At least 12 characters.',
    strength: 'Password strength',
    weak: 'Too short: at least 12 characters.',
    fair: 'Fair: add numbers or symbols.',
    strong: 'Strong.',
    cancel: 'Cancel',
    data: 'My data',
    dataBody:
      'A file with your AREAs, your history of the last 90 days and your settings. No passwords nor access tokens. It arrives by mail within a few minutes.',
    exportData: 'Export my data',
    preparing: 'Export being prepared',
    exported: 'Your file will arrive by mail in a few minutes.',
    identities: 'Linked identities',
    linked: 'Linked',
    linkedSince: 'lea@example.com · linked since 2 September',
    linkedNow: 'lea@example.com · linked since today',
    notLinked: 'Not linked yet',
    unlink: 'Unlink',
    link: 'Link',
    identitiesNote:
      'You can sign in with either one, or with your password. At least one way to sign in is always kept.',
    sessions: 'Open sessions',
    here: 'This device',
    signOut: 'Sign out',
    signOutOthers: 'Sign out the other sessions',
    signedOut: 'Session closed.',
    devices: {
      mac: ['Chrome on Mac', 'Paris · now'],
      phone: ['AREA app on iPhone', 'Paris · 2 h ago'],
      windows: ['Firefox on Windows', 'Lyon · 6 days ago'],
    },
    delete: 'Delete my account',
    deleteBody:
      'Your AREAs stop, AREA loses the access to your services and your history is erased. It is final.',
    deleteTitle: 'Delete your account?',
    deleteLead: 'It is final. This is what goes away:',
    lost: [
      'your 4 AREAs, stopped then deleted',
      'the access of AREA to your 6 services',
      'your history and your reviews',
    ],
    exportFirst: 'Export my data first',
    typeEmail: 'To confirm, type your email',
    mustMatch: 'It must match the one of your account.',
    forever: 'Delete for good',
    messages: 'Messages',
    close: 'Close',
  },
};

const toasts = createToasts();
const EMAIL = 'lea@example.com';
const identities = [
  { id: 'google', name: 'Google', mark: 'Go' },
  { id: 'microsoft', name: 'Microsoft', mark: 'Ms' },
] as const;
const devices = [
  { id: 'mac', icon: Laptop },
  { id: 'phone', icon: Smartphone },
  { id: 'windows', icon: Monitor },
] as const;

const score = (password: string): 0 | 1 | 2 | 3 | 4 => {
  if (password === '') return 0;
  if (password.length < 12) return 1;
  const kinds = [/[a-z]/, /[A-Z]/, /\d/, /[^a-zA-Z\d]/].filter((kind) => kind.test(password));
  return kinds.length >= 3 ? 4 : kinds.length === 2 ? 3 : 2;
};

export interface ProfileProps {
  /** Opens the confirmation of the deletion at the start. */
  isDeleting?: boolean;
  lang?: WebLang;
  onNavigate?: (href: string) => void;
}

export function Profile({ isDeleting = false, lang: forced, onNavigate }: ProfileProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [name, setName] = useState('Léa Martin');
  const [email, setEmail] = useState(EMAIL);
  const [hasTried, setTried] = useState(false);
  const [hasTriedDialog, setTriedDialog] = useState(false);
  const [photo, setPhoto] = useState<string>();
  const [hasNewPassword, setNewPassword] = useState(false);
  const [dialog, setDialog] = useState<'password' | 'delete' | undefined>(
    isDeleting ? 'delete' : undefined,
  );
  const [current, setCurrent] = useState('');
  const [next, setNext] = useState('');
  const [typed, setTyped] = useState('');
  const [isExporting, setExporting] = useState(false);
  const [linked, setLinked] = useState<string[]>(['google']);
  const [open, setOpen] = useState<string[]>(['mac', 'phone', 'windows']);

  const nameError = hasTried && name.trim() === '' ? t.nameMissing : undefined;
  const emailError =
    hasTried && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) ? t.emailWrong : undefined;

  const save = (event: FormEvent) => {
    event.preventDefault();
    setTried(true);
    if (name.trim() === '' || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) return;
    toasts.show({ kind: 'success', message: email === EMAIL ? t.saved : t.confirmSent(email) });
  };
  const exportData = () => {
    setExporting(true);
    toasts.show({ kind: 'success', message: t.exported });
  };
  const closeDialog = () => {
    setDialog(undefined);
    setCurrent('');
    setNext('');
    setTyped('');
    setTriedDialog(false);
  };
  const changePassword = () => {
    setTriedDialog(true);
    if (current === '' || next.length < 12) return;
    setNewPassword(true);
    closeDialog();
  };
  const remove = () => {
    setTriedDialog(true);
    if (typed.trim().toLowerCase() !== EMAIL) return;
    closeDialog();
    (onNavigate ?? ((href: string) => void openScreen(href)))(webHref('sign-up'));
  };
  const signOut = (ids: string[]) => {
    setOpen((all) => all.filter((id) => !ids.includes(id)));
    toasts.show({ message: t.signedOut });
  };
  const strength = score(next);
  const initials = name
    .split(/\s+/)
    .map((word) => word[0] ?? '')
    .join('')
    .slice(0, 2)
    .toUpperCase();

  return (
    <WebFrame current="profile" lang={lang} {...(onNavigate && { onNavigate })}>
      <PageHeader title={t.title} />
      <div className="flex flex-col gap-[18px]">
        <Panel title={t.you} size="poster">
          <div className="flex flex-wrap items-center gap-4">
            {photo === undefined ? (
              <ServiceDrop mark={initials} size="xl" color="mandarine" />
            ) : (
              <Avatar initials={initials} size="xl" src={photo} />
            )}
            <FileTrigger
              acceptedFileTypes={['image/png', 'image/jpeg']}
              onSelect={(files) => {
                const file = files?.[0];
                if (file) setPhoto(URL.createObjectURL(file));
              }}
            >
              <Button variant="soft" size="sm" icon={Camera} label={t.photo} onPress={() => {}} />
            </FileTrigger>
            <Button
              variant="quiet"
              size="sm"
              icon={Trash2}
              label={t.remove}
              isDisabled={photo === undefined}
              onPress={() => setPhoto(undefined)}
            />
          </div>
          <form onSubmit={save} noValidate className="flex flex-col items-start gap-4">
            <div className="grid w-full grid-cols-[repeat(auto-fit,minmax(min(100%,280px),1fr))] items-start gap-4">
              <TextField
                label={t.name}
                value={name}
                onChange={setName}
                autoComplete="name"
                {...(nameError !== undefined && { error: nameError })}
              />
              <TextField
                label={t.email}
                type="email"
                value={email}
                onChange={setEmail}
                autoComplete="email"
                hint={t.emailHint}
                {...(emailError !== undefined && { error: emailError })}
              />
            </div>
            <Button size="sm" type="submit" label={t.save} />
          </form>
        </Panel>
        <Panel title={t.password} size="poster">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="type-body">{hasNewPassword ? t.changedNow : t.changed}</p>
            <Button
              variant="soft"
              size="sm"
              icon={KeyRound}
              label={t.changePassword}
              onPress={() => setDialog('password')}
            />
          </div>
        </Panel>
        <Panel title={t.data} size="poster">
          <p className="type-body max-w-[62ch]">{t.dataBody}</p>
          <div>
            <Button
              variant="soft"
              size="sm"
              icon={Download}
              label={isExporting ? t.preparing : t.exportData}
              isDisabled={isExporting}
              onPress={exportData}
            />
          </div>
        </Panel>
        <Panel title={t.identities} size="poster">
          <List isBare label={t.identities}>
            {identities.map((identity) => {
              const isLinked = linked.includes(identity.id);
              return (
                <ListRow
                  key={identity.id}
                  leading={<ServiceDrop mark={identity.mark} provider={identity.id} size="sm" />}
                  title={identity.name}
                  subtitle={
                    isLinked
                      ? identity.id === 'google'
                        ? t.linkedSince
                        : t.linkedNow
                      : t.notLinked
                  }
                  trailing={
                    <span className="flex flex-wrap items-center justify-end gap-3">
                      {isLinked && <StatusBadge kind="ok" icon={CircleCheck} label={t.linked} />}
                      <Button
                        variant={isLinked ? 'quiet' : 'soft'}
                        size="sm"
                        icon={isLinked ? Link2Off : Link2}
                        label={isLinked ? t.unlink : t.link}
                        onPress={() =>
                          setLinked((all) =>
                            isLinked
                              ? all.filter((id) => id !== identity.id)
                              : [...all, identity.id],
                          )
                        }
                      />
                    </span>
                  }
                />
              );
            })}
          </List>
          <Text tone="muted">{t.identitiesNote}</Text>
        </Panel>
        <Panel title={t.sessions} size="poster">
          <List isBare label={t.sessions}>
            {devices
              .filter((device) => open.includes(device.id))
              .map((device) => (
                <ListRow
                  key={device.id}
                  leading={<ServiceDrop mark="" icon={device.icon} size="md" />}
                  title={t.devices[device.id][0]}
                  subtitle={t.devices[device.id][1]}
                  trailing={
                    device.id === 'mac' ? (
                      <StatusBadge kind="ok" icon={CircleCheck} label={t.here} />
                    ) : (
                      <Button
                        variant="quiet"
                        size="sm"
                        icon={LogOut}
                        label={t.signOut}
                        onPress={() => signOut([device.id])}
                      />
                    )
                  }
                />
              ))}
          </List>
          <div>
            <Button
              variant="line"
              size="sm"
              icon={LogOut}
              label={t.signOutOthers}
              isDisabled={open.length === 1}
              onPress={() => signOut(['phone', 'windows'])}
            />
          </div>
        </Panel>
      </div>
      <Panel title={t.delete} size="poster" tone="danger">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <p className="type-body max-w-[56ch] flex-[1_1_300px]">{t.deleteBody}</p>
          <Button
            variant="danger"
            size="sm"
            icon={Trash2}
            label={t.delete}
            onPress={() => setDialog('delete')}
          />
        </div>
      </Panel>
      {dialog === 'password' && (
        <Dialog
          isOpen
          icon={KeyRound}
          title={t.changePassword}
          onOpenChange={closeDialog}
          actions={
            <>
              <Button variant="soft" size="sm" label={t.cancel} onPress={closeDialog} />
              <Button size="sm" label={t.save} onPress={changePassword} />
            </>
          }
        >
          <TextField
            label={t.current}
            type="password"
            value={current}
            onChange={setCurrent}
            autoComplete="current-password"
            {...(hasTriedDialog && current === '' && { error: t.currentMissing })}
          />
          <TextField
            label={t.next}
            type="password"
            value={next}
            onChange={setNext}
            autoComplete="new-password"
            hint={t.short}
            {...(hasTriedDialog && next.length < 12 && { error: t.weak })}
          />
          {next !== '' && (
            <PasswordStrength
              label={t.strength}
              score={strength}
              message={strength < 2 ? t.weak : strength === 2 ? t.fair : t.strong}
            />
          )}
        </Dialog>
      )}
      {dialog === 'delete' && (
        <Dialog
          isOpen
          isDanger
          icon={Trash2}
          title={t.deleteTitle}
          onOpenChange={closeDialog}
          actions={
            <>
              <Button variant="soft" size="sm" label={t.cancel} onPress={closeDialog} />
              <Button variant="danger" size="sm" icon={Trash2} label={t.forever} onPress={remove} />
            </>
          }
        >
          <p className="type-body">{t.deleteLead}</p>
          <PointList points={t.lost.map((text) => ({ id: text, text }))} />
          <div>
            <Button
              variant="quiet"
              size="sm"
              icon={Download}
              label={t.exportFirst}
              isDisabled={isExporting}
              onPress={exportData}
            />
          </div>
          <TextField
            label={t.typeEmail}
            type="email"
            placeholder={EMAIL}
            value={typed}
            onChange={setTyped}
            hint={t.mustMatch}
            {...(hasTriedDialog && typed.trim().toLowerCase() !== EMAIL && { error: t.mustMatch })}
          />
        </Dialog>
      )}
      <ToastRegion toasts={toasts} label={t.messages} closeLabel={t.close} />
    </WebFrame>
  );
}

// The component is exported for the tests: it is not a story.
const meta: Meta = { title: 'Web/Screens/Profile', excludeStories: ['Profile'], ...webMeta };

export default meta;

export const Default: StoryObj<ProfileProps> = { render: (args) => <Profile {...args} /> };
export const Deletion: StoryObj = { render: () => <Profile isDeleting /> };
export const English: StoryObj = { render: () => <Profile lang="en" /> };
export const Phone: StoryObj = { render: () => <Profile />, ...atWidth('phone390') };
export const Narrow: StoryObj = { render: () => <Profile />, ...atWidth('phone320') };
export const Tablet: StoryObj = { render: () => <Profile />, ...atWidth('tablet820') };
