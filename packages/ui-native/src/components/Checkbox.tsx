import { Check, Minus } from 'lucide-react-native';
import { Pressable, Text, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { useControllable } from './controllable';
import { FieldNotes } from './field';
import { Icon } from './Icon';

/** Props of {@link Checkbox}. */
export interface CheckboxProps {
  label: string;
  isSelected?: boolean;
  defaultSelected?: boolean;
  isIndeterminate?: boolean;
  onChange?: (isSelected: boolean) => void;
  isDisabled?: boolean;
  /** What is wrong and how to fix it. The box is invalid while it is set. */
  error?: string;
}

/** A box that is ticked or not, with its label. */
export function Checkbox({
  label,
  isSelected,
  defaultSelected = false,
  isIndeterminate = false,
  onChange,
  isDisabled = false,
  error,
}: CheckboxProps) {
  const { colors } = useTheme();
  const [isOn, setOn] = useControllable(isSelected, defaultSelected, onChange);
  const isMarked = isOn || isIndeterminate;
  return (
    <View>
      <Pressable
        accessibilityRole="checkbox"
        accessibilityLabel={label}
        {...(error !== undefined && { accessibilityHint: error })}
        accessibilityState={{
          checked: isIndeterminate ? 'mixed' : isOn,
          disabled: isDisabled,
        }}
        disabled={isDisabled}
        onPress={() => setOn(!isOn)}
        style={({ pressed }) => ({
          flexDirection: 'row',
          alignItems: 'center',
          gap: 12,
          minHeight: touchTarget,
          opacity: isDisabled ? 0.55 : pressed ? 0.6 : 1,
        })}
      >
        <View
          style={{
            width: 22,
            height: 22,
            borderRadius: 6,
            borderWidth: 2,
            borderColor:
              error !== undefined ? colors.danger : isMarked ? colors.accent : colors.edge,
            backgroundColor: isMarked ? colors.accent : colors.s1,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          {isMarked && (
            <Icon icon={isIndeterminate ? Minus : Check} size="sm" color={colors.onAccent} />
          )}
        </View>
        <Text style={[text.bodyStrong, { flex: 1, color: colors.ink }]}>{label}</Text>
      </Pressable>
      <FieldNotes error={error} />
    </View>
  );
}
