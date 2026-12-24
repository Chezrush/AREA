import { useEffect, useState } from 'react';
import { Animated, Easing, Platform } from 'react-native';
import { useTheme } from '../theme';

/** Curves and small loops shared by the blocks of an AREA. Not part of the public API. */

const table = (points: readonly number[]) => (p: number) => {
  const at = Math.max(0, Math.min(p, 1)) * (points.length - 1);
  const i = Math.floor(at);
  const from = points[i] ?? 1;
  return from + ((points[i + 1] ?? from) - from) * (at - i);
};

/** The soft spring of the design (`--ressort-doux`). */
export const softSpring = table([
  0, 0.03, 0.106, 0.21, 0.326, 0.445, 0.56, 0.664, 0.755, 0.833, 0.896, 0.945, 0.983, 1.01, 1.028,
  1.039, 1.045, 1.046, 1.044, 1.04, 1.036, 1.03, 1.025, 1.019, 1.015, 1.011, 1.007, 1.004, 1.002,
  1.001, 0.999, 0.999, 0.998, 0.998, 1,
]);

/** The lively spring of the design (`--ressort`). */
export const spring = table([
  0, 0.069, 0.239, 0.456, 0.677, 0.873, 1.026, 1.128, 1.182, 1.196, 1.18, 1.146, 1.103, 1.059,
  1.022, 0.993, 0.973, 0.964, 0.962, 0.965, 0.972, 0.981, 0.989, 0.996, 1.002, 1.005, 1.007, 1.008,
  1.007, 1.005, 1.004, 1.002, 1.001, 1, 1,
]);

export const nativeDriver = Platform.OS !== 'web';

/** Goes from 0 to 1 once, unless motion is reduced, in which case it is at 1 from the start. */
export function useEntrance(duration: number, delay = 0, easing = Easing.out(Easing.cubic)) {
  const { isMotionReduced } = useTheme();
  const [progress] = useState(() => new Animated.Value(isMotionReduced ? 1 : 0));
  useEffect(() => {
    if (isMotionReduced) {
      progress.setValue(1);
      return;
    }
    const run = Animated.timing(progress, {
      toValue: 1,
      duration,
      delay,
      easing,
      useNativeDriver: nativeDriver,
    });
    run.start();
    return () => run.stop();
  }, [duration, delay, easing, isMotionReduced, progress]);
  return progress;
}

/** A value that runs from 0 to 1 again and again while on and motion is allowed. */
export function useLoop(duration: number, isOn = true) {
  const { isMotionReduced } = useTheme();
  const [turn] = useState(() => new Animated.Value(0));
  const isMoving = isOn && !isMotionReduced;
  useEffect(() => {
    if (!isMoving) return;
    const loop = Animated.loop(
      Animated.timing(turn, {
        toValue: 1,
        duration,
        easing: Easing.linear,
        useNativeDriver: nativeDriver,
      }),
    );
    loop.start();
    return () => {
      loop.stop();
      turn.setValue(0);
    };
  }, [duration, isMoving, turn]);
  return turn;
}
