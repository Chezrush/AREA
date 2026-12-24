import type { ReactElement, ReactNode } from 'react';
import { Popover as AriaPopover, Dialog, DialogTrigger } from 'react-aria-components';

/** Props of {@link Popover}. */
export interface PopoverProps {
  /** A Button or a ToolButton. */
  trigger: ReactElement;
  /** Names the panel. */
  label: string;
  children: ReactNode;
}

/** A small panel next to the control that opens it. */
export function Popover({ trigger, label, children }: PopoverProps) {
  return (
    <DialogTrigger>
      {trigger}
      <AriaPopover className="max-w-sm rounded-[26px] border border-line bg-surface text-ink shadow-float motion-safe:animate-eclot motion-safe:[animation-timing-function:var(--area-m-ressort-vif)]!">
        <Dialog aria-label={label} className="p-4 outline-none">
          {children}
        </Dialog>
      </AriaPopover>
    </DialogTrigger>
  );
}
