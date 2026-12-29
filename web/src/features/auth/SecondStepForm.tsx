import type { Schema } from '@area/api-client';
import { Button, FormMessage, Text, TextField } from '@area/ui';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '@/app/ApiError';
import { usePasskeySecondStep, useSecondStep } from '@/features/auth/accountActions';
import { canUsePasskeys } from '@/features/auth/passkey';
import { errorMessage } from '@/i18n/errorMessage';

type Method = Schema<'SecondStepMethod'>;

/** In the order of preference. */
const METHODS: Method[] = ['totp', 'passkey', 'recovery_code'];

interface SecondStepFormProps {
  challenge: Schema<'SecondStepRequired'>;
  /** The challenge is over: the password has to be given again. */
  onExpired: () => void;
  onBack: () => void;
}

/** Asks for a code of the authenticator application, a passkey or a recovery code. */
export function SecondStepForm({ challenge, onExpired, onBack }: SecondStepFormProps) {
  const { t } = useTranslation();
  const secondStep = useSecondStep();
  const passkey = usePasskeySecondStep();
  // A browser without WebAuthn is not offered what it cannot do.
  const [hasPasskeys] = useState(canUsePasskeys);
  const offered = METHODS.filter(
    (name) => challenge.methods.includes(name) && (name !== 'passkey' || hasPasskeys),
  );
  const isPasskeyHidden = !hasPasskeys && challenge.methods.includes('passkey');
  const [method, setMethod] = useState<Method>(offered[0] ?? 'recovery_code');
  const [code, setCode] = useState('');
  const [error, setError] = useState<string>();
  const form = useRef<HTMLFormElement>(null);
  const field = useRef<HTMLInputElement>(null);
  const request = useRef<AbortController>(null);
  const notice = useRef<HTMLDivElement>(null);

  // A passkey request left behind, by leaving the page or changing method, must not sign in later.
  useEffect(() => () => request.current?.abort(), []);

  // The field, or else the passkey button, or else the way back, is what there is to do here.
  useEffect(() => {
    if (notice.current) notice.current.querySelector('button')?.focus();
    else if (method !== 'passkey') field.current?.focus();
    else form.current?.querySelector<HTMLButtonElement>('button[type="submit"]')?.focus();
  }, [method]);

  const refuse = (refusal: unknown) => {
    if (refusal instanceof ApiError && refusal.code === 'auth.challenge_expired')
      return onExpired();
    if (method !== 'passkey') {
      setError(errorMessage(t, refusal instanceof ApiError ? refusal.code : 'unknown.default'));
      return field.current?.focus();
    }
    if (refusal instanceof DOMException) return setError(t('login.secondStep.passkey.cancelled'));
    if (!(refusal instanceof ApiError)) return setError(errorMessage(t, 'unknown.default'));
    setError(
      refusal.code === 'auth.invalid_second_step'
        ? t('login.secondStep.passkey.refused')
        : errorMessage(t, refusal.code),
    );
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (secondStep.isPending || passkey.isPending) return;
    setError(undefined);
    if (method === 'passkey') {
      const controller = new AbortController();
      request.current = controller;
      return passkey.mutate(
        { challenge: challenge.challenge, signal: controller.signal },
        { onError: (refusal) => controller.signal.aborted || refuse(refusal) },
      );
    }
    if (!code.trim()) {
      setError(errorMessage(t, 'validation.required'));
      return field.current?.focus();
    }
    secondStep.mutate({ challenge: challenge.challenge, method, code }, { onError: refuse });
  };

  // The passkey was the only method of the account.
  if (isPasskeyHidden && offered.length === 0) {
    return (
      <div ref={notice} className="flex flex-col gap-[18px]">
        <FormMessage>{t('login.secondStep.passkey.unsupported')}</FormMessage>
        <Button variant="quiet" label={t('login.secondStep.back.default')} onPress={onBack} />
      </div>
    );
  }

  return (
    <form ref={form} className="flex flex-col gap-[18px]" noValidate onSubmit={submit}>
      {isPasskeyHidden && <Text>{t('login.secondStep.passkey.unsupported')}</Text>}
      {method === 'passkey' ? (
        <>
          {error && <FormMessage>{error}</FormMessage>}
          <Text>{t('login.secondStep.passkey.hint')}</Text>
          <Button
            type="submit"
            isFullWidth
            label={t('login.secondStep.passkey.submit.default')}
            isPending={passkey.isPending}
            pendingLabel={t('login.secondStep.passkey.submit.pending')}
          />
        </>
      ) : (
        <>
          <TextField
            inputRef={field}
            value={code}
            onChange={setCode}
            isRequired
            autoComplete={method === 'totp' ? 'one-time-code' : 'off'}
            inputMode={method === 'totp' ? 'numeric' : 'text'}
            label={t(`login.secondStep.${method}.label`)}
            hint={t(`login.secondStep.${method}.hint`)}
            error={error}
          />
          <Button
            type="submit"
            isFullWidth
            label={t('login.secondStep.submit.default')}
            isPending={secondStep.isPending}
            pendingLabel={t('login.secondStep.submit.pending')}
          />
        </>
      )}
      {offered
        .filter((name) => name !== method)
        .map((name) => (
          <Button
            key={name}
            variant="quiet"
            label={t(`login.secondStep.${name}.use`)}
            onPress={() => {
              request.current?.abort();
              setMethod(name);
              setCode('');
              setError(undefined);
            }}
          />
        ))}
      <Button variant="quiet" label={t('login.secondStep.back.default')} onPress={onBack} />
    </form>
  );
}
