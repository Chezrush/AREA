import { Button, Dialog, Text, useTheme } from '@area/ui-native';
import { space, type } from '@area/ui-tokens';
import { useTranslation } from 'react-i18next';
import { Text as NativeText, Platform, View } from 'react-native';

interface RecoveryCodesDialogProps {
  codes: string[];
  onClose: () => void;
}

/**
 * Shows the recovery codes the one time the server gives them. Only its button closes it, never the
 * back button of the phone nor a press outside.
 */
export function RecoveryCodesDialog({ codes, onClose }: RecoveryCodesDialogProps) {
  const { t } = useTranslation();
  const { colors } = useTheme();

  return (
    <Dialog
      isOpen
      onOpenChange={() => {}}
      title={t('security.codes.title')}
      actions={<Button label={t('security.codes.done')} size="sm" onPress={onClose} />}
    >
      <Text>{t('security.codes.intro')}</Text>
      <View
        role="list"
        accessibilityLabel={t('security.codes.list')}
        style={{
          gap: space['2'],
          padding: space['4'],
          borderRadius: 20,
          backgroundColor: colors.s2,
        }}
      >
        {codes.map((code) => (
          <NativeText
            key={code}
            role="listitem"
            selectable
            style={{
              color: colors.ink,
              fontSize: type.body.size,
              fontFamily: Platform.OS === 'ios' ? 'Menlo' : 'monospace',
            }}
          >
            {code}
          </NativeText>
        ))}
      </View>
    </Dialog>
  );
}
