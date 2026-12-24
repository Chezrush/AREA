import { Check } from 'lucide-react';
import { ListBox, ListBoxItem, Popover } from 'react-aria-components';
import { Icon } from './Icon';

/** One choice of a Select or a Combobox. */
export interface Option {
  id: string;
  label: string;
  isDisabled?: boolean;
}

/** The floating list of the fields that offer choices. Not part of the public API. */
export function OptionsPopover({
  options,
  emptyLabel,
}: {
  options: readonly Option[];
  emptyLabel?: string;
}) {
  return (
    <Popover className="min-w-(--trigger-width) rounded-[26px] bg-surface p-2 text-ink shadow-float outline-solid outline-1 -outline-offset-1 outline-line motion-safe:entering:animate-eclot">
      <ListBox
        {...(emptyLabel !== undefined && {
          renderEmptyState: () => <p className="px-3 py-2 type-label text-ink-2">{emptyLabel}</p>,
        })}
        className="max-h-[20rem] overflow-auto outline-none"
      >
        {options.map((option) => (
          <ListBoxItem
            key={option.id}
            id={option.id}
            textValue={option.label}
            isDisabled={option.isDisabled ?? false}
            className="flex min-h-[48px] cursor-pointer items-center justify-between gap-3 rounded-[18px] px-3 type-label hover:bg-s2 selected:bg-s2 selected:font-bold disabled:cursor-not-allowed disabled:opacity-55 focus:bg-s2 focus-visible:-outline-offset-3"
          >
            {({ isSelected }) => (
              <>
                <span>{option.label}</span>
                {isSelected && <Icon icon={Check} size="sm" />}
              </>
            )}
          </ListBoxItem>
        ))}
      </ListBox>
    </Popover>
  );
}
