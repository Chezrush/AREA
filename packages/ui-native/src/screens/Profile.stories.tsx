import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  Blocks,
  CircleAlert,
  CircleCheck,
  ClipboardCheck,
  ExternalLink,
  Hourglass,
  Languages,
  LogOut,
  type LucideIcon,
  Server,
  SunMoon,
} from 'lucide-react-native';
import { type ReactElement, useState } from 'react';
import { View } from 'react-native';
import { ActionSheet } from '../components/ActionSheet';
import { Avatar } from '../components/Avatar';
import { Dialog } from '../components/Dialog';
import { DialogButton } from '../components/DialogButton';
import { Icon } from '../components/Icon';
import { List, ListRow } from '../components/ListRow';
import { Menu } from '../components/Menu';
import { RadioGroup } from '../components/RadioGroup';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts } from '../components/toasts';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  type SchemeChoice,
  screenParameters,
  useCopy,
  useGo,
  useLang,
  usePlatform,
  useSchemeChoice,
} from './frame';

const copy = {
  fr: {
    reviews: 'Revues en attente',
    services: 'Mes services',
    toReconnect: '1 à reconnecter',
    settings: 'Réglages',
    language: 'Langue',
    theme: 'Thème',
    system: 'Système',
    light: 'Clair',
    dark: 'Sombre',
    notifications: 'Notifications',
    fails: 'Un AREA échoue',
    waits: 'Une revue attend ta réponse',
    passes: 'Une exécution réussit',
    server: 'Serveur',
    address: 'Adresse du serveur',
    account: 'Compte',
    manage: 'Gérer mon compte sur le web',
    manageDetail: 'Photo, identités liées, export, suppression',
    opening: 'Ouverture de ton compte dans le navigateur.',
    signOut: 'Se déconnecter',
    question: 'Se déconnecter ?',
    message: 'Tu seras déconnectée de ce téléphone. Tes AREA continuent de tourner sur le serveur.',
    cancel: 'Annuler',
    ok: 'OK',
    version: 'AREA 1.4 · ce téléphone',
    toasts: 'Messages',
    close: 'Fermer',
  },
  en: {
    reviews: 'Reviews waiting',
    services: 'My services',
    toReconnect: '1 to reconnect',
    settings: 'Settings',
    language: 'Language',
    theme: 'Theme',
    system: 'System',
    light: 'Light',
    dark: 'Dark',
    notifications: 'Notifications',
    fails: 'An AREA fails',
    waits: 'A review waits for your answer',
    passes: 'A run passes',
    server: 'Server',
    address: 'Server address',
    account: 'Account',
    manage: 'Manage my account on the web',
    manageDetail: 'Picture, linked identities, export, deletion',
    opening: 'Opening your account in the browser.',
    signOut: 'Sign out',
    question: 'Sign out?',
    message: 'You will be signed out of this phone. Your AREAs keep running on the server.',
    cancel: 'Cancel',
    ok: 'OK',
    version: 'AREA 1.4 · this phone',
    toasts: 'Messages',
    close: 'Close',
  },
} as const;

const user = { name: 'Léa Martin', email: 'lea@example.com' };

/** Each language is written in itself. */
const languages = { fr: 'Français', en: 'English' } as const;

/** iOS puts the mark of a setting in a drop, Android draws it bare. */
function Lead({ icon }: { icon: LucideIcon }) {
  const platform = usePlatform();
  return platform === 'ios' ? <ServiceDrop mark="" icon={icon} size="sm" /> : <Icon icon={icon} />;
}

interface Setting {
  icon: LucideIcon;
  label: string;
  options: readonly { id: string; label: string }[];
  value: string;
  onChange: (id: string) => void;
}

/** A setting with a few values: a menu next to the row on iOS, on Android a row that asks. */
function Choice({
  icon,
  label,
  options,
  value,
  onChange,
  onAsk,
  defaultOpen = false,
}: Setting & { onAsk: () => void; defaultOpen?: boolean }) {
  const platform = usePlatform();
  const current = options.find((option) => option.id === value)?.label ?? value;
  const line = (onPress?: () => void) => (
    <ListRow
      title={label}
      leading={<Lead icon={icon} />}
      {...(platform === 'ios' ? { value: current } : { subtitle: current })}
      {...(onPress && { onPress })}
    />
  );
  if (platform === 'android') return line(onAsk);
  return (
    <Menu
      trigger={<ChoiceRow line={line} />}
      items={options.map((option) => ({ ...option, isSelected: option.id === value }))}
      onAction={onChange}
      defaultOpen={defaultOpen}
    />
  );
}

/** The dialog of an Android setting. Put it outside the lists, at the root of the screen. */
function ChoiceDialog({ setting, onClose }: { setting: Setting; onClose: () => void }) {
  const t = useCopy(copy);
  const [draft, setDraft] = useState(setting.value);
  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => !isOpen && onClose()}
      title={setting.label}
      actions={
        <>
          <DialogButton label={t.cancel} onPress={onClose} />
          <DialogButton
            label={t.ok}
            isStrong
            onPress={() => {
              setting.onChange(draft);
              onClose();
            }}
          />
        </>
      }
    >
      <RadioGroup
        label={setting.label}
        isLabelVisible={false}
        options={setting.options}
        value={draft}
        onChange={setDraft}
      />
    </Dialog>
  );
}

