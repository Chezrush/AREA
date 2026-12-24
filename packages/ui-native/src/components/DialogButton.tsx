import { radius } from '@area/ui-tokens';
import { Pressable, Text } from 'react-native';
import { useTheme } from '../theme';

/** Props of {@link DialogButton}. */
export interface DialogButtonProps {
  label: string;
  onPress: () => void;
  /** The main answer, filled. The others are words only. */
  isStrong?: boolean;
}

/** One of the answers at the end of a dialog, smaller than a Button. */
export function DialogButton({ label, onPress, isStrong = false }: DialogButtonProps) {
  const { colors } = useTheme();
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      style={({ pressed }) => ({
        minHeight: 48,
        minWidth: 48,
        paddingHorizontal: 16,
        borderRadius: radius.full,
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: isStrong ? colors.accent : pressed ? colors.s2 : 'transparent',
        opacity: pressed && isStrong ? 0.85 : 1,
      })}
    >
      <Text
        style={{
          fontSize: 15,
          fontWeight: isStrong ? '700' : '500',
          color: isStrong ? colors.onAccent : colors.ink,
        }}
      >
        {label}
      </Text>
    </Pressable>
  );
}
