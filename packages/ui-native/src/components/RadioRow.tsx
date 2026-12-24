import { Platform, Pressable, Text } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import type { Option } from './options';
import { RadioMark } from './RadioMark';

/** One line of a RadioGroup or of the list of a Select. Not part of the public API. */
export function RadioRow({
  option,
  isSelected,
  isDisabled = false,
  onPress,
}: {
  option: Option;
  isSelected: boolean;
  isDisabled?: boolean;
  onPress: () => void;
}) {
  const { colors } = useTheme();
  const isOff = isDisabled || option.isDisabled === true;
  return (
    <Pressable
      accessibilityRole="radio"
      accessibilityLabel={option.label}
      accessibilityState={{ checked: isSelected, disabled: isOff }}
      disabled={isOff}
      onPress={onPress}
      style={({ pressed }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        gap: 12,
        minHeight: touchTarget,
        opacity: isOff ? 0.55 : pressed ? 0.6 : 1,
      })}
    >
      <RadioMark isSelected={isSelected} />
      <Text
        style={[
          Platform.OS === 'android' ? text.body : text.bodyStrong,
          { flex: 1, color: colors.ink },
        ]}
      >
        {option.label}
      </Text>
    </Pressable>
  );
}
