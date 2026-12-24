import { Fragment, type ReactNode } from 'react';
import { StepConnector } from './StepConnector';

/** One step of a {@link StepChain}. */
export interface ChainStep {
  id: string;
  /** A ServiceDrop. */
  mark: ReactNode;
  title: string;
  /** Such as the service and where it acts. */
  subtitle: string;
  /** At the end of the card, such as "Step 2". */
  position: string;
  /** Under the card, such as what happens when a condition is not met. */
  note?: string;
}

/** Props of {@link StepChain}. */
export interface StepChainProps {
  /** Names the list. */
  label: string;
  steps: readonly ChainStep[];
}

/** The steps of an AREA, read only, one card after the other. */
export function StepChain({ label, steps }: StepChainProps) {
  return (
    <ol aria-label={label} className="flex flex-col text-ink">
      {steps.map((step, index) => (
        <Fragment key={step.id}>
          <li>
            <div className="flex items-center gap-[14px] rounded-[34px] bg-s1 px-[18px] py-[13px]">
              {step.mark}
              <span className="flex min-w-0 flex-1 flex-col [overflow-wrap:anywhere]">
                <span className="type-body-strong">{step.title}</span>
                <span className="type-label text-ink-2">{step.subtitle}</span>
              </span>
              <span className="type-label text-ink-2">{step.position}</span>
            </div>
            {step.note !== undefined && (
              <p className="px-[18px] pt-2 text-center type-label text-ink-2">{step.note}</p>
            )}
          </li>
          {index < steps.length - 1 && (
            <li aria-hidden="true">
              <StepConnector isDone isShort />
            </li>
          )}
        </Fragment>
      ))}
    </ol>
  );
}
