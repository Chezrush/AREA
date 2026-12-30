import { font, palette } from '@area/ui-tokens';
import { Chain, type Frame, Pair, type Point } from '@area/ui-tokens/liquid';
import { useContext, useEffect, useRef, useState } from 'react';
import { Platform, View } from 'react-native';
import Svg, { Circle, G, Path, Image as SvgImage, Text as SvgText } from 'react-native-svg';
import { type Tone, tones, useTheme } from '../theme';
import { AreaBlockContext } from './ink';
import { type Provider, providerLogos } from './ProviderLogo';
import { ripple } from './ripple';

/** One service of a {@link FlowChain}. */
export interface FlowStep {
  id: string;
  mark: string;
  /** Draws the official logo instead of the letters. */
  provider?: Provider;
}

/**
 * Radius of a drop, distance between drops, radius and distance for a pair, depth of the side,
 * width of the reflection. `md` is the chain of a block, `lg` of a finished run, `xl` of a run
 * followed live.
 */
export const flowGeometry = {
  xs: { r: 12, step: 30, pairR: 12, pairStep: 30, depth: 3, glint: 2 },
  sm: { r: 17, step: 41, pairR: 17, pairStep: 62, depth: 4, glint: 3 },
  md: { r: 23, step: 56, pairR: 46, pairStep: 166, depth: 5, glint: 4 },
  lg: { r: 28, step: 59, pairR: 28, pairStep: 124, depth: 6, glint: 4 },
  // The pair of a card of the store: two large drops that touch.
  card: { r: 30, step: 62, pairR: 30, pairStep: 70, depth: 6, glint: 4 },
  xl: { r: 60, step: 146, pairR: 60, pairStep: 246, depth: 9, glint: 6 },
} as const;

// An SVG does not take the system font of the platform on its own in a browser.
const letters = Platform.select({ web: { fontFamily: font.web }, default: {} });

/** Props of {@link FlowChain}. */
export interface FlowChainProps {
  steps: readonly FlowStep[];
  /** The chain in words, such as "Gmail, then Discord". */
  summary: string;
  /** Index of the step running now: a core pushes forward from it. */
  activeIndex?: number;
  /** Index of the last step the liquid reaches. Defaults to the running step, else to the last. */
  reached?: number;
  /** Paused: the liquid drains and only dark discs stay. */
  isOff?: boolean;
  /** A chain of two steps whose link is broken: the drops reach for each other. */
  isDisconnected?: boolean;
  /** The broken link is being repaired: the drops try harder. */
  isConnecting?: boolean;
  size?: keyof typeof flowGeometry;
  /** The syrup of the liquid. Orgeat without it, as on a coloured block. */
  tone?: Exclude<Tone, 'off'>;
  /** A run that went well: a wave runs through the whole chain. */
  isRippling?: boolean;
}

interface Shape {
  r: number;
  step: number;
  count: number;
  pair: boolean;
  k: number;
  live: boolean;
  eager: boolean;
}

const centres = ({ r, step, count }: Pick<Shape, 'r' | 'step' | 'count'>): Point[] =>
  Array.from({ length: count }, (_, i) => [r + i * step, r]);

function createLiquid(shape: Shape): Chain | Pair {
  const points = centres(shape);
  return shape.pair
    ? new Pair(points as [Point, Point], shape.r, shape.k > 0, shape.eager)
    : new Chain(points, shape.r, shape.k, shape.live);
}

/** The paths of the liquid: they move while a step runs, pour when it changes, else rest. */
function useLiquid(shape: Shape): Frame {
  const { r, step, count, pair, k, live, eager } = shape;
  const { isMotionReduced } = useTheme();
  const engine = useRef<{ key: string; liquid: Chain | Pair }>(null);
  const [frame, setFrame] = useState<Frame>(() => createLiquid(shape).draw());

  useEffect(() => {
    const now = { r, step, count, pair, k, live, eager };
    const key = `${r} ${step} ${count} ${pair}`;
    if (engine.current?.key !== key) engine.current = { key, liquid: createLiquid(now) };
    const { liquid } = engine.current;
    if (liquid instanceof Pair) liquid.set(k > 0, eager);
    else liquid.set(k, live);
    // A broken pair only moves while it is being connected.
    const still = isMotionReduced || (pair && k === 0 && !eager);
    if (still) liquid.snap();
    setFrame(liquid.draw());
    if (still) return;

    let last = performance.now();
    let id = 0;
    const next = (time: number) => {
      const dt = Math.max(0, Math.min((time - last) / 1000, 1 / 30));
      last = time;
      if (!liquid.tick(dt)) return;
      setFrame(liquid.draw());
      id = requestAnimationFrame(next);
    };
    // A step of zero seconds tells whether anything moves, without moving it.
    if (liquid.tick(0)) id = requestAnimationFrame(next);
    return () => cancelAnimationFrame(id);
  }, [r, step, count, pair, k, live, eager, isMotionReduced]);

  return frame;
}

