import { Minus, Plus } from 'lucide-react';
import { Button, Group, Input, NumberField } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link NumberStepper}. */
export interface NumberStepperProps {
  /** Id of the text that names the field, such as the title of a SettingRow. */
  'aria-labelledby': string;
  'aria-describedby'?: string;
  value: number;
  onChange: (value: number) => void;
  minValue: number;
  maxValue: number;
  /** Written after the number, such as "days". */
  unit?: string;
  decrementLabel: string;
  incrementLabel: string;
  isDisabled?: boolean;
}

const step =
  'inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full hover:bg-s2 disabled:cursor-not-allowed disabled:opacity-55 motion-safe:pressed:scale-95';

/** A small whole number changed one step at a time, or typed. */
export function NumberStepper({
  unit,
  decrementLabel,
  incrementLabel,
  isDisabled = false,
  onChange,
  ...props
}: NumberStepperProps) {
  return (
    <NumberField
      {...props}
      // An emptied field is not a number: the last one stays.
      onChange={(next) => !Number.isNaN(next) && onChange(next)}
      isDisabled={isDisabled}
      formatOptions={{ maximumFractionDigits: 0 }}
    >
      <Group className="inline-flex min-h-[52px] items-center gap-2 rounded-[18px] px-[10px] text-ink outline-solid outline-1 -outline-offset-1 outline-edge focus-within:outline-[2.5px] focus-within:outline-ink">
        <Button slot="decrement" aria-label={decrementLabel} className={step}>
          <Icon icon={Minus} size="sm" />
        </Button>
        <Input className="w-[4em] bg-transparent text-right type-body tabular-nums outline-none" />
        {unit !== undefined && (
          <span aria-hidden="true" className="min-w-[3em] type-label text-ink-2">
            {unit}
          </span>
        )}
        <Button slot="increment" aria-label={incrementLabel} className={step}>
          <Icon icon={Plus} size="sm" />
        </Button>
      </Group>
    </NumberField>
  );
}
