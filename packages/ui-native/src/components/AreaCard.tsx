import { radius, space } from '@area/ui-tokens';
import { Children, createContext, isValidElement, type ReactNode, useContext } from 'react';
import { Animated, Pressable, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { poster, type Tone, text, touchTarget, useTheme, useTone } from '../theme';
import { AreaBlockContext, InkContext } from './ink';
import { spring, useEntrance, useLoop } from './motion';
import { Pour } from './Pour';
import { useSquash } from './press';

/** Props of {@link AreaCard}. */
export interface AreaCardProps {
  name: string;
  /** Opens the AREA, from its name. The whole card is not pressable: it holds controls. */
  onPress?: () => void;
  /** A FlowChain. */
  chain: ReactNode;
  /** A StatusBadge. */
  status?: ReactNode;
  /** Such as the last run. */
  meta?: string;
  /** A Switch or a menu button. */
  actions?: ReactNode;
  /** The block dries up. Say it in words too, with `status`. */
  isPaused?: boolean;
  /** The syrup of this AREA. */
  tone?: Tone;
  /** The AREA cannot run until someone acts: the block turns grenadine, even when paused. */
  needsAction?: boolean;
  /** What the AREA does, in a sentence. */
  description?: string;
  /** The services in order, in words. */
  services?: string;
  /** Why it needs an action. */
  notice?: string;
  /** The action it needs, such as a button that reconnects a service. */
  callToAction?: ReactNode;
}

/** Where a block is in its stack. */
const PlaceContext = createContext({ isUnder: false, isLast: false });

/** Left edge, width and length of each drip under a block. */
const drips = [
  {
    at: 0.6,
    drops: [
      [0, 20, 26],
      [32, 13, 13],
    ],
  },
  {
    at: 0.61,
    drops: [
      [0, 13, 14],
      [25, 20, 28],
    ],
  },
  {
    at: 0.6,
    drops: [
      [0, 20, 22],
      [33, 12, 12],
    ],
  },
] as const;

/** The same AREA always drips the same way. */
function dripsOf(name: string) {
  const sum = [...name].reduce((total, letter) => total + letter.charCodeAt(0), 0);
  return drips[sum % drips.length] ?? drips[0];
}

/** The radius of the hollow between a drip and the edge of its block. */
const flare = 12;

/** One drip as a path, from the edge of the block at the top. */
function drip(width: number, length: number) {
  const round = Math.max(flare, length + 1 - width / 2);
  const bottom = length + 1 - round;
  return `M0 0A${flare} ${flare} 0 0 1 ${flare} ${flare}V${round}A${width / 2} ${bottom} 0 0 0 ${flare + width} ${round}V${flare}A${flare} ${flare} 0 0 1 ${flare * 2 + width} 0Z`;
}

function Drip({ left, width, length, color, index }: DripProps) {
  const turn = useLoop(3400);
  // It runs down once when the block fills, one drop after the other.
  const fall = useEntrance(1100, 160 + index * 70, spring);
  // Each drip swells once a turn, a third of a turn after the one before.
  const swell = Animated.modulo(Animated.add(turn, (index * 0.32) % 1), 1).interpolate({
    inputRange: [0, 0.6, 0.8, 1],
    outputRange: [1, 1, 1.28, 1],
  });
  return (
    <Animated.View
      style={{
        position: 'absolute',
        top: -1,
        left: left - flare,
        transformOrigin: 'top',
        transform: [{ scaleY: Animated.multiply(fall, swell) }],
      }}
    >
      <Svg width={width + flare * 2} height={length + 2}>
        <Path d={drip(width, length)} fill={color} />
      </Svg>
    </Animated.View>
  );
}

interface DripProps {
  left: number;
  width: number;
  length: number;
  color: string;
  index: number;
}

/** One AREA of a list, as a block of its syrup. Put blocks in an {@link AreaStack}. */
export function AreaCard({
  name,
  onPress,
  chain,
  status,
  meta,
  actions,
  isPaused = false,
  tone = 'mandarine',
  needsAction = false,
  description,
  services,
  notice,
  callToAction,
}: AreaCardProps) {
  const { colors } = useTheme();
  const { isUnder, isLast } = useContext(PlaceContext);
  const colour: Tone = needsAction ? 'grenadine' : tone;
  const dry = isPaused && !needsAction;
  const syrup = useTone(colour);
  const off = useTone('off');
  const ink = dry ? off.ink : syrup.ink;
  const { at, drops } = dripsOf(name);
  const squash = useSquash();
  const title = (
    <Text accessibilityRole="header" aria-level={3} style={[poster(34), { color: ink }]}>
      {name}
    </Text>
  );
  const line = { ...text.label, color: ink };
  return (
    // The block gives under any touch, its controls included; the touch still reaches them.
    <Animated.View testID="area-card" style={squash.style} {...squash.touch}>
      <View
        style={{
          borderRadius: radius.block,
          overflow: 'hidden',
          backgroundColor: colors.off,
          paddingHorizontal: 20,
          paddingTop: isUnder ? 52 : 20,
          paddingBottom: 22,
        }}
      >
        {/* The colour pours from the switch, and dries back into it. */}
        <Pour color={syrup.tone} isOn={!dry} origin={(width) => [width - 54, isUnder ? 74 : 42]} />
        <InkContext.Provider value={ink}>
          <AreaBlockContext.Provider value={true}>
            <View
              style={{
                flexDirection: 'row',
                flexWrap: 'wrap',
                alignItems: 'flex-start',
                justifyContent: 'space-between',
                gap: 14,
              }}
            >
              <View style={{ flexGrow: 1, flexShrink: 1, flexBasis: '60%' }}>
                {onPress ? (
                  <Pressable
                    accessibilityRole="link"
                    accessibilityLabel={name}
                    onPress={onPress}
                    style={({ pressed }) => ({
                      minHeight: touchTarget,
                      opacity: pressed ? 0.7 : 1,
                    })}
                  >
                    {title}
                  </Pressable>
                ) : (
                  title
                )}
              </View>
              {actions}
            </View>
            {description !== undefined && (
              <Text style={[text.body, { marginTop: space['2'], fontWeight: '500', color: ink }]}>
                {description}
              </Text>
            )}
            {(status !== undefined || meta !== undefined) && (
              <View
                style={{
                  flexDirection: 'row',
                  flexWrap: 'wrap',
                  alignItems: 'center',
                  columnGap: space['3'],
                  rowGap: 6,
                  marginTop: space['3'],
                }}
              >
                {status}
                {meta !== undefined && (
                  <Text style={[line, { fontVariant: ['tabular-nums'] }]}>{meta}</Text>
                )}
              </View>
            )}
            <View style={{ marginTop: 20, marginBottom: 6, alignItems: 'center' }}>{chain}</View>
            {services !== undefined && (
              <Text style={[line, { marginTop: 14, fontWeight: '600' }]}>{services}</Text>
            )}
            {notice !== undefined && (
              <Text style={[text.body, { marginTop: 14, fontWeight: '500', color: ink }]}>
                {notice}
              </Text>
            )}
            {callToAction !== undefined && <View style={{ marginTop: 14 }}>{callToAction}</View>}
          </AreaBlockContext.Provider>
        </InkContext.Provider>
      </View>
      {!isLast && !dry && (
        <View
          testID="drips"
          pointerEvents="none"
          accessibilityElementsHidden
          importantForAccessibility="no-hide-descendants"
          style={{ position: 'absolute', top: '100%', left: `${at * 100}%`, height: 0 }}
        >
          {drops.map(([left, width, length], i) => (
            <Drip
              key={left}
              index={i}
              left={left}
              width={width}
              length={length}
              color={syrup.tone}
            />
          ))}
        </View>
      )}
    </Animated.View>
  );
}

/** Props of {@link AreaStack}. */
export interface AreaStackProps {
  /** Names the list, such as "All AREAs". */
  label: string;
  /** AreaCard elements, each with a key. */
  children: ReactNode;
  /** What is shown dates from the last connection: it all fades. */
  isStale?: boolean;
}

/** A list of blocks that pile up: each one drips over the next, which slides under it. */
export function AreaStack({ label, children, isStale }: AreaStackProps) {
  const blocks = Children.toArray(children).filter(isValidElement);
  return (
    <View accessibilityRole="list" accessibilityLabel={label} style={isStale && { opacity: 0.55 }}>
      {blocks.map((block, i) => (
        <View key={block.key} style={{ marginTop: i === 0 ? 0 : -30, zIndex: blocks.length - i }}>
          <PlaceContext.Provider value={{ isUnder: i > 0, isLast: i === blocks.length - 1 }}>
            {block}
          </PlaceContext.Provider>
        </View>
      ))}
    </View>
  );
}
