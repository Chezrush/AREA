import { useState } from 'react';
import { Animated, Platform } from 'react-native';
import { useTheme } from '../theme';

/**
 * The touch of the design: a pressable sinks under the finger and springs back. With reduced motion
 * nothing moves. Not part of the public API.
 */
export function usePress() {
  const { isMotionReduced } = useTheme();
  const [scale] = useState(() => new Animated.Value(1));
  const move = (toValue: number) => {
    if (isMotionReduced) return;
    Animated.spring(scale, {
      toValue,
      speed: 30,
      bounciness: 12,
      useNativeDriver: Platform.OS !== 'web',
    }).start();
  };
  return {
    style: { transform: [{ scale }] },
    onPressIn: () => move(0.955),
    onPressOut: () => move(1),
  };
}

/**
 * A large block gives under the finger: it widens a little and flattens. It takes the touch events
 * without claiming them, so that the controls inside keep working. Not part of the public API.
 */
export function useSquash() {
  const { isMotionReduced } = useTheme();
  const [give] = useState(() => new Animated.Value(0));
  const move = (toValue: number) => {
    if (isMotionReduced) return;
    Animated.spring(give, {
      toValue,
      speed: 30,
      bounciness: 12,
      useNativeDriver: Platform.OS !== 'web',
    }).start();
  };
  const to = (end: number) => give.interpolate({ inputRange: [0, 1], outputRange: [1, end] });
  return {
    style: { transform: [{ scaleX: to(1.012) }, { scaleY: to(0.972) }] },
    touch: {
      onTouchStart: () => move(1),
      onTouchEnd: () => move(0),
      onTouchCancel: () => move(0),
    },
  };
}
