import type { Schema } from '@area/api-client';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '@/components/Button';
import { AddReaction } from '@/features/builder/AddReaction';
import {
  chooseComponent,
  type Draft,
  insertReaction,
  moveReaction,
  removeReaction,
  type Step,
  setParam,
} from '@/features/builder/draft';
import { StepCard } from '@/features/builder/StepCard';
import { StepForm } from '@/features/builder/StepForm';
import styles from '@/features/builder/WorkflowSteps.module.css';

interface WorkflowStepsProps {
  services: Schema<'Service'>[];
  draft: Draft;
  onChange: (draft: Draft) => void;
}

/** Steps of a workflow, from the trigger to the last reaction, drawn as a flow. */
export function WorkflowSteps({ services, draft, onChange }: WorkflowStepsProps) {
  const { t } = useTranslation();
  const [change, setChange] = useState({ count: 0, message: '' });
  const nextFocus = useRef<string[]>([]);
  const { reactions } = draft;

  // A step that moves or goes away loses focus: the first target that exists gets it back.
  useEffect(() => {
    if (change.count === 0) return;
    const targets = nextFocus.current.map((id) => document.getElementById(id));
    targets.find((target) => target !== null)?.focus();
  }, [change.count]);

  function apply(next: Draft, message: string, ...focus: string[]) {
    nextFocus.current = focus;
    setChange(({ count }) => ({ count: count + 1, message }));
    onChange(next);
  }

  function add(index: number) {
    const message = t('builder.announce.added', { position: index + 1 });
    apply(insertReaction(draft, index), message, `step-${draft.nextId}`);
  }

  function move({ id }: Step, index: number, button: 'up' | 'down') {
    const other = button === 'up' ? 'down' : 'up';
    const message = t('builder.announce.moved', { position: index + 1 });
    apply(moveReaction(draft, id, index), message, `${button}-${id}`, `${other}-${id}`);
  }

  function remove({ id }: Step, index: number) {
    const neighbour = reactions[index + 1] ?? reactions[index - 1];
    const message = t('builder.announce.removed', { position: index + 1 });
    apply(removeReaction(draft, id), message, `step-${neighbour?.id ?? 'trigger'}`);
  }

  return (
    <div className={styles.canvas}>
      <ol className={styles.steps}>
        <li className={styles.step}>
          <StepCard id="trigger" title={t('builder.trigger.default')}>
            <StepForm
              kind="actions"
              services={services}
              step={draft.trigger}
              label={t('builder.trigger.label')}
              placeholder={t('builder.trigger.placeholder')}
              onChoose={(component) => onChange(chooseComponent(draft, 'trigger', component))}
              onParam={(name, value) => onChange(setParam(draft, 'trigger', name, value))}
            />
          </StepCard>
          <AddReaction index={0} isLast={reactions.length === 0} onPress={() => add(0)} />
        </li>
        {reactions.map((reaction, index) => {
          const position = index + 1;
          const isLast = position === reactions.length;
          return (
            <li key={reaction.id} className={styles.step}>
              <StepCard
                id={reaction.id}
                title={t('builder.reaction.default', { position })}
                actions={
                  <>
                    {index > 0 && (
                      <Button
                        id={`up-${reaction.id}`}
                        variant="secondary"
                        aria-label={t('builder.up.label', { position })}
                        onPress={() => move(reaction, index - 1, 'up')}
                      >
                        {t('builder.up.default')}
                      </Button>
                    )}
                    {!isLast && (
                      <Button
                        id={`down-${reaction.id}`}
                        variant="secondary"
                        aria-label={t('builder.down.label', { position })}
                        onPress={() => move(reaction, index + 1, 'down')}
                      >
                        {t('builder.down.default')}
                      </Button>
                    )}
                    <Button
                      variant="secondary"
                      aria-label={t('builder.remove.label', { position })}
                      onPress={() => remove(reaction, index)}
                    >
                      {t('builder.remove.default')}
                    </Button>
                  </>
                }
              >
                <StepForm
                  kind="reactions"
                  services={services}
                  step={reaction}
                  label={t('builder.reaction.label')}
                  placeholder={t('builder.reaction.placeholder')}
                  onChoose={(component) => onChange(chooseComponent(draft, reaction.id, component))}
                  onParam={(name, value) => onChange(setParam(draft, reaction.id, name, value))}
                />
              </StepCard>
              <AddReaction index={position} isLast={isLast} onPress={() => add(position)} />
            </li>
          );
        })}
      </ol>
      <div role="status" className={styles.hidden}>
        {/* The key makes screen readers read the same message twice in a row. */}
        <p key={change.count}>{change.message}</p>
      </div>
    </div>
  );
}
