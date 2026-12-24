import { radius } from '@area/ui-tokens';
import { CircleAlert, CircleCheck } from 'lucide-react-native';
import { useEffect } from 'react';
import { AccessibilityInfo, Platform, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Icon } from './Icon';

/** Props of {@link FormMessage}. */
export interface FormMessageProps {
  children: string;
  kind?: 'error' | 'success';
}

/** The result of sending a whole form. It is announced when it appears. */
export function FormMessage({ children, kind = 'error' }: FormMessageProps) {
  const { colors } = useTheme();
  const isError = kind === 'error';
  // Android reads the live region, iOS has to be told.
  useEffect(() => {
    if (Platform.OS === 'ios') AccessibilityInfo.announceForAccessibility(children);
  }, [children]);
  return (
    <View
      accessible
      {...(isError && { accessibilityRole: 'alert' as const })}
      accessibilityLiveRegion={isError ? 'assertive' : 'polite'}
      style={{
        flexDirection: 'row',
        alignItems: 'flex-start',
        gap: 14,
        paddingHorizontal: 20,
        paddingVertical: 18,
        borderRadius: radius.card,
        backgroundColor: isError ? colors.dangerSoft : colors.successSoft,
      }}
    >
      <View style={{ paddingTop: 2 }}>
        <Icon
          icon={isError ? CircleAlert : CircleCheck}
          color={isError ? colors.danger : colors.success}
        />
      </View>
      <Text style={[text.body, { flex: 1, color: colors.ink }]}>{children}</Text>
    </View>
  );
}
