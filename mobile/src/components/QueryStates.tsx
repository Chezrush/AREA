import { Button, FormMessage, Spinner, Text } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { errorMessage } from '@/i18n/errorMessage';

/** Props of {@link Loading}. */
export interface LoadingProps {
  /** What is being loaded, written under the spinner. */
  label: string;
}

/** A first load, while there is nothing to show yet. */
export function Loading({ label }: LoadingProps) {
  return (
    <View
      accessible
      accessibilityRole="progressbar"
      accessibilityLabel={label}
      accessibilityLiveRegion="polite"
      style={{ flex: 1, alignItems: 'center', justifyContent: 'center', gap: space['3'] }}
    >
      <View accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
        <Spinner size="lg" label={label} />
      </View>
      <Text isCentered>{label}</Text>
    </View>
  );
}

/** Props of {@link LoadError}. */
export interface LoadErrorProps {
  /** Error code of the API. */
  code: string;
  onRetry: () => void;
}

/** A load that failed: why, and a way to try again. */
export function LoadError({ code, onRetry }: LoadErrorProps) {
  const { t } = useTranslation();

  return (
    <View style={{ flex: 1, justifyContent: 'center', gap: space['4'] }}>
      <FormMessage>{errorMessage(t, code)}</FormMessage>
      <Button label={t('workflows.retry.default')} isFullWidth onPress={onRetry} />
    </View>
  );
}
