import { RotateCw, Timer } from 'lucide-react';
import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { KeyValue, type KeyValueProps } from './KeyValue';
import { type RunState, runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';
import { StepConnector } from './StepConnector';

/** One step of a {@link RunTimeline}. */
export interface TimelineStep {
  id: string;
  title: string;
  state: RunState;
  /** The word for the state. */
  stateLabel: string;
  /** A ServiceDrop of size "md". */
  mark?: ReactNode;
  /** Such as the service and where it acts. */
  subtitle?: string;
  /** When it ran or how long it took. */
  time?: string;
  /** Such as "3 attempts". */
  attempts?: string;
  /** Such as the values received and produced, side by side. */
  panels?: readonly { title: string; rows: KeyValueProps['rows'] }[];
  /** Such as the error message and what to do about it. */
  detail?: ReactNode;
  /** A line under the card, such as the branch that was not taken. */
  note?: string;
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
      {steps.map((step, index) => (
        <li
          key={step.id}
          className="flex flex-col motion-safe:animate-monte"
          style={{ animationDelay: `${Math.min(index, 6) * 45}ms` }}
        >
          <div
            className={`relative z-[1] flex flex-col gap-[14px] rounded-[34px] bg-s1 px-[22px] pt-[18px] pb-[22px] ${
              step.state === 'failed' ? 'shadow-[inset_0_0_0_3px_var(--area-danger)]' : ''
            }`}
          >
            <div className="flex flex-wrap items-center gap-4">
              {step.mark}
              <span className="flex min-w-0 flex-[1_1_150px] flex-col">
                <span className="text-[1.125rem] leading-snug font-bold tracking-[-0.014em]">
                  {step.title}
                </span>
                {step.subtitle !== undefined && (
                  <span className="type-label text-ink-2">{step.subtitle}</span>
                )}
              </span>
              <StatusBadge {...runStatus[step.state]} label={step.stateLabel} />
            </div>
            {(step.time !== undefined || step.attempts !== undefined) && (
              <div className="flex flex-wrap gap-x-4 gap-y-1 type-label text-ink-2">
                {step.time !== undefined && (
                  <span className="inline-flex items-center gap-[6px]">
                    <Icon icon={Timer} size="sm" />
                    {step.time}
                  </span>
                )}
                {step.attempts !== undefined && (
                  <span className="inline-flex items-center gap-[6px]">
                    <Icon icon={RotateCw} size="sm" />
                    {step.attempts}
                  </span>
                )}
              </div>
            )}
            {step.panels !== undefined && (
              <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,260px),1fr))] gap-[14px]">
                {step.panels.map((panel) => (
                  <div key={panel.title} className="rounded-card bg-s2 px-4 py-[14px]">
                    <p className="mb-2 type-caption text-ink-2">{panel.title}</p>
                    <KeyValue rows={panel.rows} />
                  </div>
                ))}
              </div>
            )}
            {step.detail}
          </div>
          {step.note !== undefined && (
            <p className="pt-3 text-center type-label text-ink-2">{step.note}</p>
          )}
          {index < steps.length - 1 && <StepConnector isDone={step.state === 'succeeded'} />}
        </li>
      ))}
    </ol>
  );
}
