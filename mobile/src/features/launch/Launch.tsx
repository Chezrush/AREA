import { Splash, ThemeProvider } from '@area/ui-native';
import { isRunningInExpoGo } from 'expo';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { type ReactNode, useEffect, useState } from 'react';
import { AccessibilityInfo, Animated, StyleSheet, useAnimatedValue, View } from 'react-native';
import { wasOpenedBefore } from './firstLaunch';

// The launch screen of the system stays until the opening is drawn under it.
void SplashScreen.preventAutoHideAsync();
// Android would fade it over the first moments of the opening. Expo Go has no launch screen to set.
if (!isRunningInExpoGo()) SplashScreen.setOptions({ duration: 0 });

/** Milliseconds the opening takes to leave: the first screen is there 3 s after it started at most. */
const leaveDuration = 150;

/** Props of {@link Launch}. */
export interface LaunchProps {
  /** The app has read what it needs. The opening stays until then. */
  isReady: boolean;
  children: ReactNode;
}

/** Plays the opening above the app, which loads under it: long at first launch, then short. */
export function Launch({ isReady, children }: LaunchProps) {
  const [opening, setOpening] = useState<{ isShort: boolean; isStill: boolean }>();
  const [isPlayed, setPlayed] = useState(false);
  const [isGone, setGone] = useState(false);
  const opacity = useAnimatedValue(1);

  useEffect(() => {
    let isMounted = true;
    void Promise.all([
      // An unreadable store must not keep the app closed: the short opening is the safe one.
      wasOpenedBefore().catch(() => true),
      AccessibilityInfo.isReduceMotionEnabled().catch(() => false),
    ]).then(([isShort, isStill]) => {
      if (isMounted) setOpening({ isShort, isStill });
    });
    return () => {
      isMounted = false;
    };
  }, []);

  useEffect(() => {
    if (!isPlayed || !isReady) return;
    if (opening?.isStill) {
      setGone(true);
      return;
    }
    const leave = Animated.timing(opacity, {
      toValue: 0,
      duration: leaveDuration,
      useNativeDriver: true,
    });
    leave.start(({ finished }) => {
      if (finished) setGone(true);
    });
    return () => leave.stop();
  }, [isPlayed, isReady, opening, opacity]);

  return (
    <View style={{ flex: 1 }}>
      <View
        style={{ flex: 1 }}
        // Without it, the view is removed when it stops hiding, and the navigator is attached again.
        collapsable={false}
        accessibilityElementsHidden={!isGone}
        importantForAccessibility={isGone ? 'auto' : 'no-hide-descendants'}
      >
        {children}
      </View>
      {opening && !isGone ? (
        <Animated.View
          testID="opening"
          style={[StyleSheet.absoluteFill, { opacity }]}
          onLayout={() => SplashScreen.hide()}
        >
          {/* Its ground is orange in both themes. */}
          <StatusBar style="dark" />
          {/* Given here, reduced motion is known from the first frame. */}
          <ThemeProvider isMotionReduced={opening.isStill}>
            <Splash label="AREA" isShort={opening.isShort} onDone={() => setPlayed(true)} />
          </ThemeProvider>
        </Animated.View>
      ) : null}
    </View>
  );
}
