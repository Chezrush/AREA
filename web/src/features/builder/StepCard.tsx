import type { ReactNode } from 'react';

interface StepCardProps {
  id: string;
  title: string;
  level?: 2 | 3;
  /** A ServiceDrop, before the title. */
  mark: ReactNode;
  children: ReactNode;
  actions?: ReactNode;
}

/** A step of the workflow. Its title can receive focus, under the id `step-<id>`. */
export function StepCard({ id, title, level = 2, mark, children, actions }: StepCardProps) {
  const Heading = `h${level}` as const;

  return (
    <section
      aria-labelledby={`step-${id}`}
      className="relative z-[1] flex w-full max-w-[28rem] flex-col gap-4 rounded-[34px] bg-s1 p-5 text-ink"
    >
      <div className="flex items-center gap-4">
        {mark}
        <Heading id={`step-${id}`} tabIndex={-1} className="min-w-0 rounded-chip type-title-3">
          {title}
        </Heading>
      </div>
      {children}
      {actions && <div className="flex flex-wrap gap-1 border-t border-line pt-2">{actions}</div>}
    </section>
  );
}
