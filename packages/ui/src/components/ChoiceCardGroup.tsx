import type { LucideIcon } from 'lucide-react';
import { useId } from 'react';
import { Radio, RadioGroup } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import { Icon } from './Icon';

/** One card of a {@link ChoiceCardGroup}. */
export interface Choice {
  id: string;
  title: string;
  description: string;
  icon: LucideIcon;
  /** Why it cannot be chosen. The card is disabled while it is set. */
  disabledReason?: string;
}

const grid = tv({
  base: 'grid gap-3',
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
            aria-describedby={`${id}-${choice.id}`}
            className="flex cursor-pointer flex-col items-start gap-2 rounded-card border border-line bg-surface p-4 text-ink hover:border-edge selected:border-2 selected:border-ink disabled:cursor-not-allowed disabled:bg-s2 disabled:text-ink-2 focus-visible:outline-3 focus-visible:outline-offset-3 focus-visible:outline-accent"
          >
            <Icon icon={choice.icon} />
            <span className="type-body-strong">{choice.title}</span>
            <span id={`${id}-${choice.id}`} className="type-caption text-ink-2">
              {choice.disabledReason ?? choice.description}
            </span>
          </Radio>
        ))}
      </div>
      <FieldNotes hint={hint} error={error} />
    </RadioGroup>
  );
}
