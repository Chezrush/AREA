import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { AddButton } from '@/features/builder/AddButton';
import { AddReaction } from '@/features/builder/AddReaction';
import { ConditionItem } from '@/features/builder/ConditionItem';
import { chooseComponent, type Draft, setParam } from '@/features/builder/draft';
import { ReactionItems } from '@/features/builder/ReactionItems';
import { StepCard } from '@/features/builder/StepCard';
import { StepForm } from '@/features/builder/StepForm';
import type { ErrorOf } from '@/features/builder/saveErrors';
import { useDraftEditor } from '@/features/builder/useDraftEditor';
import styles from '@/features/builder/WorkflowSteps.module.css';

interface WorkflowStepsProps {
  services: Schema<'Service'>[];
  draft: Draft;
  errorOf: ErrorOf;
  onChange: (draft: Draft) => void;
}

/** Steps of a workflow, from the trigger to the last reaction, drawn as a flow. */
export function WorkflowSteps({ services, draft, errorOf, onChange }: WorkflowStepsProps) {
  const { t } = useTranslation();
  const editor = useDraftEditor(draft, onChange);
  const { trigger, reactions, condition } = draft;

  return (
    <div className={styles.canvas}>
      <ol className={styles.steps}>
        <li className={styles.step}>
          <StepCard id="trigger" title={t('builder.trigger.default')}>
            <StepForm
              kind="actions"
              services={services}
              draft={draft}
              step={trigger}
              errorOf={errorOf}
              label={t('builder.trigger.label')}
              placeholder={t('builder.trigger.placeholder')}
              onChoose={(component) => onChange(chooseComponent(draft, 'trigger', component))}
              onParam={(name, value) => onChange(setParam(draft, 'trigger', name, value))}
            />
          </StepCard>
          <AddReaction
            label={t('builder.add.after', { step: t('builder.trigger.default') })}
            isLast={reactions.length === 0 && !condition}
            onPress={() => editor.add('main', 0)}
          />
        </li>
        <ReactionItems
          services={services}
          draft={draft}
          list="main"
          editor={editor}
          errorOf={errorOf}
          onChange={onChange}
        />
        {condition && (
          <ConditionItem
            services={services}
            draft={draft}
            condition={condition}
            editor={editor}
            errorOf={errorOf}
            onChange={onChange}
          />
        )}
      </ol>
      {!condition && (
        <div className={styles.end}>
          <AddButton onPress={editor.addCondition}>{t('builder.condition.add')}</AddButton>
        </div>
      )}
      <div role="status" className={styles.hidden}>
        {/* The key makes screen readers read the same message twice in a row. */}
        <p key={editor.change.count}>{editor.change.message}</p>
      </div>
    </div>
  );
}
