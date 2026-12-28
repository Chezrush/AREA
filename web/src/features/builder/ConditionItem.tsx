import type { Schema } from '@area/api-client';
import { ServiceDrop, ToolButton } from '@area/ui';
import { Split, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { AddReaction } from '@/features/builder/AddReaction';
import { ConditionForm } from '@/features/builder/ConditionForm';
import type { Condition, Draft } from '@/features/builder/draft';
import { ReactionItems } from '@/features/builder/ReactionItems';
import { StepCard } from '@/features/builder/StepCard';
import type { ErrorOf } from '@/features/builder/saveErrors';
import type { DraftEditor } from '@/features/builder/useDraftEditor';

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
    <li className="flex flex-col items-center">
      <StepCard
        id={condition.id}
        title={t('builder.condition.default')}
        mark={<ServiceDrop mark="" icon={Split} color="litchi" />}
        actions={
          <ToolButton
            icon={Trash2}
            label={t('builder.condition.remove')}
            onPress={editor.removeCondition}
          />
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
      <div className="grid w-full gap-5 pt-5 min-[900px]:grid-cols-2">
        {(['yes', 'no'] as const).map((branch) => (
          <section
            key={branch}
            className="flex min-w-0 flex-col items-center"
            aria-labelledby={`branch-${branch}`}
          >
            <h2
              id={`branch-${branch}`}
              className="relative z-[2] rounded-full bg-ink px-4 pt-2 pb-[9px] font-poster text-[1.35rem] leading-none font-black text-ground [font-stretch:70%]"
            >
              {t(`builder.branch.${branch}`)}
            </h2>
            <AddReaction
              label={t('builder.add.first', { step: t(`builder.branch.${branch}`) })}
              isLast={condition[branch].length === 0}
              onPress={() => editor.add(branch, 0)}
            />
            {condition[branch].length > 0 && (
              <ol className="w-full">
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
