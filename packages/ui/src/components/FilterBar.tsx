import { ChevronDown, type LucideIcon } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Button, Select, SelectValue, ToggleButton } from 'react-aria-components';
import { Icon } from './Icon';
import { type Option, OptionsPopover } from './options';
import { press } from './press';

const pill = `inline-flex min-h-[48px] max-w-full cursor-pointer items-center gap-[6px] rounded-full px-4 font-web text-[0.9375rem] leading-none font-medium ${press}`;
const off = 'bg-s1 text-ink hover:bg-s2';
const on = 'bg-ink text-ground';

/** Props of {@link FilterBar}. */
export interface FilterBarProps {
  /** Names the group of filters. */
  label: string;
  /** A SearchField, FilterSelects and FilterToggles. */
  children: ReactNode;
}

/** The filters above a list. They wrap, and share the width on a phone. */
export function FilterBar({ label, children }: FilterBarProps) {
  return (
    // biome-ignore lint/a11y/useSemanticElements: a fieldset would be the form of the filters.
    <div
      role="group"
      aria-label={label}
      className="flex flex-wrap items-end gap-[10px] sm:[&>:has(input[type=search])]:w-[312px] max-sm:[&>*]:flex-auto"
    >
      {children}
    </div>
  );
}

/** Props of {@link FilterSelect}. */
export interface FilterSelectProps {
  /** What is filtered, such as "Role". */
  label: string;
  /** Written between the label and the value. ":" by default. */
  separator?: string;
  options: readonly Option[];
  value: string;
  onChange: (value: string) => void;
  /** The filter hides something: the pill is inverted. */
  isActive?: boolean;
}

/** One filter with its chosen value written on it. */
export function FilterSelect({
  label,
  separator = ':',
  options,
  value,
  onChange,
  isActive = false,
}: FilterSelectProps) {
  // The name of the button is what is written on it, label first.
  const shown = useId();
  return (
    <Select
      aria-label={label}
      value={value}
      onChange={(key) => key !== null && onChange(String(key))}
      className="flex max-w-full"
    >
      <Button aria-labelledby={shown} className={`${pill} flex-1 ${isActive ? on : off}`}>
        <span id={shown} className="flex min-w-0 items-center gap-[6px]">
          <span>
            {label}
            {separator}
          </span>
          <SelectValue className="truncate font-bold">
            {({ selectedText }) => selectedText}
          </SelectValue>
        </span>
        <Icon icon={ChevronDown} size="sm" />
      </Button>
      <OptionsPopover options={options} />
    </Select>
  );
}

/** Props of {@link FilterToggle}. */
export interface FilterToggleProps {
  label: string;
  icon: LucideIcon;
  isSelected: boolean;
  onChange: (isSelected: boolean) => void;
}

/** A filter that is only on or off. */
export function FilterToggle({ label, icon, isSelected, onChange }: FilterToggleProps) {
  return (
    <ToggleButton
      isSelected={isSelected}
      onChange={onChange}
      className={`${pill} justify-center ${isSelected ? on : off}`}
    >
      <Icon icon={icon} size="sm" />
      {label}
    </ToggleButton>
  );
}
