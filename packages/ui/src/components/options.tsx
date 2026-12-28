import { Check } from 'lucide-react';
import { Header, ListBox, ListBoxItem, ListBoxSection, Popover } from 'react-aria-components';
import { Icon } from './Icon';

/** One choice of a Select or a Combobox. */
export interface Option {
  id: string;
  label: string;
  isDisabled?: boolean;
  /** Language of the label, when it is not the one of the page. */
  lang?: string;
}

/** Choices under a common title, such as the actions of one service. */
export interface OptionGroup {
  id: string;
  label: string;
  options: readonly Option[];
}

function Choice({ option, group }: { option: Option; group?: string }) {
  return (
    <ListBoxItem
      id={option.id}
      textValue={group === undefined ? option.label : `${group} · ${option.label}`}
      isDisabled={option.isDisabled ?? false}
      {...(option.lang !== undefined && { lang: option.lang })}
      className="flex min-h-[48px] cursor-pointer items-center justify-between gap-3 rounded-[18px] px-3 type-label hover:bg-s2 selected:bg-s2 selected:font-bold disabled:cursor-not-allowed disabled:opacity-55 focus:bg-s2 focus-visible:-outline-offset-3"
    >
      {({ isSelected }) => (
        <>
          <span>{option.label}</span>
          {isSelected && <Icon icon={Check} size="sm" />}
        </>
      )}
    </ListBoxItem>
  );
}

/** The floating list of the fields that offer choices. Not part of the public API. */
export function OptionsPopover({
  options,
  groups = [],
  emptyLabel,
}: {
  options: readonly Option[];
  groups?: readonly OptionGroup[];
  emptyLabel?: string;
}) {
  return (
    <Popover className="flex min-w-(--trigger-width) flex-col rounded-[26px] bg-surface p-2 text-ink shadow-float outline-solid outline-1 -outline-offset-1 outline-line motion-safe:entering:animate-eclot">
      <ListBox
        {...(emptyLabel !== undefined && {
          renderEmptyState: () => <p className="px-3 py-2 type-label text-ink-2">{emptyLabel}</p>,
        })}
        // The popover is as high as the window allows: a longer list scrolls inside it.
        className="max-h-[20rem] min-h-0 overflow-auto outline-none"
      >
        {options.map((option) => (
          <Choice key={option.id} option={option} />
        ))}
        {groups.map((group) => (
          <ListBoxSection key={group.id} id={group.id}>
            <Header className="px-3 pt-3 pb-1 type-caption font-bold text-ink-2">
              {group.label}
            </Header>
            {group.options.map((option) => (
              <Choice key={option.id} option={option} group={group.label} />
            ))}
          </ListBoxSection>
        ))}
      </ListBox>
    </Popover>
  );
}
