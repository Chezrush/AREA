import type { Schema } from '@area/api-client';
import { ToolButton } from '@area/ui';
import { ArrowDown, ArrowUp, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { AddReaction } from '@/features/builder/AddReaction';
import {
  chooseComponent,
  type Draft,
  type ListName,
  reactionsOf,
  setParam,
} from '@/features/builder/draft';
import { StepCard } from '@/features/builder/StepCard';
import { StepForm } from '@/features/builder/StepForm';
import { StepMark } from '@/features/builder/StepMark';
import type { ErrorOf } from '@/features/builder/saveErrors';
import { reactionName } from '@/features/builder/stepName';
import type { DraftEditor } from '@/features/builder/useDraftEditor';

interface ReactionItemsProps {
  services: Schema<'Service'>[];
  draft: Draft;
  list: ListName;
  editor: DraftEditor;
  errorOf: ErrorOf;
  onChange: (draft: Draft) => void;
}

/** Items of a list of reactions, each followed by the button that adds one after it. */
export function ReactionItems({
  services,
  draft,
  list,
  editor,
  errorOf,
  onChange,
}: ReactionItemsProps) {
  const { t } = useTranslation();
  const reactions = reactionsOf(draft, list);

  return reactions.map((reaction, index) => {
    const { id } = reaction;
    const step = reactionName(t, list, index);
    const isLast = index === reactions.length - 1;
    return (
      <li key={id} className="flex flex-col items-center">
        <StepCard
          id={id}
          title={step}
          mark={<StepMark services={services} step={reaction} />}
          level={list === 'main' ? 2 : 3}
          actions={
            <>
              {index > 0 && (
                <ToolButton
                  id={`up-${id}`}
                  icon={ArrowUp}
                  label={t('builder.up.default')}
                  context={step}
                  onPress={() => editor.move(list, index, index - 1)}
                />
              )}
              {!isLast && (
                <ToolButton
                  id={`down-${id}`}
                  icon={ArrowDown}
                  label={t('builder.down.default')}
                  context={step}
                  onPress={() => editor.move(list, index, index + 1)}
                />
              )}
              <ToolButton
                icon={Trash2}
                label={t('builder.remove.default')}
                context={step}
                onPress={() => editor.remove(list, index)}
              />
            </>
          }
        >
          <StepForm
            kind="reactions"
            services={services}
            draft={draft}
            step={reaction}
            errorOf={errorOf}
            label={t('builder.reaction.label')}
            placeholder={t('builder.reaction.placeholder')}
            onChoose={(component) => onChange(chooseComponent(draft, id, component))}
            onParam={(name, value) => onChange(setParam(draft, id, name, value))}
          />
        </StepCard>
        <AddReaction
          label={t('builder.add.after', { step })}
          isLast={isLast && !(list === 'main' && draft.condition)}
          onPress={() => editor.add(list, index + 1)}
        />
      </li>
    );
  });
}
