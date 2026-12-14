import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { Select } from '@/components/Select';
import { TextField } from '@/components/TextField';
import { outputsOf } from '@/features/builder/catalogue';
import { type Condition, type Draft, stepsBefore, updateCondition } from '@/features/builder/draft';
import type { ErrorOf } from '@/features/builder/saveErrors';
import { reactionName } from '@/features/builder/stepName';

const OPERATORS = ['equals', 'contains', 'gt', 'lt', 'exists'] as const;

interface ConditionFormProps {
  services: Schema<'Service'>[];
  draft: Draft;
  condition: Condition;
  errorOf: ErrorOf;
  onChange: (draft: Draft) => void;
}

/** What the condition tests: data of an earlier step, an operator and a value to compare to. */
export function ConditionForm({
  services,
  draft,
  condition,
  errorOf,
  onChange,
}: ConditionFormProps) {
  const { t } = useTranslation();
  const groups = stepsBefore(draft, condition.id)
    .map((step, index) => ({
      id: step.id,
      name: index === 0 ? t('builder.trigger.default') : reactionName(t, 'main', index - 1),
      options: outputsOf(services, step).map(({ key, reference }) => ({
        id: reference,
        name: key,
      })),
    }))
    .filter(({ options }) => options.length > 0);
  // The step that published the value may have changed since the user picked it.
  const isOffered = groups.some(({ options }) => options.some(({ id }) => id === condition.value));

  return (
    <>
      <Select
        isRequired
        label={t('builder.condition.value')}
        error={errorOf(`${condition.id}/condition/value`)}
        placeholder={t(
          groups.length > 0 ? 'builder.condition.placeholder' : 'builder.condition.noValue',
        )}
        groups={groups}
        value={isOffered ? condition.value : null}
        onChange={(value) => onChange(updateCondition(draft, { value }))}
      />
      <Select
        isRequired
        label={t('builder.condition.operator')}
        error={errorOf(`${condition.id}/condition/operator`)}
        options={OPERATORS.map((id) => ({ id, name: t(`builder.operator.${id}`) }))}
        value={condition.operator}
        onChange={(id) => {
          const operator = OPERATORS.find((known) => known === id);
          if (operator) onChange(updateCondition(draft, { operator }));
        }}
      />
      {condition.operator !== 'exists' && (
        <TextField
          isRequired
          label={t('builder.condition.compareTo')}
          error={errorOf(`${condition.id}/condition/compareTo`)}
          value={condition.compareTo}
          onChange={(compareTo) => onChange(updateCondition(draft, { compareTo }))}
        />
      )}
    </>
  );
}
