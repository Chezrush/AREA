import { Button, FormMessage, Text, TextField } from '@area/ui';
import { KeyRound } from 'lucide-react';
import { type FormEvent, type Ref, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '@/app/ApiError';
import { canCreatePasskeys } from '@/features/auth/passkey';
import { checkName, refusedName } from '@/features/security/nameError';
import { useAddPasskey } from '@/features/security/passkeyActions';
import { type Guard, ReauthenticationCancelled } from '@/features/security/useReauthentication';
import { errorMessage } from '@/i18n/errorMessage';

interface AddPasskeyFormProps {
  guard: Guard;
  /** The name field, to give it the focus. */
  inputRef: Ref<HTMLInputElement | HTMLTextAreaElement>;
  /** Another guarded action is running. */
  isDisabled: boolean;
  onStart: () => void;
  onAdded: (name: string) => void;
}

/** Names a new passkey, then asks the browser to make it. */
export function AddPasskeyForm({
  guard,
  inputRef,
  isDisabled,
  onStart,
  onAdded,
}: AddPasskeyFormProps) {
  const { t } = useTranslation();
  const add = useAddPasskey(guard);
  const [name, setName] = useState('');
  const [fieldError, setFieldError] = useState<string>();
  const [formError, setFormError] = useState<string>();
  const request = useRef<AbortController>(null);

  // A request left behind must not add a passkey later.
  useEffect(() => () => request.current?.abort(), []);

  if (!canCreatePasskeys()) return <Text>{t('security.passkeys.add.unsupported')}</Text>;

  const refuse = (refusal: unknown) => {
    if (refusal instanceof ReauthenticationCancelled) return;
    if (refusal instanceof DOMException) {
      if (refusal.name === 'InvalidStateError') {
        return setFormError(t('security.passkeys.add.alreadyHere'));
      }
      if (refusal.name === 'NotAllowedError' || refusal.name === 'AbortError') {
        return setFormError(t('security.passkeys.add.cancelled'));
      }
      return setFormError(errorMessage(t, 'unknown.default'));
    }
    const nameError = refusedName(t, refusal);
    if (nameError) return setFieldError(nameError);
    setFormError(errorMessage(t, refusal instanceof ApiError ? refusal.code : 'unknown.default'));
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (add.isPending || isDisabled) return;
    const trimmed = name.trim();
    const invalid = checkName(t, trimmed);
    setFieldError(invalid);
    setFormError(undefined);
    if (invalid) return;
    onStart();
    const controller = new AbortController();
    request.current = controller;
    add.mutate(
      { name: trimmed, signal: controller.signal },
      {
        onSuccess: ({ passkey }) => {
          setName('');
          onAdded(passkey.name);
          add.reset();
        },
        onError: (refusal) => controller.signal.aborted || refuse(refusal),
      },
    );
  };

  return (
    <form className="flex flex-col items-start gap-[18px]" noValidate onSubmit={submit}>
      {formError && <FormMessage>{formError}</FormMessage>}
      <div className="w-full max-w-[420px]">
        <TextField
          inputRef={inputRef}
          value={name}
          onChange={setName}
          isRequired
          autoComplete="off"
          label={t('security.passkeys.name.label')}
          hint={t('security.passkeys.name.hint')}
          error={fieldError}
        />
      </div>
      <Button
        type="submit"
        icon={KeyRound}
        label={t('security.passkeys.add.submit')}
        isDisabled={isDisabled && !add.isPending}
        isPending={add.isPending}
        pendingLabel={t('security.passkeys.add.pending')}
      />
    </form>
  );
}
