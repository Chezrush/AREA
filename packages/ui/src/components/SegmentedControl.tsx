import type { LucideIcon } from 'lucide-react';
import { ToggleButton, ToggleButtonGroup } from 'react-aria-components';
import { Icon } from './Icon';

/** One segment of a {@link SegmentedControl}. */
export interface Segment {
  id: string;
  label: string;
  icon?: LucideIcon;
  count?: number;
}

/** Props of {@link SegmentedControl}. */
export interface SegmentedControlProps {
  /** Names the group. */
  label: string;
  options: readonly Segment[];
  selected: readonly string[];
  onChange: (selected: string[]) => void;
  /** Several filters at once. Without it exactly one segment is chosen. */
  isMultiple?: boolean;
}

/** A short row of filters or of exclusive choices. */
export function SegmentedControl({
  label,
  options,
  selected,
  onChange,
  isMultiple = false,
}: SegmentedControlProps) {
  return (
    <ToggleButtonGroup
      aria-label={label}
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
      className="flex flex-wrap gap-2"
    >
      {options.map((option) => (
        <ToggleButton
          key={option.id}
          id={option.id}
          className="inline-flex min-h-target cursor-pointer items-center gap-2 rounded-field bg-transparent px-4 type-label text-ink-2 hover:bg-s2 hover:text-ink pressed:scale-95 selected:bg-ink selected:text-ground"
        >
          {option.icon && <Icon icon={option.icon} size="sm" />}
          {option.label}
          {option.count !== undefined && <span className="tabular-nums">{option.count}</span>}
        </ToggleButton>
      ))}
    </ToggleButtonGroup>
  );
}
