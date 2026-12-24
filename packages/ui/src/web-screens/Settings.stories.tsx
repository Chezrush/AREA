import type { Meta, StoryObj } from '@storybook/react-vite';
import { Globe } from 'lucide-react';
import { useState } from 'react';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { PreferenceGrid } from '../components/PreferenceGrid';
import { Select } from '../components/Select';
import { Text } from '../components/Text';
import { ThemePicker } from '../components/ThemePicker';
import { createToasts, ToastRegion } from '../components/Toast';
import { atWidth, useWebLang, useWebTheme, WebFrame, type WebLang, webMeta } from './frame';

const words = {
  fr: {
    title: 'Réglages',
    language: 'Langue',
    interface: 'Langue de l’interface',
    note: 'Les messages que tes AREA envoient gardent la langue que tu as écrite.',
    theme: 'Thème',
    themes: { system: 'Système', light: 'Clair', dark: 'Sombre' },
    hint: '« Système » suit le réglage de ton ordinateur ou de ton téléphone.',
    notifications: 'Notifications',
    when: 'Quand',
    mail: 'Par mail',
    phone: 'Sur l’iPhone',
    rows: {
      fails: ['Un AREA échoue', 'Tout de suite, avec ce qu’il faut faire'],
      review: ['Une revue t’attend', 'Avant qu’elle expire'],
      reconnect: ['Un service est à reconnecter', 'Une fois, puis un rappel le lendemain'],
      weekly: ['Le résumé de la semaine', 'Le lundi matin'],
    },
    saved: 'Réglage enregistré.',
    messages: 'Messages',
    close: 'Fermer',
  },
  en: {
    title: 'Settings',
    language: 'Language',
    interface: 'Language of the interface',
    note: 'The messages your AREAs send keep the language you wrote.',
    theme: 'Theme',
    themes: { system: 'System', light: 'Light', dark: 'Dark' },
    hint: '“System” follows the setting of your computer or phone.',
    notifications: 'Notifications',
    when: 'When',
    mail: 'By mail',
    phone: 'On the iPhone',
    rows: {
      fails: ['An AREA fails', 'Right away, with what to do'],
      review: ['A review waits for you', 'Before it expires'],
      reconnect: ['A service must be reconnected', 'Once, then a reminder the next day'],
      weekly: ['The summary of the week', 'On Monday morning'],
    },
    saved: 'Setting saved.',
    messages: 'Messages',
    close: 'Close',
  },
};

const toasts = createToasts();

export interface SettingsProps {
  lang?: WebLang;
  onNavigate?: (href: string) => void;
}

export function Settings({ lang: forced, onNavigate }: SettingsProps) {
  const [lang, setLang] = useWebLang(forced);
  const [theme, setTheme] = useWebTheme();
  const t = words[lang];
  const [on, setOn] = useState<Record<string, boolean>>({
    'fails mail': true,
    'fails phone': true,
    'review mail': true,
    'review phone': true,
    'reconnect mail': true,
    'reconnect phone': false,
    'weekly mail': false,
    'weekly phone': true,
  });

  return (
    <WebFrame current="settings" lang={lang} {...(onNavigate && { onNavigate })}>
      <PageHeader title={t.title} />
      <Panel title={t.language} size="poster">
        <div className="max-w-[420px]">
          <Select
            label={t.interface}
            placeholder={t.interface}
            icon={Globe}
            value={lang}
            onChange={(value) => setLang(value as WebLang)}
            options={[
              { id: 'fr', label: 'Français' },
              { id: 'en', label: 'English' },
            ]}
          />
        </div>
        <Text tone="muted">{t.note}</Text>
      </Panel>
      <Panel title={t.theme} size="poster">
        <ThemePicker
          label={t.theme}
          labels={t.themes}
          hint={t.hint}
          value={theme}
          onChange={setTheme}
        />
      </Panel>
      <Panel title={t.notifications} size="poster">
        <PreferenceGrid
          label={t.notifications}
          rowHeading={t.when}
          columns={[
            { id: 'mail', label: t.mail },
            { id: 'phone', label: t.phone },
          ]}
          rows={Object.entries(t.rows).map(([id, [title = '', description = '']]) => ({
            id,
            title,
            description,
          }))}
          isOn={(row, column) => on[`${row} ${column}`] === true}
          onChange={(row, column, isOn) => {
            setOn((all) => ({ ...all, [`${row} ${column}`]: isOn }));
            toasts.show({ kind: 'success', message: t.saved });
          }}
          switchLabel={(row, column) => `${row.title}, ${column.label}`}
        />
      </Panel>
      <ToastRegion toasts={toasts} label={t.messages} closeLabel={t.close} />
    </WebFrame>
  );
}

// The component is exported for the tests: it is not a story.
const meta: Meta = { title: 'Web/Screens/Settings', excludeStories: ['Settings'], ...webMeta };

export default meta;

export const Default: StoryObj<SettingsProps> = { render: (args) => <Settings {...args} /> };
export const English: StoryObj = { render: () => <Settings lang="en" /> };
export const Phone: StoryObj = { render: () => <Settings />, ...atWidth('phone390') };
export const Narrow: StoryObj = { render: () => <Settings />, ...atWidth('phone320') };
export const Tablet: StoryObj = { render: () => <Settings />, ...atWidth('tablet820') };
