import type { ReactNode } from 'react';
import { StyleSheet, Text, View } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link Alert}, the same as on the web client. */
export interface AlertProps {
  children: ReactNode;
}

/** Error about a whole form or screen, read out by screen readers as soon as it appears. */
export function Alert({ children }: AlertProps) {
  return (
    <View
      accessible
      accessibilityRole="alert"
      accessibilityLiveRegion="polite"
      style={styles.alert}
    >
      <Text importantForAccessibility="no" style={styles.text}>
        ⚠
      </Text>
      <Text style={[styles.text, styles.message]}>{children}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  alert: {
    flexDirection: 'row',
    gap: tokens.space2,
    padding: tokens.space3,
    borderWidth: 2,
    borderColor: tokens.colorAccent,
    borderRadius: tokens.radiusSm,
    backgroundColor: tokens.colorBackground,
  },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
  message: { flex: 1 },
});