/** The frame of the wave while `isOn` and motion is allowed. */
function useRipple(shape: Shape, isOn: boolean): Frame | undefined {
  const { r, step, count } = shape;
  const { isMotionReduced } = useTheme();
  const [frame, setFrame] = useState<Frame>();
  const isMoving = isOn && !isMotionReduced;
  useEffect(() => {
    if (!isMoving) return;
    const points = centres({ r, step, count });
    const start = performance.now();
    let id = requestAnimationFrame(function next(time) {
      setFrame(ripple(points, r, (time - start) / 1000));
      id = requestAnimationFrame(next);
    });
    return () => cancelAnimationFrame(id);
  }, [r, step, count, isMoving]);
  return isMoving ? frame : undefined;
}

/** The services of an AREA in order, as drops of one liquid. */
export function FlowChain({
  steps,
  summary,
  activeIndex,
  reached,
  isOff = false,
  isDisconnected,
  isConnecting = false,
  size = 'md',
  tone,
  isRippling = false,
}: FlowChainProps) {
  const { colors } = useTheme();
  const isInBlock = useContext(AreaBlockContext);
  const count = steps.length;
  // An index outside the chain, such as the -1 of findIndex, means that no step is running.
  const active =
    activeIndex !== undefined && activeIndex >= 0 && activeIndex < count ? activeIndex : undefined;
  const live = !isOff && active !== undefined;
  const pair = count === 2 && isDisconnected !== undefined && !live && !isOff;
  let k = isOff ? -1 : Math.max(-1, Math.min(reached ?? active ?? count - 1, count - 1));
  if (pair) k = isDisconnected ? 0 : 1;
  const geometry = flowGeometry[size];
  const r = pair ? geometry.pairR : geometry.r;
  const step = pair ? geometry.pairStep : geometry.step;
  const shape = { r, step, count, pair, k, live, eager: pair && isConnecting };
  const poured = useLiquid(shape);
  // Only a full chain at rest ripples.
  const wave = useRipple(shape, isRippling && !live && !pair && k === count - 1);
  const frame = wave ?? poured;
  const points = centres(shape);
  const width = (points.at(-1)?.[0] ?? 0) + r;
  // Room for the swell of a drop, which goes past its radius.
  const room = r * 0.2;
  const box = { width: width + room * 2, height: r * 2 + room * 2 };
  // Both drops of a broken pair are full.
  const full = pair ? 1 : k;
  const liquid = tone ? tones[tone].tone : palette.orgeat;
  const side = tone ? tones[tone].side : palette.orgeatCote;
  const text = tone ? tones[tone].ink : palette.cassis;
  const hollow = isOff
    ? { disc: colors.offCote, ink: colors.offInk }
    : isInBlock
      ? { disc: palette.cassis, ink: '#E9CDD4' }
      : { disc: colors.s2, ink: colors.ink2 };

  return (
    <View
      accessible
      accessibilityRole="image"
      accessibilityLabel={summary}
      // Keeps its drawn size, and shrinks when the screen is narrower.
      style={{
        width: '100%',
        maxWidth: box.width,
        // The ratio is applied to the width before its maximum: a short chain would be too tall.
        maxHeight: box.height,
        margin: -room,
        aspectRatio: box.width / box.height,
      }}
    >
      <Svg width="100%" height="100%" viewBox={`${-room} ${-room} ${box.width} ${box.height}`}>
        {!pair &&
          points.map(([x, y], i) => (
            <Circle key={steps[i]?.id} cx={x} cy={y} r={r * 0.88} fill={hollow.disc} />
          ))}
        <G translateY={geometry.depth}>
          <Path d={frame.body} fill={side} />
        </G>
        <Path testID="liquid" d={frame.body} fill={liquid} />
        <Path d={frame.core} fill={palette.pistache} />
        {tone && (
          <Path
            d={frame.glint}
            stroke="#FFFFFF"
            strokeOpacity={0.8}
            strokeWidth={geometry.glint}
            strokeLinecap="round"
            fill="none"
          />
        )}
        {steps.map((item, i) => {
          if (!item.provider) return null;
          const x = points[i]?.[0] ?? 0;
          const y = points[i]?.[1] ?? 0;
          return (
            <G key={item.id} opacity={i <= full ? 1 : 0.55}>
              <Circle cx={x} cy={y} r={r * 0.66} fill={palette.orgeat} />
              <SvgImage
                href={providerLogos[item.provider]}
                x={x - r * 0.45}
                y={y - r * 0.45}
                width={r * 0.9}
                height={r * 0.9}
              />
            </G>
          );
        })}
        {steps.map((item, i) => (
          <SvgText
            key={item.id}
            x={points[i]?.[0] ?? 0}
            y={(points[i]?.[1] ?? 0) + r * 0.76 * 0.36}
            textAnchor="middle"
            {...letters}
            fontSize={r * 0.76}
            fontWeight="700"
            letterSpacing={-r * 0.034}
            fill={i <= full ? text : hollow.ink}
          >
            {item.provider ? '' : item.mark}
          </SvgText>
        ))}
      </Svg>
    </View>
  );
}
