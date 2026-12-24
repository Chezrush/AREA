import { palette, radius } from '@area/ui-tokens';
import type { ReactNode } from 'react';
import { Animated, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { poster, text, useTheme } from '../theme';
import { softSpring, useEntrance, useLoop } from './motion';

/** The liquid neck that joins two steps, drawn on 140 by 56. */
const neck = 'M0 0C30 0 43 10 43 28S30 56 0 56H140C110 56 97 46 97 28S110 0 140 0Z';
/** The drip that hangs under the last step, drawn on 140 by 40. */
const drip = 'M24 0C52 0 58 10 60 26C61 42 79 42 80 26C82 10 88 0 116 0Z';

/** Props of {@link StepConnector}. */
export interface StepConnectorProps {
  /** The branch of a condition it starts, such as "yes" or "otherwise". */
  branch?: string;
  /** The run is going through it. */
  isLive?: boolean;
  /** The run went through it. */
  isDone?: boolean;
  /** It hangs under the trigger and takes its colour. */
  isFromTrigger?: boolean;
  /** The chain stops here: a drip and this word, such as "End". */
  endLabel?: string;
}

/** The dot that runs down a live neck. */
function Relay({ height }: { height: number }) {
  const turn = useLoop(900);
  const translateY = turn.interpolate({ inputRange: [0, 1], outputRange: [0, height - 14] });
  return (
    <Animated.View
      testID="relay"
      style={{
        position: 'absolute',
        top: 0,
        width: 14,
        height: 14,
        borderRadius: 7,
        backgroundColor: palette.cassis,
        transform: [{ translateY }],
      }}
    />
  );
}

/** The colour that runs down a neck when the run reaches it. It fills its parent. */
function Flow({ children }: { children: ReactNode }) {
  const run = useEntrance(900, 0, softSpring);
  return (
    <Animated.View
      pointerEvents="none"
      style={{
        position: 'absolute',
        top: -1,
        transformOrigin: 'top',
        transform: [{ scaleY: run }],
      }}
    >
      {children}
    </Animated.View>
  );
}

/**
 * What joins two steps of a chain, so that they read as one material. Put it right between them,
 * without any gap. A mobile app does not build chains: there is no button to insert a step.
 */
export function StepConnector({
  branch,
  isLive = false,
  isDone = false,
  isFromTrigger = false,
  endLabel,
}: StepConnectorProps) {
  const { colors } = useTheme();
  const base = isFromTrigger ? palette.mandarine : colors.s1;
  const isFilled = isDone || isLive;
  const isEnd = endLabel !== undefined;
  const isPlain = !isEnd && branch === undefined;
  const height = isEnd ? 40 : isPlain ? 34 : 84;
  // A plain neck is narrower than one that carries a branch or ends in a drip.
  const width = isPlain ? 110 : 140;
  const shape = (color: string, isUnder: boolean) => (
    <Svg
      width={width}
      height={height + 2}
      viewBox={isEnd ? '0 0 140 40' : '0 0 140 56'}
      preserveAspectRatio="none"
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
    >
      {/* The neck under a filled one is not the one that is read. */}
      <Path testID={isUnder ? 'neck-under' : 'neck'} d={isEnd ? drip : neck} fill={color} />
    </Svg>
  );
  return (
    <View style={{ alignSelf: 'stretch', alignItems: 'center' }}>
      <View
        style={{ alignSelf: 'stretch', height, alignItems: 'center', justifyContent: 'center' }}
      >
        <View style={{ position: 'absolute', top: -1 }}>{shape(base, isFilled)}</View>
        {isFilled && <Flow>{shape(palette.pistache, false)}</Flow>}
        {branch !== undefined && (
          <View
            style={{
              borderRadius: radius.full,
              backgroundColor: colors.ink,
              paddingHorizontal: 16,
              paddingTop: 8,
              paddingBottom: 9,
            }}
          >
            <Text style={[poster(22), { color: colors.ground }]}>{branch}</Text>
          </View>
        )}
        {isLive && branch === undefined && <Relay height={height} />}
      </View>
      {isEnd && (
        <Text style={[text.caption, { paddingTop: 8, color: colors.ink2 }]}>{endLabel}</Text>
      )}
    </View>
  );
}