/** The row a Menu opens from: the menu hands its press to it. */
function ChoiceRow({
  line,
  onPress,
}: {
  line: (onPress?: () => void) => ReactElement;
  onPress?: (() => void) | undefined;
}) {
  return line(onPress);
}

interface Props {
  platform: PhonePlatform;
  state?: 'signOut' | 'theme';
  lang?: Lang;
}

function ProfileContent({ state }: Pick<Props, 'state'>) {
  const t = useCopy(copy);
  const [lang, setLang] = useLang();
  const [theme, setTheme] = useSchemeChoice();
  const go = useGo();
  const platform = usePlatform();
  const [toasts] = useState(createToasts);
  const [isLeaving, setLeaving] = useState(state === 'signOut');
  const [notify, setNotify] = useState({ fails: true, waits: true, passes: false });
  const [asked, setAsked] = useState<'language' | 'theme' | undefined>(() =>
    state === 'theme' && platform === 'android' ? 'theme' : undefined,
  );
  const settings: Record<'language' | 'theme', Setting> = {
    language: {
      icon: Languages,
      label: t.language,
      value: lang,
      options: Object.entries(languages).map(([id, label]) => ({ id, label })),
      onChange: (id) => setLang(id as Lang),
    },
    theme: {
      icon: SunMoon,
      label: t.theme,
      value: theme,
      options: (['system', 'light', 'dark'] as const).map((id) => ({ id, label: t[id] })),
      onChange: (id) => setTheme(id as SchemeChoice),
    },
  };
  const toggle = (key: keyof typeof notify) => (
    <Switch
      label={t[key]}
      isSelected={notify[key]}
      onChange={(isOn) => setNotify((current) => ({ ...current, [key]: isOn }))}
    />
  );
  return (
    <>
      <PhoneScroll style={{ gap: 20 }}>
        <View style={{ gap: 12, paddingTop: 66, paddingHorizontal: 4 }}>
          <Avatar initials="LM" color="litchi" size="xl" shape="team" />
          <ScreenTitle size="sm">{user.name}</ScreenTitle>
          <Text tone="muted">{user.email}</Text>
        </View>
        <List>
          <ListRow
            key="reviews"
            title={t.reviews}
            leading={<Lead icon={ClipboardCheck} />}
            count={2}
            onPress={() => go('reviews')}
          />
          <ListRow
            key="services"
            title={t.services}
            leading={<Lead icon={Blocks} />}
            {...(platform === 'ios' ? { value: t.toReconnect } : { subtitle: t.toReconnect })}
            onPress={() => go('services')}
          />
        </List>
        <List title={t.settings}>
          <Choice key="language" {...settings.language} onAsk={() => setAsked('language')} />
          <Choice
            key="theme"
            {...settings.theme}
            onAsk={() => setAsked('theme')}
            defaultOpen={state === 'theme'}
          />
        </List>
        <List title={t.notifications}>
          <ListRow
            key="fails"
            title={t.fails}
            leading={<Lead icon={CircleAlert} />}
            trailing={toggle('fails')}
          />
          <ListRow
            key="waits"
            title={t.waits}
            leading={<Lead icon={Hourglass} />}
            trailing={toggle('waits')}
          />
          <ListRow
            key="passes"
            title={t.passes}
            leading={<Lead icon={CircleCheck} />}
            trailing={toggle('passes')}
          />
        </List>
        <List title={t.server}>
          <ListRow
            key="address"
            title={t.address}
            leading={<Lead icon={Server} />}
            {...(platform === 'ios'
              ? { value: 'area.example.com' }
              : { subtitle: 'area.example.com' })}
            onPress={() => go('server')}
          />
        </List>
        <List title={t.account}>
          <ListRow
            key="manage"
            title={t.manage}
            subtitle={t.manageDetail}
            leading={<Lead icon={ExternalLink} />}
            onPress={() => toasts.show({ message: t.opening })}
          />
          <ListRow
            key="signout"
            title={t.signOut}
            leading={<Lead icon={LogOut} />}
            onPress={() => setLeaving(true)}
          />
        </List>
        <Text variant="caption" tone="muted" isCentered>
          {t.version}
        </Text>
      </PhoneScroll>
      {asked !== undefined && (
        <ChoiceDialog setting={settings[asked]} onClose={() => setAsked(undefined)} />
      )}
      <ActionSheet
        isOpen={isLeaving}
        onOpenChange={setLeaving}
        title={t.question}
        message={t.message}
        icon={LogOut}
        cancelLabel={t.cancel}
        actions={[{ id: 'signout', label: t.signOut, isDanger: true, onPress: () => go('signin') }]}
      />
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function ProfileScreen({ platform, state, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="profile" {...(lang && { lang })}>
      <ProfileContent {...(state && { state })} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Profile',
  component: ProfileScreen,
  parameters: screenParameters,
} satisfies Meta<typeof ProfileScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const ThemeIos: Story = { args: { platform: 'ios', state: 'theme' } };
export const ThemeAndroid: Story = { args: { platform: 'android', state: 'theme' } };
export const SignOutIos: Story = { args: { platform: 'ios', state: 'signOut' } };
export const SignOutAndroid: Story = { args: { platform: 'android', state: 'signOut' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };
