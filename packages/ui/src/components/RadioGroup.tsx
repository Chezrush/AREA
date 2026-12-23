import { RadioGroup as AriaRadioGroup, Radio } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import type { Option } from './options';

/** Props of {@link RadioGroup}. */
export interface RadioGroupProps extends FieldTextProps {
  options: readonly Option[];
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  name?: string;
  isRequired?: boolean;
  isDisabled?: boolean;
}

/** One choice among a few that are all visible. */
export function RadioGroup({ label, hint, error, options, ...props }: RadioGroupProps) {
  return (
    <AriaRadioGroup
      {...props}
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className={fieldRoot}
    >
      <FieldLabel label={label} />
      {options.map((option) => (
        <Radio
          key={option.id}
          value={option.id}
          isDisabled={option.isDisabled ?? false}
          className="group flex min-h-target cursor-pointer items-center gap-3 text-ink type-body disabled:cursor-not-allowed disabled:opacity-55"
        >
          <span className="size-5 shrink-0 rounded-full border-2 border-edge group-selected:border-[0.5rem] group-selected:border-ink group-focus-visible:outline-3 group-focus-visible:outline-offset-3 group-focus-visible:outline-accent" />
          {option.label}
        </Radio>
      ))}
      <FieldNotes hint={hint} error={error} />
    </AriaRadioGroup>
  );
}
