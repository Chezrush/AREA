import { type ReactNode, useId } from 'react';

/** Props of {@link DisabledWithReason}. */
export interface DisabledWithReasonProps {
  /** Why the control cannot be used, and what would make it usable. */
  reason: string;
  /** Renders the disabled control, described by the given id. */
  children: (describedBy: string) => ReactNode;
  /** The control and its reason take the whole width, as in a column of actions. */
  isFullWidth?: boolean;
}

/** A disabled control with the reason written next to it. */
export function DisabledWithReason({
  reason,
  children,
  isFullWidth = false,
}: DisabledWithReasonProps) {
  const id = useId();
  return (
    <div
      className={`flex flex-col gap-[5px] ${isFullWidth ? 'w-full [&>:first-child]:w-full' : 'items-start'}`}
    >
      {children(id)}
      <p id={id} className="max-w-[30ch] type-caption font-semibold text-ink-2">
        {reason}
      </p>
    </div>
  );
}
