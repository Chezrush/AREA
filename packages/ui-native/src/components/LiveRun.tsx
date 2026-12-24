import { space } from '@area/ui-tokens';
import { type ReactNode, useEffect, useState } from 'react';
import { Animated, Text, useWindowDimensions, View } from 'react-native';
import { poster, type Tone, text, useTheme, useTone } from '../theme';
import { FlowChain, type FlowChainProps, flowGeometry } from './FlowChain';
import { BareContext, InkContext } from './ink';
import { nativeDriver, softSpring } from './motion';

/** Props of {@link LiveRun}. */
export interface LiveRunProps {
  /** The name of the AREA. */
  title: string;
  /** Such as what started the run and when. */
  meta?: string;
  /** The syrup of the AREA. */
  tone?: Tone;
  /** Such as a back button, a StatusBadge and a Switch. */
  header?: ReactNode;
  /** The chain of the run. It is drawn huge and slides to the running step. */
  chain: Omit<FlowChainProps, 'size' | 'tone'>;
  /** A StepList or a RunTimeline. */
  children: ReactNode;
  /** Keeps the content clear of the status bar. */
  topInset?: number;
}

/** A run followed as it goes: the chain in the colour of the AREA, its steps under it. */
export function LiveRun({
  title,
  meta,
  tone = 'mandarine',
  header,
  chain,
  children,
  topInset = 16,
}: LiveRunProps) {
  const { colors, isMotionReduced } = useTheme();
  const { tone: ground, ink } = useTone(tone);
  const { width: windowWidth } = useWindowDimensions();
  // The room it really has, such as one pane of a tablet; the window until that is measured.
  const [room, setRoom] = useState<number>();
  const width = room ?? windowWidth;
  const { r, step } = flowGeometry.xl;
  const last = chain.steps.length - 1;
  const at = Math.max(0, Math.min(chain.activeIndex ?? chain.reached ?? last, last));
  const goal = width / 2 - r - at * step;
  const [shift] = useState(() => new Animated.Value(goal));
  useEffect(() => {
    if (isMotionReduced) {
      shift.setValue(goal);
      return;
    }
    const slide = Animated.timing(shift, {
      toValue: goal,
      duration: 900,
      easing: softSpring,
      useNativeDriver: nativeDriver,
    });
    slide.start();
    return () => slide.stop();
  }, [goal, isMotionReduced, shift]);

  return (
    <View
      testID="live-run"
      style={{ flex: 1, backgroundColor: ground, paddingTop: topInset }}
      onLayout={({ nativeEvent }) => setRoom(nativeEvent.layout.width)}
    >
      <InkContext.Provider value={ink}>
        <View style={{ paddingHorizontal: 18, gap: space['3'] }}>
          {header}
          <Text accessibilityRole="header" style={[poster(52), { color: ink }]}>
            {title}
          </Text>
          {meta !== undefined && <Text style={[text.label, { color: ink }]}>{meta}</Text>}
        </View>
      </InkContext.Provider>
      <View style={{ height: r * 2 + 56, justifyContent: 'center', overflow: 'hidden' }}>
        <Animated.View style={{ width: r * 2 + step * last, transform: [{ translateX: shift }] }}>
          <FlowChain {...chain} size="xl" />
        </Animated.View>
      </View>
      <View
        style={{
          flexGrow: 1,
          backgroundColor: colors.ground,
          borderTopLeftRadius: 42,
          borderTopRightRadius: 42,
          paddingHorizontal: 18,
          paddingTop: 14,
          paddingBottom: 40,
        }}
      >
        <BareContext.Provider value="calm">{children}</BareContext.Provider>
      </View>
    </View>
  );
}
