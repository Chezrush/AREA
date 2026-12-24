import { palette, space } from '@area/ui-tokens';
import type { ReactNode } from 'react';
import { Animated, ScrollView, Text, useWindowDimensions, View } from 'react-native';
import { poster } from '../theme';
import { InkContext } from './ink';
import { Jelly } from './Jelly';
import { softSpring, useEntrance } from './motion';
import { Pour } from './Pour';
import { posterFit } from './poster-fit';

/** Props of {@link Celebration}. */
export interface CelebrationProps {
  /** One short word, such as "Done.". */
  title: string;
  /** Such as which AREA ran and how many steps passed. */
  description: string;
  /** A close button. */
  close?: ReactNode;
  /** A StatusBadge of kind "ink". */
  status?: ReactNode;
  /** A FlowChain of size "lg". */
  chain?: ReactNode;
  /** Buttons: what to open next. */
  actions?: ReactNode;
  /** Keeps the content clear of the status bar. */
  topInset?: number;
  bottomInset?: number;
}

/** Where each drop of the burst lands, and its colour. */
export const burst = [
  [147, 30, palette.mandarine],
  [126, 159, palette.orgeat],
  [-5, 166, palette.litchi],
  [-146, 163, palette.curacao],
  [-180, 26, palette.mandarine],
  [-199, -125, palette.orgeat],
  [-61, -188, palette.litchi],
  [61, -149, palette.curacao],
  [190, -99, palette.mandarine],
] as const;

export function Drop({
  x,
  y,
  color,
  delay,
}: {
  x: number;
  y: number;
  color: string;
  delay: number;
}) {
  const fly = useEntrance(900, delay);
  return (
    <Animated.View
      style={{
        position: 'absolute',
        width: 22,
        height: 22,
        margin: -11,
        borderRadius: 11,
        backgroundColor: color,
        transform: [
          { translateX: fly.interpolate({ inputRange: [0, 1], outputRange: [0, x] }) },
          { translateY: fly.interpolate({ inputRange: [0, 1], outputRange: [0, y] }) },
          { scale: fly.interpolate({ inputRange: [0, 0.6, 1], outputRange: [1.5, 1, 0] }) },
        ],
      }}
    />
  );
}

function Rise({ delay, children }: { delay: number; children: ReactNode }) {
  const enter = useEntrance(720, delay, softSpring);
  const translateY = enter.interpolate({ inputRange: [0, 1], outputRange: [90, 0] });
  return <Animated.View style={{ transform: [{ translateY }] }}>{children}</Animated.View>;
}

/** The end of a run that went well: pistache pours over the screen and drops burst out. */
export function Celebration({
  title,
  description,
  close,
  status,
  chain,
  actions,
  topInset = 16,
  bottomInset = 34,
}: CelebrationProps) {
  const { width } = useWindowDimensions();
  const size = posterFit(title, 218, width - 36);
  const ink = palette.cassis;
  return (
    <View accessibilityViewIsModal style={{ flex: 1, overflow: 'hidden' }}>
      <Pour color={palette.pistache} isEntering origin={(w) => [w / 2, 300]} />
      <View
        pointerEvents="none"
        accessibilityElementsHidden
        importantForAccessibility="no-hide-descendants"
        style={{ position: 'absolute', left: '50%', top: topInset + 244 }}
      >
        {burst.map(([x, y, color], i) => (
          <Drop key={`${x} ${y}`} x={x} y={y} color={color} delay={i * 18} />
        ))}
      </View>
      {/* With large text or on a short screen the actions are scrolled to, never cut. */}
      <ScrollView
        contentContainerStyle={{
          flexGrow: 1,
          paddingHorizontal: 18,
          paddingTop: topInset,
          paddingBottom: bottomInset,
        }}
      >
        <InkContext.Provider value={ink}>
          <View
            style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}
          >
            {close ?? <View />}
            {status}
          </View>
          <View style={{ marginTop: space['6'], marginLeft: -8 }}>
            <Jelly
              words={title}
              size={size}
              // Sized on the screen already: the system setting does not enlarge it.
              maxScale={1}
              style={[poster(size), { color: ink }]}
              textProps={{ accessibilityRole: 'header', accessibilityLiveRegion: 'polite' }}
            />
          </View>
          <Rise delay={210}>
            <Text
              style={{ marginTop: 22, fontSize: 22, lineHeight: 28, fontWeight: '600', color: ink }}
            >
              {description}
            </Text>
          </Rise>
          <View style={{ flexGrow: 1, minHeight: space['5'] }} />
          <Rise delay={280}>
            {chain !== undefined && (
              <View style={{ alignItems: 'center', marginBottom: 34 }}>{chain}</View>
            )}
            <View style={{ gap: 10 }}>{actions}</View>
          </Rise>
        </InkContext.Provider>
      </ScrollView>
    </View>
  );
}
