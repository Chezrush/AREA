import { palette, space } from '@area/ui-tokens';
import { CircleAlert } from 'lucide-react-native';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';

/** Props of {@link BuilderStep}. */
export interface BuilderStepProps {
  /** A ServiceDrop of size "lg". */
  mark: ReactNode;
  title: string;
  subtitle?: string;
  /** A StatusBadge. */
  status?: ReactNode;
  error?: string;
  isLive?: boolean;
  /** The step that starts the AREA: it takes the colour of the product. */
  isTrigger?: boolean;
  /** Opens what the step does. Editing happens on the web. */
  onPress?: () => void;
}

/** A trigger, condition or reaction, to read. A mobile app does not build chains. */
export function BuilderStep({
  mark,
  title,
  subtitle,
  status,
  error,
  isLive = false,
  isTrigger = false,
  onPress,
}: BuilderStepProps) {
  const { colors } = useTheme();
  const ink = isTrigger ? palette.cassis : colors.ink;
  const ring = error !== undefined ? colors.danger : isLive ? colors.success : undefined;
  const content = (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: 18,
        minHeight: 104,
        paddingVertical: 14,
        paddingLeft: 22,
        paddingRight: 18,
      }}
    >
      {mark}
      <View style={{ flex: 1, gap: 2 }}>
        <Text style={[text.title3, { fontSize: 18, fontWeight: '700', color: ink }]}>{title}</Text>
        {subtitle !== undefined && (
          <Text style={[text.label, { color: isTrigger ? ink : colors.ink2 }]}>{subtitle}</Text>
        )}
        {status !== undefined && <View style={{ marginTop: space['2'] }}>{status}</View>}
      </View>
    </View>
  );
  return (
    <InkContext.Provider value={ink}>
      <View
        testID="step"
        style={{
          borderRadius: 34,
          backgroundColor: isTrigger ? palette.mandarine : colors.s1,
          // The border is always there, so that a state does not move the content.
          borderWidth: 3,
          borderColor: ring ?? 'transparent',
          zIndex: ring ? 3 : 1,
        }}
      >
        {onPress ? (
          <Pressable
            accessibilityRole="button"
            {...(error !== undefined && { accessibilityHint: error })}
            onPress={onPress}
            style={({ pressed }) => ({ opacity: pressed ? 0.8 : 1 })}
          >
            {content}
          </Pressable>
        ) : (
          content
        )}
        {error !== undefined && (
          <View
            style={{
              flexDirection: 'row',
              gap: space['2'],
              marginTop: -4,
              paddingLeft: space['5'],
              paddingRight: 18,
              paddingBottom: 14,
            }}
          >
            <Icon icon={CircleAlert} size="sm" color={isTrigger ? ink : colors.danger} />
            <Text style={[text.label, { flex: 1, color: isTrigger ? ink : colors.danger }]}>
              {error}
            </Text>
          </View>
        )}
      </View>
    </InkContext.Provider>
  );
}
