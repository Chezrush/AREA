import { StyleSheet, Text, View } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link Notice}. */
export interface NoticeProps {
  children: string;
}

/** What happened, when it is not an error: read by screen readers without interrupting them. */
export function Notice({ children }: NoticeProps) {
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
