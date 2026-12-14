import type { Schema } from '@area/api-client';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import styles from '@/features/builder/BuilderForm.module.css';
import { type Draft, EMPTY_DRAFT } from '@/features/builder/draft';
import { type ErrorOf, fieldValue, locateErrors } from '@/features/builder/saveErrors';
import { toGraph } from '@/features/builder/toGraph';
import { useSaveWorkflow } from '@/features/builder/useSaveWorkflow';
import { WorkflowSteps } from '@/features/builder/WorkflowSteps';
import { errorMessage } from '@/i18n/errorMessage';

const FIELD_IN_ERROR =
  'input[aria-invalid="true"], textarea[aria-invalid="true"], [data-invalid] > button';

interface BuilderFormProps {
  services: Schema<'Service'>[];
}

/** Name and steps of a new workflow, with the button that saves it and the errors of the server. */
export function BuilderForm({ services }: BuilderFormProps) {
  const { t } = useTranslation();
  const [draft, setDraft] = useState<Draft>(EMPTY_DRAFT);
  const { mutate, error, variables: sent, isPending, isSuccess } = useSaveWorkflow(services);
  const form = useRef<HTMLDivElement>(null);
  const saved = useRef<HTMLParagraphElement>(null);

  useEffect(() => {
    if (error) form.current?.querySelector<HTMLElement>(FIELD_IN_ERROR)?.focus();
  }, [error]);

  useEffect(() => {
    if (isSuccess) saved.current?.focus();
  }, [isSuccess]);

  const errors = error && sent && locateErrors(error.fields, toGraph(sent, services));
  const errorOf: ErrorOf = (field) => {
    const code = errors?.fields[field];
    if (!code || !sent || fieldValue(draft, field) !== fieldValue(sent, field)) return undefined;
    return errorMessage(t, code);
  };

  return (
    <div ref={form} className={styles.form}>
      {isSuccess && (
        <p ref={saved} tabIndex={-1} className={styles.saved}>
          {t('builder.save.success', { name: sent.name.trim() })}
        </p>
      )}
      <div className={styles.name}>
        <TextField
          isRequired
          label={t('builder.name.label')}
          error={errorOf('name')}
          value={draft.name}
          onChange={(name) => setDraft({ ...draft, name })}
        />
      </div>
      <WorkflowSteps services={services} draft={draft} errorOf={errorOf} onChange={setDraft} />
      {error && (
        <Alert>
          {errorMessage(t, error.code)}
          {errors?.others.map((code) => (
            <div key={code}>
              {/* The only thing the graph itself can miss is a reaction. */}
              {code === 'validation.required'
                ? t('builder.save.noReaction')
                : errorMessage(t, code)}
            </div>
          ))}
        </Alert>
      )}
      <div>
        <Button
          isPending={isPending}
          pendingLabel={t('builder.save.pending')}
          onPress={() => mutate(draft, { onSuccess: () => setDraft(EMPTY_DRAFT) })}
        >
          {t('builder.save.default')}
        </Button>
      </div>
    </div>
  );
}
