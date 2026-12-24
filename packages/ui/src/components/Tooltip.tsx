import type { ReactElement } from 'react';
import { Tooltip as AriaTooltip, TooltipTrigger } from 'react-aria-components';

/** Props of {@link Tooltip}. */
export interface TooltipProps {
  /** A Button or a ToolButton. */
  children: ReactElement;
  /** A short hint. Nothing needed to use the page goes only here. */
  text: string;
}

/** The name or shortcut of a control, shown on hover and on keyboard focus. */
export function Tooltip({ children, text }: TooltipProps) {
  return (
    <TooltipTrigger>
      {children}
      <AriaTooltip
        offset={8}
        className="max-w-sm rounded-chip bg-ink px-3 py-2 type-caption text-ground"
      >
        {text}
      </AriaTooltip>
    </TooltipTrigger>
  );
}
