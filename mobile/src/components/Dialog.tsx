import type { ReactNode } from 'react';
import { Modal, ScrollView, StyleSheet, Text, View } from 'react-native';

import { tokens } from '@/theme/tokens';

/** Props of {@link Dialog}. */
export interface DialogProps {
  title: string;
  /** The Android back button; a dialog that must not be left this way gives a function doing nothing. */
  onClose: () => void;
  children: ReactNode;
}

/** Modal dialog with its title as a heading; screen readers stay inside it. Scrolls with large text. */
export function Dialog({ title, onClose, children }: DialogProps) {
  return (
    <Modal visible transparent animationType="fade" onRequestClose={onClose}>
      <View style={styles.backdrop}>
        <View accessibilityViewIsModal style={styles.sheet}>
          <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
            <Text accessibilityRole="header" style={styles.title}>
              {title}
            </Text>
            {children}
          </ScrollView>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: {
    flex: 1,
    justifyContent: 'center',
    padding: tokens.space4,
    backgroundColor: 'rgba(0, 0, 0, 0.5)',
  },
  sheet: {
    maxHeight: '100%',
    width: '100%',
    maxWidth: 480,
    alignSelf: 'center',
    borderRadius: tokens.radiusMd,
    backgroundColor: tokens.colorBackground,
  },
  content: { gap: tokens.space4, padding: tokens.space4 },
  title: { color: tokens.colorText, fontSize: tokens.fontSizeLg, fontWeight: '600' },
});
