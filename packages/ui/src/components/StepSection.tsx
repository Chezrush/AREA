import { type ReactNode, useId } from 'react';
import { ServiceDrop } from './ServiceDrop';
import type { Tone } from './tones';

const states = {
  done: 'pistache',
  current: 'mandarine',
  error: 'grenadine',
  upcoming: 'off',
} as const satisfies Record<string, Tone>;

/** Props of {@link StepSection}. */
export interface StepSectionProps {
  number: number;
  title: string;
  state: keyof typeof states;
  /** The state in words, such as "done", read after the title. */
  stateLabel: string;
  /** Written between the title and the state, when read aloud. "," by default. */
  separator?: string;
  children: ReactNode;
}

/** A numbered part of a task done in order, such as an installation. */
export function StepSection({
  number,
  title,
  state,
  stateLabel,
  separator = ',',
  children,
}: StepSectionProps) {
  const id = useId();
  return (
    <section
      aria-labelledby={id}
      {...(state === 'current' && { 'aria-current': 'step' })}
      className="flex min-w-0 flex-col gap-4 rounded-[34px] bg-surface px-[26px] py-5 text-ink"
    >
      <div className="flex items-center gap-3">
        <ServiceDrop mark={String(number)} color={states[state]} size="sm" />
        <h2 id={id} className="type-title-2 [overflow-wrap:anywhere]">
          {title}
          <span className="sr-only">
            {separator} {stateLabel}
          </span>
        </h2>
      </div>
      {children}
    </section>
  );
}
