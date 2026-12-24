import { type ComponentProps, type ReactNode, useEffect, useState } from 'react';
import {
  Animated,
  type StyleProp,
  Text,
  type TextStyle,
  useWindowDimensions,
  View,
} from 'react-native';
import { useTheme } from '../theme';
import { spring, useEntrance } from './motion';

/** The delay between two letters, and the time one takes to settle. */
const step = 42;
const settle = 900;

function Letter({
  delay,
  height,
  maxScale,
  style,
  children,
}: {
  delay: number;
  height: number;
  maxScale: number;
  style: StyleProp<TextStyle>;
  children: ReactNode;
}) {
  const rise = useEntrance(settle, delay, spring);
  const at = (from: number, to: number) =>
    rise.interpolate({ inputRange: [0, 1], outputRange: [from, to] });
  return (
    <Animated.Text
      // The letters grow with the system setting as the title under them does.
      maxFontSizeMultiplier={maxScale}
      style={[
        style,
        {
          transformOrigin: '50% 88%',
          transform: [
            { translateY: at(height * 0.34, 0) },
            { scaleX: at(1.25, 1) },
            { scaleY: at(0.1, 1) },
          ],
        },
      ]}
    >
      {children}
    </Animated.Text>
  );
}

/** Props of {@link Jelly}. */
export interface JellyProps {
  /** The title. */
  words: string;
  style: StyleProp<TextStyle>;
  /** The size of the letters. */
  size: number;
  /** How much the system setting may enlarge the title. */
  maxScale: number;
  /** What the title is, for screen readers. */
  textProps: ComponentProps<typeof Text> & { 'aria-level'?: number };
}

/**
 * A large title whose letters rise one after the other, like jelly. The real title stays in the
 * tree with a clear ink until the letters have settled, so that screen readers find the heading at
 * once. With reduced motion it is simply there. Not part of the public API.
 */
export function Jelly({ words, style, size, maxScale, textProps }: JellyProps) {
  const { isMotionReduced } = useTheme();
  const scale = Math.min(useWindowDimensions().fontScale, maxScale);
  const letters = [...words.replace(/\s+/g, '')].length;
  const [isSettled, setSettled] = useState(false);
  useEffect(() => {
    if (isMotionReduced) return;
    const timer = setTimeout(() => setSettled(true), settle + step * letters);
    return () => clearTimeout(timer);
  }, [isMotionReduced, letters]);
  const isRising = !isMotionReduced && !isSettled;
  let index = 0;
  return (
    <View>
      <Text
        {...textProps}
        maxFontSizeMultiplier={maxScale}
        style={[style, isRising && { color: 'transparent' }]}
      >
        {words}
      </Text>
      {isRising && (
        <View
          testID="letters"
          pointerEvents="none"
          accessibilityElementsHidden
          importantForAccessibility="no-hide-descendants"
          style={{
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            flexDirection: 'row',
            flexWrap: 'wrap',
            columnGap: size * scale * 0.14,
          }}
        >
          {words.split(/\s+/).map((word, w) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: a word is its place in the title.
            <View key={w} style={{ flexDirection: 'row' }}>
              {[...word].map((letter) => {
                const at = index++;
                return (
                  <Letter
                    key={at}
                    delay={at * step}
                    height={size * scale}
                    maxScale={maxScale}
                    style={style}
                  >
                    {letter}
                  </Letter>
                );
              })}
            </View>
          ))}
        </View>
      )}
    </View>
  );
}
