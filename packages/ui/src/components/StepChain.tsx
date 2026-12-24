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
  position?: string;
  /** At the end of the card: a StatusBadge saying whether the step is ready. */
  status?: ReactNode;
  /** The step that starts the AREA: it takes the colour of the product, and so does the link under it. */
  isTrigger?: boolean;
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
            <div
              className={`flex flex-wrap items-center gap-[14px] rounded-[34px] px-[18px] py-[13px] ${step.isTrigger ? 'bg-mandarine text-cassis' : 'bg-s1'}`}
            >
              {step.mark}
              <span className="flex min-w-0 flex-1 flex-col [overflow-wrap:anywhere]">
                <span className="type-body-strong">{step.title}</span>
                <span className={`type-label ${step.isTrigger ? '' : 'text-ink-2'}`}>
                  {step.subtitle}
                </span>
              </span>
              {step.position !== undefined && (
                <span className={`type-label ${step.isTrigger ? '' : 'text-ink-2'}`}>
                  {step.position}
                </span>
              )}
              {step.status !== undefined && (
                // A state is written on the step itself, without the pill behind it.
                <span
                  className={`*:bg-transparent *:px-0 ${step.isTrigger ? '*:text-cassis' : ''}`}
                >
                  {step.status}
                </span>
              )}
            </div>
            {step.note !== undefined && (
              <p className="px-[18px] pt-2 text-center type-label text-ink-2">{step.note}</p>
            )}
          </li>
          {index < steps.length - 1 && (
            <li aria-hidden="true">
              {step.isTrigger ? <StepConnector isFromTrigger /> : <StepConnector isDone isShort />}
            </li>
          )}
        </Fragment>
      ))}
    </ol>
  );
}
