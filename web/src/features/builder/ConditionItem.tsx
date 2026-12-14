import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { Button } from '@/components/Button';
import { AddReaction } from '@/features/builder/AddReaction';
import { ConditionForm } from '@/features/builder/ConditionForm';
import styles from '@/features/builder/ConditionItem.module.css';
import type { Condition, Draft } from '@/features/builder/draft';
import { ReactionItems } from '@/features/builder/ReactionItems';
import { StepCard } from '@/features/builder/StepCard';
import type { ErrorOf } from '@/features/builder/saveErrors';
import type { DraftEditor } from '@/features/builder/useDraftEditor';
import steps from '@/features/builder/WorkflowSteps.module.css';

interface ConditionItemProps {
  services: Schema<'Service'>[];
  draft: Draft;
  condition: Condition;
  editor: DraftEditor;
  errorOf: ErrorOf;
  onChange: (draft: Draft) => void;
}

/** Last step of the workflow: the condition, then its two branches side by side. */
export function ConditionItem({
  services,
  draft,
  condition,
  editor,
  errorOf,
  onChange,
}: ConditionItemProps) {
  const { t } = useTranslation();

  return (
    <li className={steps.step}>
      <StepCard
        id={condition.id}
        title={t('builder.condition.default')}
        actions={
          <Button variant="secondary" onPress={editor.removeCondition}>
            {t('builder.condition.remove')}
          </Button>
        }
      >
        <ConditionForm
          services={services}
          draft={draft}
          condition={condition}
          errorOf={errorOf}
          onChange={onChange}
        />
      </StepCard>
      <div className={styles.fork} />
      <div className={styles.branches}>
        {(['yes', 'no'] as const).map((branch) => (
          <section key={branch} className={styles[branch]} aria-labelledby={`branch-${branch}`}>
            <h2 id={`branch-${branch}`} className={styles.title}>
              {t(`builder.branch.${branch}`)}
            </h2>
            <AddReaction
              label={t('builder.add.first', { step: t(`builder.branch.${branch}`) })}
              isLast={condition[branch].length === 0}
              onPress={() => editor.add(branch, 0)}
            />
            {condition[branch].length > 0 && (
              <ol className={steps.steps}>
                <ReactionItems
                  services={services}
                  draft={draft}
                  list={branch}
                  editor={editor}
                  errorOf={errorOf}
                  onChange={onChange}
                />
              </ol>
            )}
          </section>
        ))}
      </div>
    </li>
  );
}
