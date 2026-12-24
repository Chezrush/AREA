import { View } from 'react-native';
import { useControllable } from './controllable';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import type { Option } from './options';
import { RadioRow } from './RadioRow';

/** Props of {@link RadioGroup}. */
export interface RadioGroupProps extends FieldTextProps {
  options: readonly Option[];
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  isDisabled?: boolean;
  /** Hidden when what surrounds the group already says it, such as a Dialog title. */
  isLabelVisible?: boolean;
}

/** One choice among a few that are all visible. */
export function RadioGroup({
  label,
  hint,
  error,
  options,
  value,
  defaultValue,
  onChange,
  isDisabled = false,
  isLabelVisible = true,
}: RadioGroupProps) {
  const [chosen, choose] = useControllable<string | null>(value, defaultValue ?? null, (next) => {
    if (next !== null) onChange?.(next);
  });
  return (
    <View accessibilityRole="radiogroup" accessibilityLabel={label} style={fieldRoot}>
      {isLabelVisible && <FieldLabel label={label} />}
      {options.map((option) => (
        <RadioRow
          key={option.id}
          option={option}
          isSelected={chosen === option.id}
          isDisabled={isDisabled}
          onPress={() => chosen !== option.id && choose(option.id)}
        />
      ))}
      <FieldNotes hint={hint} error={error} />
    </View>
  );
}
