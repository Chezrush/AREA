import { Chain, type Frame, Pair, type Point } from '@area/ui-tokens/liquid';
import { useLayoutEffect, useRef, useSyncExternalStore } from 'react';
import { type Provider, providerLogos } from './ProviderLogo';
import type { DropColor } from './ServiceDrop';
import { tones } from './tones';

/** One service of a {@link FlowChain}. */
export interface FlowStep {
  id: string;
  mark: string;
  /** Draws the official logo instead of the letters. */
  provider?: Provider;
  /** Name of the service, written under its mark at size "xl". */
  name?: string;
  /** @deprecated The chain is one liquid: colour it with the `tone` of {@link FlowChainProps}. */
  color?: DropColor;
}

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
  /** "sm" for a row of a list, "lg" for a block, "xl" for a poster, such as a sign in page. */
  size?: keyof typeof geometry;
  /** The syrup of the liquid. Orgeat without it, as on a coloured block. */
  tone?: DropColor;
}

/** Radius of a drop, distance between drops (and between the two of a pair), depth of the side. */
const geometry = {
  sm: { r: 17, step: 41, pairStep: 62, depth: 4, glint: 3 },
  lg: { r: 28, step: 67, pairStep: 124, depth: 6, glint: 4 },
  xl: { r: 92, step: 203, pairStep: 250, depth: 14, glint: 10 },
} as const;

interface Shape {
  size: keyof typeof geometry;
  count: number;
  pair: boolean;
  k: number;
  live: boolean;
  eager: boolean;
}

const centres = ({ size, count, pair }: Shape): Point[] => {
  const { r, step, pairStep } = geometry[size];
  return Array.from({ length: count }, (_, i) => [r + i * (pair ? pairStep : step), r]);
};

function createLiquid(shape: Shape): Chain | Pair {
  const points = centres(shape);
  const { r } = geometry[shape.size];
  return shape.pair
    ? new Pair(points as [Point, Point], r, shape.k > 0, shape.eager)
    : new Chain(points, r, shape.k, shape.live);
}

const reducedMotion = '(prefers-reduced-motion: reduce)';
const media = () => (typeof matchMedia === 'function' ? matchMedia(reducedMotion) : undefined);

function useReducedMotion(): boolean {
  return useSyncExternalStore(
    (onChange) => {
      const query = media();
      query?.addEventListener('change', onChange);
      return () => query?.removeEventListener('change', onChange);
    },
    () => media()?.matches ?? false,
    () => false,
  );
}

/**
 * The paths are rendered in their final state. A change pours from the previous state, and a
 * running step keeps moving: both are painted straight on the paths, one frame at a time.
 */
