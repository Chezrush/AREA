import { AppBar, Button, FormMessage, Link, ScreenTitle, TextField } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useRouter } from 'expo-router';
import { Link2, Lock } from 'lucide-react-native';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { Screen } from '@/components/Screen';
import { errorMessage } from '@/i18n/errorMessage';

import type { CredentialsErrors } from './auth';
import { resetPassword, resetTokenOf } from './passwordReset';
import { useSession } from './SessionProvider';

const DEAD_LINK = 'auth.invalid_reset_token';

/**
 * Chooses a new password with the link of the email, pasted here: that link opens the web client,
 * which the user can also use.
 */
export function ResetPasswordScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { api } = useSession();
  const [link, setLink] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<CredentialsErrors & { link?: string }>({});
  const [isDone, setDone] = useState(false);
  const [isPending, setPending] = useState(false);
  const isDead = errors.form === DEAD_LINK;

  const submit = async () => {
    if (isPending) return;
    const token = resetTokenOf(link);
    if (!token) {
      setErrors({ link: link.trim() ? 'validation.format' : 'validation.required' });
      return;
    }
    setErrors({});
    setPending(true);
    const result = api
      ? await resetPassword(api, token, password)
      : { ok: false as const, errors: { form: 'unknown.default' } };
    setPending(false);
    if (result.ok) setDone(true);
    else setErrors(result.errors);
  };

  return (
    <Screen>
      <AppBar
        onBack={() => (router.canGoBack() ? router.back() : router.replace('/login'))}
        backLabel={t('server.back.default')}
      />
      <ScreenTitle size="sm">{t('resetPassword.title.default')}</ScreenTitle>
      {isDone ? (
        <>
          <FormMessage kind="success">{t('resetPassword.done.default')}</FormMessage>
          <Button
            label={t('login.submit.default')}
            isFullWidth
            onPress={() => router.dismissTo('/login')}
          />
        </>
      ) : (
        <View style={{ gap: space['4'] }}>
          {errors.form ? <FormMessage>{errorMessage(t, errors.form)}</FormMessage> : null}
          {isDead ? (
            <Link href="/forgot-password" onPress={() => router.dismissTo('/forgot-password')}>
              {t('resetPassword.again.default')}
            </Link>
          ) : null}
          <TextField
            label={t('resetPassword.link.label')}
            hint={t('resetPassword.link.hint')}
            type="url"
            icon={Link2}
            autoComplete="off"
            value={link}
            onChange={setLink}
            returnKey="next"
            {...(errors.link && { error: errorMessage(t, errors.link) })}
          />
          <TextField
            label={t('resetPassword.password.label')}
            hint={t('fields.password.hint')}
            type="password"
            icon={Lock}
            autoComplete="new-password"
            value={password}
            onChange={setPassword}
            onSubmit={() => void submit()}
            returnKey="go"
            {...(errors.password && { error: errorMessage(t, errors.password, 'password') })}
          />
          <Button
            label={t('resetPassword.submit.default')}
            isFullWidth
            isPending={isPending}
            pendingLabel={t('resetPassword.submit.pending')}
            onPress={() => void submit()}
          />
        </View>
      )}
    </Screen>
  );
}
