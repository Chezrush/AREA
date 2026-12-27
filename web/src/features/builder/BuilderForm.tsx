import type { Schema } from '@area/api-client';
import { Button, Notice, TextField } from '@area/ui';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';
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
  const { mutate, error, variables: sent, isPending } = useSaveWorkflow(services);
  const form = useRef<HTMLDivElement>(null);
  const navigate = useNavigate();

  useEffect(() => {
    if (error) form.current?.querySelector<HTMLElement>(FIELD_IN_ERROR)?.focus();
  }, [error]);

  const errors = error && sent && locateErrors(error.fields, toGraph(sent, services));
  const errorOf: ErrorOf = (field) => {
    const code = errors?.fields[field];
    if (!code || !sent || fieldValue(draft, field) !== fieldValue(sent, field)) return undefined;
    return errorMessage(t, code);
  };

  /** The graph itself can only miss a reaction or be too large. */
  function graphError(code: string) {
    if (code === 'validation.required') return t('builder.save.noReaction');
    if (code === 'validation.too_long') return t('builder.save.tooLarge');
    return errorMessage(t, code);
  }

  function save() {
    mutate(draft, {
      onSuccess: ({ name }) => navigate('/workflows', { state: { saved: name } }),
    });
  }

  return (
    <div ref={form} className="flex min-w-0 flex-col gap-5">
      <div className="max-w-[28rem]">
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
        <Notice
          kind="danger"
          title={errorMessage(t, error.code)}
          {...(errors &&
            errors.others.length > 0 && { body: errors.others.map(graphError).join(' ') })}
        />
      )}
      <div>
        <Button
          label={t('builder.save.default')}
          isPending={isPending}
          pendingLabel={t('builder.save.pending')}
          onPress={save}
        />
      </div>
    </div>
  );
}
