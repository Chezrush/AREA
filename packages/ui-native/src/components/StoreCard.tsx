import { radius } from '@area/ui-tokens';
import type { LucideIcon } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import {
  Animated,
  type LayoutChangeEvent,
  Pressable,
  Text,
  useWindowDimensions,
  View,
} from 'react-native';
import { poster, type Tone, useTheme, useTone } from '../theme';
import { Chip } from './Chip';
import { InkContext } from './ink';
import { softSpring, useEntrance } from './motion';
import { Pour } from './Pour';
import { posterFit } from './poster-fit';
import { useSquash } from './press';

/** Props of {@link StoreCard}. */
export type StoreCardProps = {
  title: string;
  /** The services it links, in words. */
  subtitle: string;
  color: Exclude<Tone, 'off'>;
  /** The drops of those services, or their chain. Decorative. */
  illustration: ReactNode;
  /** Its place in the grid: the cards arrive one after the other. */
  index?: number;
} & (
  | {
      /** A tile of a grid: the whole card opens the template. */
      onPress: () => void;
      badge?: never;
      action?: never;
    }
  | {
      onPress?: never;
      /** Why this one is put forward, such as "Featured". */
      badge?: { label: string; icon?: LucideIcon };
      /** A small Button that opens the template. */
      action: ReactNode;
    }
);

// Already large: the system setting enlarges the title less than the text.
const maxScale = 1.3;

/** A template of the store: a tile in a grid, or the wide card put forward above it. */
export function StoreCard(props: StoreCardProps) {
  const { title, subtitle, color, illustration, onPress, badge, action, index = 0 } = props;
  const { tone, ink } = useTone(color);
  const { colors } = useTheme();
  const squash = useSquash();
  const enter = useEntrance(900, index * 70, softSpring);
  const [width, setWidth] = useState<number>();
  const { fontScale } = useWindowDimensions();
  const onLayout = ({ nativeEvent }: LayoutChangeEvent) => setWidth(nativeEvent.layout.width);
  const isTile = onPress !== undefined;
  const side = isTile ? 14 : 20;
  const full = isTile ? 37 : 34;
  // A long word makes the title smaller instead of being cut in two.
  const pixels = width
    ? posterFit(title, full, width - side * 2, Math.min(fontScale, maxScale))
    : full;
  const card = {
    borderRadius: radius.block,
    backgroundColor: colors.off,
    overflow: 'hidden' as const,
    paddingHorizontal: side,
    paddingVertical: isTile ? 16 : 22,
    gap: 6,
    ...(isTile && { minHeight: 236 }),
  };
  const heading = (
    <Text
      {...(!isTile && { accessibilityRole: 'header' as const })}
      maxFontSizeMultiplier={maxScale}
      style={[poster(pixels), { color: ink }]}
    >
      {title}
    </Text>
  );
  const caption = (
    <Text style={{ color: ink, fontWeight: '600', fontSize: isTile ? 14 : 16 }}>{subtitle}</Text>
  );
  const drawing = (
    <View accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
      {illustration}
    </View>
  );
  const fill = (
    <Pour color={tone} isEntering delay={index * 70} origin={(wide) => [wide - 54, 42]} />
  );
  const rise = {
    transform: [
      { translateY: enter.interpolate({ inputRange: [0, 1], outputRange: [90, 0] }) },
      ...squash.style.transform,
    ],
  };
  if (isTile) {
    return (
      <Animated.View style={[rise, { flexGrow: 1 }]} onLayout={onLayout}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`${title}, ${subtitle}`}
          onPress={onPress}
          {...squash.touch}
          style={[card, { flexGrow: 1 }]}
        >
          {fill}
          {heading}
          <View style={{ flexGrow: 1 }} />
          {drawing}
          {caption}
        </Pressable>
      </Animated.View>
    );
  }
  return (
    <Animated.View style={[card, rise]} onLayout={onLayout} {...squash.touch}>
      {fill}
      <InkContext.Provider value={ink}>
        {badge && (
          <View style={{ alignSelf: 'flex-start', marginBottom: 10 }}>
            <Chip label={badge.label} {...(badge.icon && { icon: badge.icon })} />
          </View>
        )}
        {heading}
        {caption}
        <View
          style={{
            flexDirection: 'row',
            flexWrap: 'wrap',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            marginTop: 12,
          }}
        >
          {drawing}
          {action}
        </View>
      </InkContext.Provider>
    </Animated.View>
  );
}
