import { ActionSheet, AppBar, Avatar, List, ListRow, ScreenTitle, Text } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useMutation, useQuery } from '@tanstack/react-query';
import Constants from 'expo-constants';
import { useRouter } from 'expo-router';
import { Languages, LogOut, Server, ShieldCheck, SunMoon } from 'lucide-react-native';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Platform, View } from 'react-native';

import { Screen } from '@/components/Screen';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { chooseLanguage, languagePreference, languagePreferences } from '@/i18n/languagePreference';
import { useThemePreference } from '@/theme/ThemePreferenceProvider';
import { themePreferences } from '@/theme/themePreference';

import { Lead, type Setting, SettingDialog, SettingRow } from './SettingChoice';

/** Each language is written in itself. */
const languageNames = { en: 'English', fr: 'Français' } as const;

/** The profile: who is logged in, the language and the theme, the server, and the way out. */
export function SettingsScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { address } = useServerAddress();
  const { api, signOut } = useSession();
  const theme = useThemePreference();
  const [language, setLanguage] = useState(languagePreference);
  const [asked, setAsked] = useState<'language' | 'theme'>();
  const [isLeaving, setLeaving] = useState(false);
  const me = useQuery({
    queryKey: ['me', address],
    queryFn: async () => (await api?.GET('/v1/auth/me'))?.data ?? null,
    enabled: api !== null,
  });
  const logout = useMutation({
    mutationFn: async () => {
      // The phone forgets the session even if the server cannot be told, so nobody stays stuck.
      await api?.POST('/v1/auth/logout').catch(() => undefined);
      await signOut();
    },
  });

  const settings: Record<'language' | 'theme', Setting> = {
    language: {
      icon: Languages,
      label: t('settings.language.default'),
      value: language,
      options: languagePreferences.map((id) => ({
        id,
        label: id === 'system' ? t('settings.language.system') : languageNames[id],
      })),
      onChange: (id) => {
        const preference = languagePreferences.find((known) => known === id);
        if (!preference) return;
        setLanguage(preference);
        void chooseLanguage(preference);
      },
    },
    theme: {
      icon: SunMoon,
      label: t('settings.theme.default'),
      value: theme.preference,
      options: themePreferences.map((id) => ({ id, label: t(`settings.theme.${id}`) })),
      onChange: (id) => {
        const preference = themePreferences.find((known) => known === id);
        // The choice is applied even when it cannot be saved: it lasts until the app is closed.
        if (preference) void theme.setPreference(preference).catch(() => undefined);
      },
    },
  };
  const host = address?.replace(/^https?:\/\//, '') ?? '';

  return (
    <>
      <Screen>
        <AppBar
          onBack={() => (router.canGoBack() ? router.back() : router.replace('/'))}
          backLabel={t('workflows.back.default')}
        />
        <View style={{ gap: space['3'], paddingHorizontal: space['1'] }}>
          {me.data ? (
            <Avatar
              initials={me.data.email.slice(0, 1).toUpperCase()}
              color="litchi"
              size="xl"
              shape="team"
            />
          ) : null}
          <ScreenTitle size="sm">{t('settings.title.default')}</ScreenTitle>
          {me.data ? <Text tone="muted">{me.data.email}</Text> : null}
        </View>
        <List title={t('settings.section.settings')}>
          <SettingRow
            key="language"
            setting={settings.language}
            onAsk={() => setAsked('language')}
          />
          <SettingRow key="theme" setting={settings.theme} onAsk={() => setAsked('theme')} />
        </List>
        <List title={t('settings.section.server')}>
          <ListRow
            key="address"
            title={t('server.address.label')}
            leading={<Lead icon={Server} />}
            {...(Platform.OS === 'ios' ? { value: host } : { subtitle: host })}
            onPress={() => router.push('/server')}
          />
        </List>
        <List title={t('settings.section.account')}>
          <ListRow
            key="security"
            title={t('security.title.default')}
            leading={<Lead icon={ShieldCheck} />}
            onPress={() => router.push('/security')}
          />
          <ListRow
            key="logout"
            title={t(logout.isPending ? 'settings.logout.pending' : 'settings.logout.default')}
            leading={<Lead icon={LogOut} />}
            hasChevron={false}
            onPress={() => setLeaving(true)}
          />
        </List>
        <Text variant="caption" tone="muted" isCentered>
          {t('settings.version.default', { version: Constants.expoConfig?.version })}
        </Text>
      </Screen>
      {asked ? (
        <SettingDialog setting={settings[asked]} onClose={() => setAsked(undefined)} />
      ) : null}
      <ActionSheet
        isOpen={isLeaving}
        onOpenChange={setLeaving}
        title={t('settings.logout.question')}
        message={t('settings.logout.message')}
        icon={LogOut}
        cancelLabel={t('settings.cancel.default')}
        actions={[
          {
            id: 'logout',
            label: t('settings.logout.default'),
            isDanger: true,
            onPress: () => {
              if (!logout.isPending) logout.mutate();
            },
          },
        ]}
      />
    </>
  );
}
