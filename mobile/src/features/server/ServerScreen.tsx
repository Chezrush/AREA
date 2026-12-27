import {
  AppBar,
  Button,
  HeroPanel,
  Icon,
  Link,
  Logo,
  Notice,
  ScreenTitle,
  ServerSummary,
  Spinner,
  StatusBadge,
  Text,
  TextField,
  useTheme,
} from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useMutation } from '@tanstack/react-query';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import {
  CircleAlert,
  CircleCheck,
  LoaderCircle,
  RotateCw,
  Server,
  ServerCog,
} from 'lucide-react-native';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { serviceMark } from '@/features/services/serviceMark';

import { checkServer, type ServerCheckFailure } from './checkServer';
import { useServerAddress } from './ServerAddressProvider';
import { suggestedAddress } from './suggestedAddress';

const failureKeys = {
  invalid_address: 'server.result.invalidAddress',
  unreachable: 'server.result.unreachable',
  timeout: 'server.result.timeout',
  not_area: 'server.result.notArea',
  incompatible: 'server.result.incompatible',
} as const satisfies Record<ServerCheckFailure, string>;

/** Each moment of the check has its colour and its icon; the words say it too. */
const looks = {
  idle: { color: 'curacao', icon: ServerCog },
  checking: { color: 'mandarine', icon: LoaderCircle },
  found: { color: 'pistache', icon: CircleCheck },
  failed: { color: 'grenadine', icon: CircleAlert },
} as const;

/**
 * Screen where the user enters the server address. The address is checked, saved only when the
 * check passes, then the user continues to the app. At first launch the suggested address, if the
 * app was built with one, is checked at once.
 */
export function ServerScreen() {
  const { t, i18n } = useTranslation();
  const { colors } = useTheme();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const saved = useServerAddress();
  const [address, setAddress] = useState(saved.address ?? suggestedAddress);
  const isOpen = useRef(true);
  useEffect(() => {
    isOpen.current = true;
    return () => {
      isOpen.current = false;
    };
  }, []);
  const check = useMutation({
    mutationFn: async (input: string) => {
      const result = await checkServer(input);
      // Leaving the screen gives up the change, which would log the user out.
      if (result.ok && isOpen.current) {
        await saved.setAddress(result.address);
      }
      return result;
    },
  });
  const result = check.data;
  const phase = check.isPending ? 'checking' : !result ? 'idle' : result.ok ? 'found' : 'failed';
  const { color, icon } = looks[phase];
  const badge = <StatusBadge kind="ink" icon={icon} label={t(`server.state.${phase}`)} />;
  const submit = () => check.mutate(address);
  const checkSuggested = () => {
    setAddress(suggestedAddress);
    check.mutate(suggestedAddress);
  };

  // Once, at first launch: the address is still in the field if the check fails.
  const start = useRef(saved.address === null && suggestedAddress !== '' ? submit : undefined);
  useEffect(() => {
    start.current?.();
    start.current = undefined;
  }, []);

  const language = i18n.language === 'fr' ? 'fr' : 'en';
  const services = result?.ok
    ? result.services.map(({ id, name }) => ({
        ...serviceMark(id, name[language]),
        name: name[language],
        color: 'orgeat' as const,
      }))
    : [];
  const summary = t(services.length === 1 ? 'server.found.one' : 'server.found.other', {
    count: services.length,
  });
  useEffect(() => {
    if (phase === 'found') AccessibilityInfo.announceForAccessibility(summary);
  }, [phase, summary]);

  return (
    <HeroPanel
      color={color}
      topInset={insets.top + space['2']}
      bottomInset={insets.bottom + space['5']}
      sideInset={Math.max(insets.left, insets.right)}
      header={
        <>
          {/* The colour behind the system bar is light in both themes. */}
          <StatusBar style="dark" />
          {router.canGoBack() ? (
            <AppBar
              onBack={() => router.back()}
              backLabel={t('server.back.default')}
              trailing={badge}
            />
          ) : (
            <View
              style={{
                flexDirection: 'row',
                alignItems: 'center',
                justifyContent: 'space-between',
                minHeight: 48,
              }}
            >
              <Logo />
              {badge}
            </View>
          )}
          <View style={{ marginTop: space['6'] }}>
            <ScreenTitle size="sm">{t(`server.title.${phase}`)}</ScreenTitle>
          </View>
        </>
      }
    >
      <Text variant="strong">{t('server.intro.default')}</Text>
      <TextField
        label={t('server.address.label')}
        type="url"
        autoComplete="url"
        icon={Server}
        value={address}
        onChange={(value) => {
          setAddress(value);
          check.reset();
        }}
        onSubmit={submit}
        returnKey="go"
        // A check that passes saves its address: the field must still show that one.
        isReadOnly={check.isPending}
        {...(phase === 'idle' && { hint: t('server.address.hint') })}
        {...(phase === 'checking' && { hint: t('server.check.contacting', { address }) })}
        {...(result && !result.ok && { error: t(failureKeys[result.reason]) })}
        {...((phase === 'checking' || phase === 'found') && {
          action: (
            <View style={{ width: 44, alignItems: 'center', justifyContent: 'center' }}>
              {phase === 'checking' ? (
                <Spinner label={t('server.check.loading')} />
              ) : (
                <Icon icon={CircleCheck} color={colors.success} />
              )}
            </View>
          ),
        })}
      />
      {result?.ok ? (
        <>
          {result.degraded ? (
            <Notice
              kind="warning"
              title={t('server.result.degraded', { address: result.address })}
            />
          ) : null}
          <ServerSummary title={summary} services={services} />
        </>
      ) : null}
      <View style={{ flex: 1 }} />
      {phase === 'found' ? (
        <Button
          label={t('server.continue.default')}
          isFullWidth
          onPress={() => (router.canGoBack() ? router.back() : router.replace('/'))}
        />
      ) : (
        <Button
          label={t(phase === 'failed' ? 'server.check.retry' : 'server.check.default')}
          {...(phase === 'failed' && { icon: RotateCw })}
          isFullWidth
          isPending={check.isPending}
          pendingLabel={t('server.check.loading')}
          onPress={submit}
        />
      )}
      {phase === 'failed' && suggestedAddress !== '' && address !== suggestedAddress ? (
        <View style={{ alignItems: 'center' }}>
          <Link href={suggestedAddress} onPress={checkSuggested}>
            {t('server.suggested.default')}
          </Link>
        </View>
      ) : null}
    </HeroPanel>
  );
}
