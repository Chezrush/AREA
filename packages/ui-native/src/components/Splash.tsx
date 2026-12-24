import { palette } from '@area/ui-tokens';
import { useEffect, useRef, useState } from 'react';
import { StyleSheet, View } from 'react-native';
import Svg, { Circle, G, Path } from 'react-native-svg';
import { useTheme } from '../theme';
import {
  cameraAt,
  sparkAt,
  sparks,
  splashDuration,
  strokeAt,
  strokes,
  waveAt,
} from './splash-frame';

/** Props of {@link Splash}. */
export interface SplashProps {
  /** The name of the product, read by assistive technologies. */
  label: string;
  /** Later launches: the word is written and only its first A tilts. */
  isShort?: boolean;
  /** The opening is over: show the app. */
  onDone?: () => void;
}

/** When motion is reduced, the word stays this long. */
const stillSeconds = 1.2;

/** Seconds since the opening started; the end at once when motion is reduced. */
function useClock(duration: number, onDone: (() => void) | undefined) {
  const { isMotionReduced } = useTheme();
  const [time, setTime] = useState(0);
  const done = useRef(onDone);
  useEffect(() => {
    done.current = onDone;
  });
  useEffect(() => {
    const end = setTimeout(
      () => done.current?.(),
      (isMotionReduced ? stillSeconds : duration) * 1000,
    );
    if (isMotionReduced) return () => clearTimeout(end);
    const start = performance.now();
    let id = 0;
    const next = (now: number) => {
      const passed = (now - start) / 1000;
      setTime(Math.min(passed, duration));
      if (passed < duration) id = requestAnimationFrame(next);
    };
    id = requestAnimationFrame(next);
    return () => {
      clearTimeout(end);
      cancelAnimationFrame(id);
    };
  }, [duration, isMotionReduced]);
  return isMotionReduced ? Number.POSITIVE_INFINITY : time;
}

/** The opening screen of the app: a drop writes the name. */
export function Splash({ label, isShort = false, onDone }: SplashProps) {
  const passed = useClock(isShort ? splashDuration.short : splashDuration.full, onDone);
  // The short opening is the moment where the first A leans, everything else already there.
  const time = (index: number) => {
    if (!isShort) return passed;
    return index === 0 ? Math.min(0.86 + passed, 10) : 10;
  };
  const view = isShort ? 10 : passed;
  return (
    <View
      accessible
      accessibilityRole="image"
      accessibilityLabel={label}
      style={[StyleSheet.absoluteFill, { backgroundColor: palette.mandarine }]}
    >
      <Svg width="100%" height="100%" viewBox="0 0 390 844" preserveAspectRatio="xMidYMid slice">
        <G transform={cameraAt(view)}>
          {strokes.map((stroke, index) => {
            const { transform, offset, isShown } = strokeAt(stroke, time(index));
            if (!isShown) return null;
            return (
              <G key={stroke.d} transform={transform}>
                <Path
                  testID="stroke"
                  d={stroke.d}
                  stroke={palette.cassis}
                  strokeWidth={8}
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeDasharray={[stroke.length, stroke.length * 2]}
                  strokeDashoffset={offset}
                  fill="none"
                />
              </G>
            );
          })}
          {sparks.map((spark) => {
            const at = sparkAt(spark, view);
            return at && <Circle key={spark.id} {...at} fill={palette.cassis} />;
          })}
        </G>
        {!isShort && passed < 10 && (
          <>
            <Circle cx={195} cy={397} r={waveAt(passed, 2.62)} fill={palette.litchi} />
            <Circle cx={195} cy={397} r={waveAt(passed, 2.7)} fill={palette.curacao} />
          </>
        )}
      </Svg>
    </View>
  );
}
