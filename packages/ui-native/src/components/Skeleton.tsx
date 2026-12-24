import { radius, space } from '@area/ui-tokens';
import { useId, useState } from 'react';
import { Animated, type DimensionValue, StyleSheet, View } from 'react-native';
import Svg, { Defs, LinearGradient, Rect, Stop } from 'react-native-svg';
import { useTheme } from '../theme';
import { useLoop } from './motion';

const heights = {
  text: { height: 16, borderRadius: radius.chip },
  row: { height: 48, borderRadius: radius.field },
  card: { height: 96, borderRadius: 34 },
} as const;

// Lines of the same length would read as a table.
const widths = ['46%', '62%', '38%', '55%', '48%'] as const;

/** Props of {@link Skeleton}. */
export interface SkeletonProps {
  /** `item` is a whole line of a list, on its own surface. */
  height?: keyof typeof heights | 'item';
  /** Number of blocks. */
  rows?: number;
}

/** A block still loading: a light crosses it. With reduced motion it stays still. */
function Bar(style: { width: DimensionValue; height: number; borderRadius: number }) {
  const { colors, isMotionReduced } = useTheme();
  const turn = useLoop(1600);
  // Ids are global in a browser: two themes on one page must not share the gradient.
  const id = useId();
  const [width, setWidth] = useState(0);
  const translateX = turn.interpolate({ inputRange: [0, 1], outputRange: [-width, width] });
  return (
    <View
      onLayout={(event) => setWidth(event.nativeEvent.layout.width)}
      style={[style, { overflow: 'hidden', backgroundColor: colors.s2 }]}
    >
      {!isMotionReduced && width > 0 && (
        <Animated.View
          testID="shimmer"
          style={[StyleSheet.absoluteFill, { opacity: 0.6, transform: [{ translateX }] }]}
        >
          <Svg width="100%" height="100%" preserveAspectRatio="none">
            <Defs>
              <LinearGradient id={id} x1="0" y1="0" x2="1" y2="0">
                <Stop offset="0" stopColor={colors.s1} stopOpacity={0} />
                <Stop offset="0.5" stopColor={colors.s1} />
                <Stop offset="1" stopColor={colors.s1} stopOpacity={0} />
              </LinearGradient>
            </Defs>
            <Rect width="100%" height="100%" fill={`url(#${id})`} />
          </Svg>
        </Animated.View>
      )}
    </View>
  );
}

/**
 * The shape of content that is loading. It is hidden from assistive technologies: set
 * `accessibilityState={{ busy: true }}` on the region it stands in.
 */
export function Skeleton({ rows = 1, height = 'text' }: SkeletonProps) {
  const { colors } = useTheme();
  return (
    <View
      testID="skeleton"
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={{ alignSelf: 'stretch', gap: space['2'] }}
    >
      {Array.from({ length: rows }, (_, row) =>
        height === 'item' ? (
          <View
            // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
            key={row}
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              gap: 18,
              padding: 20,
              borderRadius: 34,
              backgroundColor: colors.s1,
            }}
          >
            <Bar width={52} height={52} borderRadius={radius.full} />
            <View style={{ flex: 1, gap: 10 }}>
              <Bar {...heights.text} width={widths[row % widths.length] ?? '50%'} />
              <Bar width="25%" height={12} borderRadius={radius.chip} />
            </View>
          </View>
        ) : (
          // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
          <Bar key={row} {...heights[height]} width="100%" />
        ),
      )}
    </View>
  );
}
