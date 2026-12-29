import type { Schema } from '@area/api-client';
import { Button, TextField } from '@area/ui';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '@/app/ApiError';
import { useSecondStep } from '@/features/auth/accountActions';
import { errorMessage } from '@/i18n/errorMessage';

interface SecondStepFormProps {
  challenge: Schema<'SecondStepRequired'>;
  /** The challenge is over: the password has to be given again. */
  onExpired: () => void;
  onBack: () => void;
}

/** Asks for the code of the authenticator application, or for a recovery code. */
export function SecondStepForm({ challenge, onExpired, onBack }: SecondStepFormProps) {
  const { t } = useTranslation();
  const secondStep = useSecondStep();
  const [method, setMethod] = useState<Exclude<Schema<'SecondStepMethod'>, 'passkey'>>(
    challenge.methods.includes('totp') ? 'totp' : 'recovery_code',
  );
  const [code, setCode] = useState('');
  const [error, setError] = useState<string>();
  const field = useRef<HTMLInputElement>(null);
  const other = method === 'totp' ? 'recovery_code' : 'totp';

  // The field is the only thing to do on this page.
  useEffect(() => field.current?.focus(), []);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (secondStep.isPending) return;
    setError(code.trim() ? undefined : 'validation.required');
    if (!code.trim()) return field.current?.focus();
    secondStep.mutate(
      { challenge: challenge.challenge, method, code },
      {
        onError: (refusal) => {
          const reason = refusal instanceof ApiError ? refusal.code : 'unknown.default';
          if (reason === 'auth.challenge_expired') return onExpired();
          setError(reason);
          field.current?.focus();
        },
      },
    );
  };

  return (
    <form className="flex flex-col gap-[18px]" noValidate onSubmit={submit}>
      <TextField
        inputRef={field}
        value={code}
        onChange={setCode}
        isRequired
        autoComplete={method === 'totp' ? 'one-time-code' : 'off'}
        inputMode={method === 'totp' ? 'numeric' : 'text'}
        label={t(`login.secondStep.${method}.label`)}
        hint={t(`login.secondStep.${method}.hint`)}
        error={error && errorMessage(t, error)}
      />
      <Button
        type="submit"
        isFullWidth
        label={t('login.secondStep.submit.default')}
        isPending={secondStep.isPending}
        pendingLabel={t('login.secondStep.submit.pending')}
      />
      {challenge.methods.includes(other) && (
        <Button
          variant="quiet"
          label={t(`login.secondStep.${other}.use`)}
          onPress={() => {
            setMethod(other);
            setCode('');
            setError(undefined);
            field.current?.focus();
          }}
        />
      )}
      <Button variant="quiet" label={t('login.secondStep.back.default')} onPress={onBack} />
    </form>
  );
}
