import { type ReactNode, useId } from 'react';

/** Props of {@link DisabledWithReason}. */
export interface DisabledWithReasonProps {
  /** Why the control cannot be used, and what would make it usable. */
  reason: string;
  /** Renders the disabled control, described by the given id. */
  children: (describedBy: string) => ReactNode;
}

/** A disabled control with the reason written next to it. */
export function DisabledWithReason({ reason, children }: DisabledWithReasonProps) {
  const id = useId();
  return (
    <div className="flex flex-col items-start gap-2">
      {children(id)}
      <p id={id} className="type-caption text-ink-2">
        {reason}
      </p>
    </div>
  );
}
