import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { Button } from '@/components/Button';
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
import type { ErrorOf } from '@/features/builder/saveErrors';
import { reactionName } from '@/features/builder/stepName';
import type { DraftEditor } from '@/features/builder/useDraftEditor';
import styles from '@/features/builder/WorkflowSteps.module.css';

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
      <li key={id} className={styles.step}>
        <StepCard
          id={id}
          title={step}
          level={list === 'main' ? 2 : 3}
          actions={
            <>
              {index > 0 && (
                <Button
                  id={`up-${id}`}
                  variant="secondary"
                  aria-label={t('builder.up.label', { step })}
                  onPress={() => editor.move(list, index, index - 1)}
                >
                  {t('builder.up.default')}
                </Button>
              )}
              {!isLast && (
                <Button
                  id={`down-${id}`}
                  variant="secondary"
                  aria-label={t('builder.down.label', { step })}
                  onPress={() => editor.move(list, index, index + 1)}
                >
                  {t('builder.down.default')}
                </Button>
              )}
              <Button
                variant="secondary"
                aria-label={t('builder.remove.label', { step })}
                onPress={() => editor.remove(list, index)}
              >
                {t('builder.remove.default')}
              </Button>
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
