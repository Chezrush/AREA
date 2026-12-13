import { ActivityIndicator, Pressable, StyleSheet, Text } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link Button}. */
export interface ButtonProps {
  /** Visible text, also the accessible name. */
  label: string;
  onPress: () => void;
  /** Shows a spinner and ignores presses while an action runs. */
  loading?: boolean;
  disabled?: boolean;
}

/** Primary button: at least 48 dp high, announced as busy while loading. */
export function Button({ label, onPress, loading = false, disabled = false }: ButtonProps) {
  const inactive = disabled || loading;

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: inactive, busy: loading }}
      disabled={inactive}
      onPress={onPress}
      style={({ pressed }) => [
        styles.button,
        pressed && styles.pressed,
        inactive && styles.inactive,
      ]}
    >
      {loading ? (
        <ActivityIndicator color={tokens.colorOnPrimary} importantForAccessibility="no" />
      ) : null}
      <Text style={styles.label}>{label}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  button: {
    minHeight: tokens.targetMin,
    flexDirection: 'row',
    gap: tokens.space2,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: tokens.space4,
    borderRadius: tokens.radiusMd,
    backgroundColor: tokens.colorPrimary,
  },
  pressed: { opacity: 0.85 },
  // Kept above the text contrast minimum: the label stays readable while disabled.
  inactive: { opacity: 0.85 },
  label: {
    color: tokens.colorOnPrimary,
    fontSize: tokens.fontSizeMd,
    fontWeight: '600',
  },
});
