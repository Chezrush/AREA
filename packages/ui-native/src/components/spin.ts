import { useEffect, useState } from 'react';
import { Animated, Easing, Platform } from 'react-native';
import { useTheme } from '../theme';

/** A turn every 900 ms while on, unless motion is reduced. Not part of the public API. */
export function useSpin(isOn: boolean) {
  const { isMotionReduced } = useTheme();
  const [turn] = useState(() => new Animated.Value(0));
  const isTurning = isOn && !isMotionReduced;
  useEffect(() => {
    if (!isTurning) return;
    const loop = Animated.loop(
      Animated.timing(turn, {
        toValue: 1,
        duration: 900,
        easing: Easing.linear,
        useNativeDriver: Platform.OS !== 'web',
      }),
    );
    loop.start();
    return () => {
      loop.stop();
      turn.setValue(0);
    };
  }, [isTurning, turn]);
  return {
    transform: [
      { rotate: turn.interpolate({ inputRange: [0, 1], outputRange: ['0deg', '360deg'] }) },
    ],
  };
}