function useLiquid(shape: Shape) {
  const { size, count, pair, k, live, eager } = shape;
  const svg = useRef<SVGSVGElement>(null);
  const engine = useRef<{ key: string; liquid: Chain | Pair }>(null);
  const reduced = useReducedMotion();

  useLayoutEffect(() => {
    const now = { size, count, pair, k, live, eager };
    const key = `${size} ${count} ${pair}`;
    if (engine.current?.key !== key) engine.current = { key, liquid: createLiquid(now) };
    const { liquid } = engine.current;
    if (liquid instanceof Pair) liquid.set(k > 0, eager);
    else liquid.set(k, live);
    // A broken pair only moves while it is being connected.
    const still = reduced || (pair && k === 0 && !eager);
    if (still) liquid.snap();

    const paint = () => {
      const frame = liquid.draw();
      for (const path of svg.current?.querySelectorAll<SVGPathElement>('[data-part]') ?? []) {
        path.setAttribute('d', frame[path.getAttribute('data-part') as keyof Frame]);
      }
    };
    paint();
    if (still) return;

    let last = performance.now();
    let id = 0;
    const next = (time: number) => {
      const dt = Math.max(0, Math.min((time - last) / 1000, 1 / 30));
      last = time;
      if (!liquid.tick(dt)) return;
      paint();
      id = requestAnimationFrame(next);
    };
    // A step of zero seconds tells whether anything moves, without moving it.
    if (liquid.tick(0)) id = requestAnimationFrame(next);
    return () => cancelAnimationFrame(id);
  }, [size, count, pair, k, live, eager, reduced]);

  return { svg, frame: createLiquid(shape).draw() };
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
  size = 'lg',
  tone,
}: FlowChainProps) {
  const count = steps.length;
  // An index outside the chain, such as the -1 of findIndex, means that no step is running.
  const active =
    activeIndex !== undefined && activeIndex >= 0 && activeIndex < count ? activeIndex : undefined;
  const live = !isOff && active !== undefined;
  const pair = count === 2 && isDisconnected !== undefined && !live && !isOff;
  let k = isOff ? -1 : Math.max(-1, Math.min(reached ?? active ?? count - 1, count - 1));
  if (pair) k = isDisconnected ? 0 : 1;
  const shape = { size, count, pair, k, live, eager: pair && isConnecting };
  const { svg, frame } = useLiquid(shape);
  const { r, depth, glint } = geometry[size];
  const points = centres(shape);
  const width = (points.at(-1)?.[0] ?? 0) + r;
  // Both drops of a broken pair are full.
  const full = pair ? 1 : k;

  return (
    <span
      role="img"
      aria-label={summary}
      // The poster chain is drawn smaller on a narrower screen, as on the sign in page.
      className={`inline-flex min-w-0 max-w-full ${size === 'xl' ? 'max-[1300px]:[zoom:0.78] max-[899px]:[zoom:0.42]' : ''} ${tone ? `${tones[tone]} [--liq-side:var(--tone-side)] [--liq-text:var(--tone-ink)] [--liq:var(--tone)]` : ''}`}
    >
      <svg
        ref={svg}
        aria-hidden="true"
        width={width}
        height={r * 2}
        viewBox={`0 0 ${width} ${r * 2}`}
        className="h-auto max-w-full overflow-visible"
      >
        {!pair &&
          points.map(([x, y], i) => (
            <circle
              key={steps[i]?.id}
              cx={x}
              cy={y}
              r={r * 0.88}
              className={
                isOff ? 'fill-(--creux-off,var(--area-off-cote))' : 'fill-(--creux,var(--area-s2))'
              }
            />
          ))}
        <path
          data-part="body"
          d={frame.body}
          transform={`translate(0 ${depth})`}
          className="fill-(--liq-side,var(--area-orgeat-cote))"
        />
        <path data-part="body" d={frame.body} className="fill-(--liq,var(--area-orgeat))" />
        <path data-part="core" d={frame.core} className="fill-pistache" />
        {tone && (
          <path
            data-part="glint"
            d={frame.glint}
            strokeWidth={glint}
            strokeLinecap="round"
            className="fill-none stroke-[rgb(255_255_255/0.8)]"
          />
        )}
        {steps.map((step, i) => {
          if (!step.provider) return null;
          const x = points[i]?.[0] ?? 0;
          // Over a name, the logo is smaller and higher, so that both can be read.
          const isNamed = size === 'xl' && step.name !== undefined;
          const y = (points[i]?.[1] ?? 0) - (isNamed ? 16 : 0);
          const disc = r * (isNamed ? 0.46 : 0.66);
          return (
            <g key={step.id} opacity={i <= full ? 1 : 0.55}>
              <circle cx={x} cy={y} r={disc} className="fill-orgeat" />
              <image
                href={providerLogos[step.provider]}
                x={x - disc * 0.68}
                y={y - disc * 0.68}
                width={disc * 1.36}
                height={disc * 1.36}
              />
            </g>
          );
        })}
        {steps.map((step, i) => (
          <text
            key={step.id}
            x={points[i]?.[0]}
            y={(points[i]?.[1] ?? 0) - (size === 'xl' && step.name ? 12 : 0)}
            textAnchor="middle"
            dominantBaseline="central"
            fontSize={r * 0.76}
            data-active={(live && i === active) || undefined}
            className={`font-web font-bold tracking-[-0.045em] transition-[fill] ${
              i <= full
                ? 'fill-(--liq-text,var(--area-cassis))'
                : 'fill-(--creux-ink,var(--area-ink-2))'
            }`}
          >
            {step.provider ? '' : step.mark}
            {size === 'xl' && step.name !== undefined && (
              <tspan
                x={points[i]?.[0]}
                dy="46"
                fontSize="17"
                className="font-semibold tracking-normal"
              >
                {step.name}
              </tspan>
            )}
          </text>
        ))}
      </svg>
    </span>
  );
}
