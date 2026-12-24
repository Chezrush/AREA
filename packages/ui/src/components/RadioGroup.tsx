import { useId } from 'react';
import { RadioGroup as AriaRadioGroup, Radio } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import type { Option } from './options';

/** One choice of a {@link RadioGroup}. */
export interface RadioOption extends Option {
  /** What the choice means, under its label: each choice is then a row of its own. */
  description?: string;
}

/** Props of {@link RadioGroup}. */
export interface RadioGroupProps extends FieldTextProps {
  options: readonly RadioOption[];
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  name?: string;
  isRequired?: boolean;
  isDisabled?: boolean;
}

/** One choice among a few that are all visible. */
export function RadioGroup({ label, hint, error, options, ...props }: RadioGroupProps) {
  const id = useId();
  const isDescribed = options.some((option) => option.description !== undefined);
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
          {...(option.description !== undefined && { 'aria-label': option.label })}
          {...(option.description !== undefined && {
            'aria-describedby': `${id}-${option.id}`,
          })}
          className={`group flex min-h-target cursor-pointer gap-3 text-ink type-body-strong disabled:cursor-not-allowed disabled:opacity-55 ${
            isDescribed
              ? 'items-start rounded-[16px] px-3 py-[10px] selected:bg-s2 selected:shadow-[inset_0_0_0_2px_var(--area-ink)]'
              : 'items-center'
          }`}
        >
          <span className="flex size-[22px] shrink-0 items-center justify-center rounded-full border-2 border-edge bg-surface group-selected:border-ink group-focus-visible:outline-3 group-focus-visible:outline-offset-3 group-focus-visible:outline-ink">
            {/* A dot made of its border, so that it stays in forced colours. */}
            <span className="hidden rounded-full border-[6px] border-accent group-selected:block motion-safe:animate-coche" />
          </span>
          {option.description === undefined ? (
            option.label
          ) : (
            <span className="flex min-w-0 flex-col">
              {option.label}
              <span id={`${id}-${option.id}`} className="type-label text-ink-2">
                {option.description}
              </span>
            </span>
          )}
        </Radio>
      ))}
      <FieldNotes hint={hint} error={error} />
    </AriaRadioGroup>
  );
}
