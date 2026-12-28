import type { Schema } from '@area/api-client';
import { Button } from '@area/ui';
import { Split } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { AddReaction } from '@/features/builder/AddReaction';
import { ConditionItem } from '@/features/builder/ConditionItem';
import { chooseComponent, type Draft, setParam } from '@/features/builder/draft';
import { ReactionItems } from '@/features/builder/ReactionItems';
import { StepCard } from '@/features/builder/StepCard';
import { StepForm } from '@/features/builder/StepForm';
import { StepMark } from '@/features/builder/StepMark';
import type { ErrorOf } from '@/features/builder/saveErrors';
import { useDraftEditor } from '@/features/builder/useDraftEditor';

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
    <div className="relative flex flex-col gap-4 rounded-block border border-line bg-[radial-gradient(var(--area-dot)_1.6px,transparent_1.8px)] bg-[length:22px_22px] px-4 py-6">
      <ol>
        <li className="flex flex-col items-center">
          <StepCard
            id="trigger"
            title={t('builder.trigger.default')}
            mark={<StepMark services={services} step={trigger} />}
          >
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
        <div className="flex justify-center">
          <Button
            variant="soft"
            size="sm"
            icon={Split}
            label={t('builder.condition.add')}
            onPress={editor.addCondition}
          />
        </div>
      )}
      <div role="status" className="sr-only">
        {/* The key makes screen readers read the same message twice in a row. */}
        <p key={editor.change.count}>{editor.change.message}</p>
      </div>
    </div>
  );
}
