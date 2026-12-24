import { useEffect, useRef, useState } from 'react';
import { Animated, Easing, type LayoutChangeEvent, StyleSheet, View } from 'react-native';
import { useTheme } from '../theme';
import { nativeDriver } from './motion';

/** Props of {@link Pour}. */
export interface PourProps {
  color: string;
  /** Where the colour comes from, in the box it fills. */
  origin: (width: number, height: number) => readonly [number, number];
  /** Poured, or dried back to its origin. */
  isOn?: boolean;
  /** Pours when it appears, and not only when `isOn` changes. */
  isEntering?: boolean;
  delay?: number;
}

const standard = Easing.bezier(0.2, 0, 0, 1);

/** A colour that fills its parent from one point, as a circle that grows. Not part of the public API. */
export function Pour({ color, origin, isOn = true, isEntering = false, delay = 0 }: PourProps) {
  const { isMotionReduced } = useTheme();
  const [box, setBox] = useState<{ width: number; height: number }>();
  const startsEmpty = !isOn || (isEntering && !isMotionReduced);
  const [scale] = useState(() => new Animated.Value(startsEmpty ? 0.001 : 1));
  const goal = isOn ? 1 : 0.001;
  const shown = useRef(startsEmpty ? 0.001 : 1);

  useEffect(() => {
    if (shown.current === goal) return;
    shown.current = goal;
    if (isMotionReduced) {
      scale.setValue(goal);
      return;
    }
    Animated.timing(scale, {
      toValue: goal,
      duration: 620,
      delay,
      easing: standard,
      useNativeDriver: nativeDriver,
    }).start();
  }, [goal, delay, isMotionReduced, scale]);

  const onLayout = ({ nativeEvent: { layout } }: LayoutChangeEvent) =>
    setBox({ width: layout.width, height: layout.height });

  let circle = null;
  if (box) {
    const [x, y] = origin(box.width, box.height);
    const radius = Math.hypot(Math.max(x, box.width - x), Math.max(y, box.height - y));
    circle = (
      <Animated.View
        style={{
          position: 'absolute',
          left: x - radius,
          top: y - radius,
          width: radius * 2,
          height: radius * 2,
          borderRadius: radius,
          backgroundColor: color,
          transform: [{ scale }],
        }}
      />
    );
  }
  return (
    <View
      onLayout={onLayout}
      pointerEvents="none"
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      // Until the box is measured, a poured colour is simply there.
      style={[StyleSheet.absoluteFill, !box && !startsEmpty && { backgroundColor: color }]}
    >
      {circle}
    </View>
  );
}
