import { Check, Circle, type LucideIcon } from 'lucide-react';
import { Fragment, type ReactNode } from 'react';
import { Icon } from './Icon';
import { tones } from './tones';

/** Where a step stands. */
export type RolloutState = 'done' | 'current' | 'todo';

/** One step of {@link RolloutSteps}. */
export interface RolloutStep {
  id: string;
  label: string;
  /** When it happened or happens, such as "Since yesterday 17:40". */
  note: string;
  state: RolloutState;
  /** Written in the drop of a step that is not done, such as "25 %". */
  mark?: string;
  /** In the drop instead of the mark. */
  icon?: LucideIcon;
}

/** Props of {@link RolloutSteps}. */
export interface RolloutStepsProps {
  /** Names the list of steps. */
  label: string;
  steps: readonly RolloutStep[];
  /** Name of each state, read by assistive technologies. */
  stateLabels: Readonly<Record<RolloutState, string>>;
  /** Draws a line between the steps. */
  hasRails?: boolean;
  /** Written above the steps, which then sit in a box of their own. */
  title?: string;
  /** What the current step means, under the steps in that box. */
  children?: ReactNode;
}

const drops: Record<RolloutState, string> = {
  done: tones.pistache,
  current: tones.mandarine,
  todo: tones.off,
};

function glyph(step: RolloutStep) {
  if (step.state === 'done') return <Icon icon={Check} />;
  if (step.icon) return <Icon icon={step.icon} />;
  return step.mark ?? <Icon icon={Circle} />;
}

/** Steps that happen one after the other, such as a progressive release or an incident. */
export function RolloutSteps({
  label,
  steps,
  stateLabels,
  hasRails = false,
  title,
  children,
}: RolloutStepsProps) {
  const list = (
    <ol aria-label={label} className="relative flex items-start overflow-x-auto pb-1 text-ink">
      {steps.map((step, index) => (
        <Fragment key={step.id}>
          {hasRails && index > 0 && (
            <li
              aria-hidden="true"
              className={`mt-[24px] h-1 min-w-[40px] max-sm:min-w-[12px] flex-1 rounded-full ${steps[index - 1]?.state === 'done' ? 'bg-pistache' : 'bg-line'}`}
            />
          )}
          <li
            {...(step.state === 'current' && { 'aria-current': 'step' })}
            className={`flex min-w-[110px] max-sm:min-w-[76px] flex-col items-center gap-[6px] text-center ${hasRails ? '' : 'flex-1'}`}
          >
            <span
              aria-hidden="true"
              className={`${drops[step.state]} flex size-[52px] items-center justify-center rounded-full bg-(--tone) font-web text-[0.875rem] leading-none font-extrabold text-(--tone-ink) shadow-[0_3px_0_var(--tone-side)]`}
            >
              {glyph(step)}
            </span>
            <span className="type-body-strong">{step.label}</span>
            <span className="sr-only">{stateLabels[step.state]}</span>
            <span className="type-caption text-ink-2">{step.note}</span>
          </li>
        </Fragment>
      ))}
    </ol>
  );
  if (title === undefined && children === undefined) return list;
  return (
    <div className="flex flex-col gap-[14px] rounded-[22px] bg-s2 p-[18px] text-ink">
      {title !== undefined && <p className="type-caption font-bold text-ink-2">{title}</p>}
      {list}
      {children !== undefined && <div className="type-label">{children}</div>}
    </div>
  );
}
