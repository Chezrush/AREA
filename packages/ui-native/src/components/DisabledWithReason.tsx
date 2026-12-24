import type { ReactNode } from 'react';
import { Text, View } from 'react-native';
import { text, useTheme } from '../theme';

/** Props of {@link DisabledWithReason}. */
export interface DisabledWithReasonProps {
  /** Why the control cannot be used, and what would make it usable. */
  reason: string;
  /** Renders the disabled control, with the reason to give it as its hint. */
  children: (reason: string) => ReactNode;
}

/** A disabled control with the reason written next to it. */
export function DisabledWithReason({ reason, children }: DisabledWithReasonProps) {
  const { colors } = useTheme();
  return (
    <View style={{ alignItems: 'flex-start', gap: 8 }}>
      {children(reason)}
      <Text style={[text.caption, { color: colors.ink2 }]}>{reason}</Text>
    </View>
  );
}
