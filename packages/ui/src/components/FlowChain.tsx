import { type DropColor, ServiceDrop } from './ServiceDrop';

/** One service of a {@link FlowChain}. */
export interface FlowStep {
  id: string;
  mark: string;
  color?: DropColor;
}

/** Props of {@link FlowChain}. */
export interface FlowChainProps {
  steps: readonly FlowStep[];
  /** The chain in words, such as "Gmail, then Discord". */
  summary: string;
  /** Index of the step running now. */
  activeIndex?: number;
}

/** The services of an AREA in order, as drops joined by lines. */
export function FlowChain({ steps, summary, activeIndex }: FlowChainProps) {
  return (
    <span role="img" aria-label={summary} className="inline-flex flex-wrap items-center gap-y-2">
      {steps.map((step, index) => (
        <span key={step.id} className="inline-flex items-center">
          {index > 0 && (
            <span
              className={`mx-2 h-[2px] w-5 rounded-full ${
                index === activeIndex
                  ? 'animate-pulse bg-accent motion-reduce:animate-none'
                  : 'bg-line'
              }`}
            />
          )}
          <span
            data-active={index === activeIndex || undefined}
            className="rounded-full data-active:outline-3 data-active:outline-offset-2 data-active:outline-accent"
          >
            <ServiceDrop mark={step.mark} size="sm" {...(step.color && { color: step.color })} />
          </span>
        </span>
      ))}
    </span>
  );
}
