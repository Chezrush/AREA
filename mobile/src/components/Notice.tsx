import { useEffect } from 'react';
import { AccessibilityInfo, Platform, StyleSheet, Text, View } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link Notice}. */
export interface NoticeProps {
  children: string;
}

/** What happened, when it is not an error: read by screen readers without interrupting them. */
export function Notice({ children }: NoticeProps) {
  // Android reads the live region below; iOS has none, so the text is announced there only.
  useEffect(() => {
    if (Platform.OS === 'ios') AccessibilityInfo.announceForAccessibility(children);
  }, [children]);

  return (
    <View accessible accessibilityLiveRegion="polite" style={styles.notice}>
      <Text style={styles.text}>{children}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  notice: {
    padding: tokens.space3,
    borderWidth: 2,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusSm,
  },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});
