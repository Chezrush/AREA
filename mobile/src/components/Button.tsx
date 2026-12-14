import { ActivityIndicator, Pressable, StyleSheet, Text } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link Button}, the same as on the web client. */
export interface ButtonProps {
  /** Visible text, also the accessible name. */
  children: string;
  onPress: () => void;
  /** While an action runs: shows `pendingLabel` and a spinner, ignores presses, announced as busy. */
  isPending?: boolean;
  /** Text shown while pending, such as "Logging in…". */
  pendingLabel?: string;
  disabled?: boolean;
}

/** Primary button, at least 48 dp high. */
export function Button({
  children,
  onPress,
  isPending = false,
  pendingLabel,
  disabled = false,
}: ButtonProps) {
  const inactive = disabled || isPending;

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: inactive, busy: isPending }}
      disabled={inactive}
      onPress={onPress}
      style={({ pressed }) => [styles.button, (pressed || inactive) && styles.dimmed]}
    >
      {isPending ? (
        <ActivityIndicator color={tokens.colorOnPrimary} importantForAccessibility="no" />
      ) : null}
      <Text style={styles.label}>{(isPending && pendingLabel) || children}</Text>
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
  // Light enough to keep the label above the text contrast minimum.
  dimmed: { opacity: 0.85 },
  label: { color: tokens.colorOnPrimary, fontSize: tokens.fontSizeMd, fontWeight: '600' },
});
