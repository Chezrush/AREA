import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { press } from './press';

/** Props of {@link SelectionBar}. */
export interface SelectionBarProps {
  /** How many rows are ticked, such as "3 selected". */
  countLabel: string;
  /** What they have in common. */
  detail?: string;
  clearLabel: string;
  onClear: () => void;
  /** The Buttons that act on the selection. */
  actions: ReactNode;
}

/** The actions on the ticked rows of a list. It stays at the bottom while the list scrolls. */
export function SelectionBar({
  countLabel,
  detail,
  clearLabel,
  onClear,
  actions,
}: SelectionBarProps) {
  return (
    <section
      aria-label={countLabel}
      className="sticky bottom-4 z-10 flex flex-wrap items-center gap-[14px] rounded-full bg-ink py-2 pr-2 pl-[22px] text-ground shadow-float max-sm:gap-2 max-sm:rounded-[28px] max-sm:pl-[18px] motion-safe:animate-monte"
    >
      <p role="status" className="font-bold">
        {countLabel}
      </p>
      {detail !== undefined && <p className="type-label opacity-75 max-sm:hidden">{detail}</p>}
      <div className="ml-auto flex flex-wrap items-center gap-2">
        <Button
          onPress={onClear}
          className={`min-h-target cursor-pointer rounded-full px-3 type-label focus-visible:outline-ground ${press}`}
        >
          {clearLabel}
        </Button>
        {actions}
      </div>
    </section>
  );
}
