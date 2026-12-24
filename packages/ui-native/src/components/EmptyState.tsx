import type { ReactNode } from 'react';
import { Text, View } from 'react-native';
import { useTheme } from '../theme';
import type { HeadingProps } from './Heading';
import { ServiceDrop } from './ServiceDrop';
import { Text as BodyText } from './Text';

/** Props of {@link EmptyState}. */
export interface EmptyStateProps {
  title: string;
  /** What to do next. */
  body: string;
  /** One or two full-width Buttons. */
  action?: ReactNode;
  /** Decorative drawing above the title, three drops by default. `null` removes it. */
  illustration?: ReactNode;
  /** Level of the title in the screen, 2 by default. */
  level?: HeadingProps['level'];
}

const drops = (
  <View style={{ flexDirection: 'row', alignItems: 'center' }}>
    <ServiceDrop mark="" size="lg" />
    <View style={{ marginLeft: -8 }}>
      <ServiceDrop mark="" color="orgeat" />
    </View>
    <View style={{ marginLeft: -6 }}>
      <ServiceDrop mark="" size="sm" />
    </View>
  </View>
);

/** What a list shows when it has nothing. */
export function EmptyState({
  title,
  body,
  action,
  illustration = drops,
  level = 2,
}: EmptyStateProps) {
  const { colors } = useTheme();
  return (
    <View
      style={{
        gap: 14,
        paddingVertical: 30,
        paddingHorizontal: 22,
        borderRadius: 40,
        backgroundColor: colors.s1,
      }}
    >
      {illustration !== null && (
        <View accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
          {illustration}
        </View>
      )}
      <Text
        accessibilityRole="header"
        aria-level={level}
        style={{ fontSize: 19, lineHeight: 25, fontWeight: '600', color: colors.ink }}
      >
        {title}
      </Text>
      <BodyText tone="muted">{body}</BodyText>
      {action !== undefined && <View style={{ gap: 10, marginTop: 6 }}>{action}</View>}
    </View>
  );
}
