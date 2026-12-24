import type { LucideIcon } from 'lucide-react';
import { useId } from 'react';
import { ToggleButton, ToggleButtonGroup } from 'react-aria-components';
import { Icon } from './Icon';
import { press } from './press';

/** One segment of a {@link SegmentedControl}. */
export interface Segment {
  id: string;
  label: string;
  icon?: LucideIcon;
  count?: number;
}

/** Props of {@link SegmentedControl}. */
export interface SegmentedControlProps {
  /** Names the group. It is shown only with `isLabelVisible`. */
  label: string;
  /** Writes the label above the segments, as next to a search field. */
  isLabelVisible?: boolean;
  options: readonly Segment[];
  selected: readonly string[];
  onChange: (selected: string[]) => void;
  /** Several filters at once. Without it exactly one segment is chosen. */
  isMultiple?: boolean;
}

/** A short row of filters or of exclusive choices. */
export function SegmentedControl({
  label,
  isLabelVisible = false,
  options,
  selected,
  onChange,
  isMultiple = false,
}: SegmentedControlProps) {
  const id = useId();
  const group = (
    <ToggleButtonGroup
      {...(isLabelVisible ? { 'aria-labelledby': id } : { 'aria-label': label })}
      selectionMode={isMultiple ? 'multiple' : 'single'}
      disallowEmptySelection={!isMultiple}
      selectedKeys={[...selected]}
      onSelectionChange={(keys) => {
        // React Aria also reports a press that changes nothing.
        const next = [...keys].map(String);
        if (next.length !== selected.length || next.some((id) => !selected.includes(id))) {
          onChange(next);
        }
      }}
      className="flex flex-wrap gap-[6px]"
    >
      {options.map((option) => (
        <ToggleButton
          key={option.id}
          id={option.id}
          className={[
            'inline-flex min-h-[52px] cursor-pointer items-center gap-[7px] rounded-full bg-transparent px-4 type-label text-ink-2',
            press,
            'hover:bg-s2 hover:text-ink selected:bg-ink selected:font-semibold selected:text-ground forced-colors:selected:outline-2 forced-colors:selected:-outline-offset-2',
          ].join(' ')}
        >
          {option.icon && <Icon icon={option.icon} size="sm" />}
          {option.label}
          {option.count !== undefined && <span className="tabular-nums">{option.count}</span>}
        </ToggleButton>
      ))}
    </ToggleButtonGroup>
  );

  if (!isLabelVisible) return group;
  return (
    <div className="flex min-w-0 flex-col gap-[7px]">
      <span id={id} className="type-label text-ink">
        {label}
      </span>
      {group}
    </div>
  );
}
