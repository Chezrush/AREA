import { useTranslation } from 'react-i18next';
import { StyleSheet, Text, View } from 'react-native';

import { Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { tokens } from '@/theme/tokens';

interface RecoveryCodesDialogProps {
  codes: string[];
  onClose: () => void;
}

/**
 * Shows the recovery codes the one time the server gives them. Only its button closes it, never the
 * back button of the phone.
 */
export function RecoveryCodesDialog({ codes, onClose }: RecoveryCodesDialogProps) {
  const { t } = useTranslation();

  return (
    <Dialog title={t('security.codes.title')} onClose={() => {}}>
      <Text style={styles.text}>{t('security.codes.intro')}</Text>
      <View accessibilityLabel={t('security.codes.list')} style={styles.codes}>
        {codes.map((code) => (
          <Text key={code} selectable style={styles.code}>
            {code}
          </Text>
        ))}
      </View>
      <Button onPress={onClose}>{t('security.codes.done')}</Button>
    </Dialog>
  );
}

const styles = StyleSheet.create({
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
  codes: {
    gap: tokens.space2,
    padding: tokens.space3,
    borderRadius: tokens.radiusSm,
    backgroundColor: tokens.colorSurface,
  },
  code: { color: tokens.colorText, fontSize: tokens.fontSizeMd, fontFamily: 'monospace' },
});
