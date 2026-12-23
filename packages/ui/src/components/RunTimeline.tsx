import type { ReactNode } from 'react';
import { type RunState, runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';

/** One step of a {@link RunTimeline}. */
export interface TimelineStep {
  id: string;
  title: string;
  state: RunState;
  /** The word for the state. */
  stateLabel: string;
  time?: string;
  /** Such as the error message or the values produced. */
  detail?: ReactNode;
}

/** Props of {@link RunTimeline}. */
export interface RunTimelineProps {
  /** Names the list. */
  label: string;
  steps: readonly TimelineStep[];
}

/** What happened during one run, step by step. */
export function RunTimeline({ label, steps }: RunTimelineProps) {
  return (
    <ol aria-label={label} className="flex flex-col text-ink">
      {steps.map((step) => (
        <li key={step.id} className="group flex gap-3">
          <span aria-hidden="true" className="flex flex-col items-center">
            <span className="mt-2 size-3 shrink-0 rounded-full border-2 border-edge" />
            <span className="w-[2px] flex-1 bg-line group-last:hidden" />
          </span>
          <div className="flex min-w-0 flex-1 flex-col items-start gap-2 pb-5">
            <div className="flex flex-wrap items-center gap-3">
              <span className="type-body-strong">{step.title}</span>
              <StatusBadge {...runStatus[step.state]} label={step.stateLabel} />
              {step.time !== undefined && (
                <span className="type-caption text-ink-2">{step.time}</span>
              )}
            </div>
            {step.detail}
          </div>
        </li>
      ))}
    </ol>
  );
}
