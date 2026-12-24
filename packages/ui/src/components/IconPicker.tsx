import type { LucideIcon } from 'lucide-react';
import { Radio, RadioGroup } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import { Icon } from './Icon';
import { press } from './press';

/** One icon that can be chosen. */
export interface IconChoice {
  id: string;
  /** Name of the icon, such as "chart". */
  label: string;
  icon: LucideIcon;
}

/** Props of {@link IconPicker}. */
export interface IconPickerProps extends FieldTextProps {
  choices: readonly IconChoice[];
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  isDisabled?: boolean;
}

/** One icon among a few, such as the icon of a new link. */
export function IconPicker({ label, hint, error, choices, ...props }: IconPickerProps) {
  return (
    <RadioGroup
      {...props}
      orientation="horizontal"
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className={fieldRoot}
    >
      <FieldLabel label={label} />
      <div className="flex flex-wrap gap-[6px]">
        {choices.map((choice) => (
          <Radio
            key={choice.id}
            value={choice.id}
            aria-label={choice.label}
            className={`flex size-target cursor-pointer items-center justify-center rounded-[12px] bg-s2 text-ink selected:bg-ink selected:text-ground focus-visible:outline-3 focus-visible:outline-offset-3 focus-visible:outline-ink disabled:cursor-not-allowed disabled:opacity-55 forced-colors:selected:outline-3 ${press}`}
          >
            <Icon icon={choice.icon} />
          </Radio>
        ))}
      </div>
      <FieldNotes hint={hint} error={error} />
    </RadioGroup>
  );
}
