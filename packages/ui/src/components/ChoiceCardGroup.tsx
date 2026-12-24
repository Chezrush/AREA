import { Lock, type LucideIcon } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Radio, RadioGroup } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import { Icon } from './Icon';
import { press } from './press';

/** One card of a {@link ChoiceCardGroup}. */
export interface Choice {
  id: string;
  title: string;
  description?: string;
  icon?: LucideIcon;
  /** Instead of an icon, such as the Avatar of a person. */
  mark?: ReactNode;
  /** Why it cannot be chosen. The card is disabled while it is set. */
  disabledReason?: string;
}

const grid = tv({
  base: 'grid gap-2',
  variants: { columns: { 2: 'sm:grid-cols-2', 3: 'sm:grid-cols-3' } },
});

/** Props of {@link ChoiceCardGroup}. */
export type ChoiceCardGroupProps = FieldTextProps &
  VariantProps<typeof grid> & {
    choices: readonly Choice[];
    value?: string | null;
    defaultValue?: string;
    onChange?: (value: string) => void;
    isDisabled?: boolean;
  };

/** One choice among a few that each need an explanation. */
export function ChoiceCardGroup({
  label,
  hint,
  error,
  choices,
  columns = 2,
  ...props
}: ChoiceCardGroupProps) {
  // A description slot inside a Radio would take the one of the group: each card has its own id.
  const id = useId();
  return (
    <RadioGroup
      {...props}
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className={fieldRoot}
    >
      <FieldLabel label={label} />
      <div className={grid({ columns })}>
        {choices.map((choice) => (
          <Radio
            key={choice.id}
            value={choice.id}
            isDisabled={choice.disabledReason !== undefined}
            aria-label={choice.title}
            {...((choice.description ?? choice.disabledReason) !== undefined && {
              'aria-describedby': `${id}-${choice.id}`,
            })}
            className={[
              'group flex min-h-[84px] cursor-pointer flex-col items-start gap-1 rounded-[20px] p-[14px]',
              'border-2 border-transparent bg-s2 text-left text-ink',
              press,
              'hover:border-edge selected:border-ink selected:bg-ink selected:text-ground',
              'focus-visible:outline-3 focus-visible:outline-offset-3 focus-visible:outline-ink forced-colors:selected:border-4',
              'disabled:cursor-not-allowed disabled:border-dashed disabled:border-line disabled:bg-transparent disabled:text-ink-2',
            ].join(' ')}
          >
            <span className="flex items-center gap-2 type-body-strong">
              {choice.mark ?? (choice.icon && <Icon icon={choice.icon} size="sm" />)}
              {choice.title}
            </span>
            {(choice.description ?? choice.disabledReason) !== undefined && (
              <span
                id={`${id}-${choice.id}`}
                className="flex items-start gap-1 type-caption text-ink-2 group-selected:text-ground group-selected:opacity-75"
              >
                {choice.disabledReason !== undefined && <Icon icon={Lock} size="sm" />}
                {choice.disabledReason ?? choice.description}
              </span>
            )}
          </Radio>
        ))}
      </div>
      <FieldNotes hint={hint} error={error} />
    </RadioGroup>
  );
}
