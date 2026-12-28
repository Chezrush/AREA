import type { Schema } from '@area/api-client';
import { Select, TextField } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { type Condition, type Draft, updateCondition } from '@/features/builder/draft';
import { outputGroups } from '@/features/builder/outputGroups';
import type { ErrorOf } from '@/features/builder/saveErrors';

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
  const groups = outputGroups(t, services, draft, condition.id);
  // The step that published the value may have changed since the user picked it.
  const isOffered = groups.some(({ options }) => options.some(({ id }) => id === condition.value));

  return (
    <>
      <Select
        isRequired
        requiredLabel={t('select.required.default')}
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
        requiredLabel={t('select.required.default')}
        label={t('builder.condition.operator')}
        placeholder={t('builder.condition.operator')}
        error={errorOf(`${condition.id}/condition/operator`)}
        options={OPERATORS.map((id) => ({ id, label: t(`builder.operator.${id}`) }))}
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
