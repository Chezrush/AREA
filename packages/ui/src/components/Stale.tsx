import { type ReactNode, useLayoutEffect, useRef } from 'react';

/** Props of {@link Stale}. */
export interface StaleProps {
  /** The content can no longer be trusted or changed, such as while the connection is lost. */
  isStale: boolean;
  children: ReactNode;
}

/**
 * What was on screen when the connection was lost: dimmed, its controls disabled, still readable.
 * Say why with a Notice above it, outside of it. Links keep working, and so do controls that are
 * not native form elements.
 */
export function Stale({ isStale, children }: StaleProps) {
  const frame = useRef<HTMLDivElement>(null);

  // The focused control is being disabled: the focus stays here instead of the top of the page.
  useLayoutEffect(() => {
    const focused = document.activeElement;
    if (
      isStale &&
      frame.current?.contains(focused) &&
      focused?.matches('button, input, select, textarea')
    ) {
      frame.current.focus();
    }
  }, [isStale]);

  return (
    <div ref={frame} tabIndex={-1} className="flex min-w-0 flex-col outline-none">
      <fieldset
        disabled={isStale}
        className={`m-0 flex min-w-0 flex-col gap-[36px] border-0 p-0 ${isStale ? 'opacity-85 saturate-[0.6] [&_:disabled]:cursor-not-allowed' : ''}`}
      >
        {children}
      </fieldset>
    </div>
  );
}
