import { Easing } from 'react-native';
import { softSpring, spring } from './motion';

/**
 * The opening of the app, as a function of time: a drop falls and becomes a stroke, the strokes
 * write the name, and the view moves back. Coordinates are those of the board, 390 by 844.
 * Not part of the public API.
 */

/** Seconds: the whole opening, and the short one where only the first A tilts. */
export const splashDuration = { full: 2.8, short: 0.9 } as const;

interface Stroke {
  d: string;
  length: number;
  /** When it starts to be drawn, and for how long. */
  draw: readonly [number, number];
  /** When its drop falls on the point `foot`. */
  fall?: number;
  /** It stands upright, then leans as the left stroke of an A. */
  lean?: number;
  /** It is pushed when its neighbour leans. */
  shake?: number;
  foot: number;
}

export const strokes: readonly Stroke[] = [
  { d: 'M4 42L20 12.5', length: 33.6, draw: [0.26, 0.55], fall: 0, lean: 0.86, foot: 4 },
  { d: 'M30.5 42V4', length: 38, draw: [0.37, 0.55], fall: 0.11, shake: 1.02, foot: 30.5 },
  {
    d: 'M46.5 42V4H59A10.75 10.75 0 0 1 59 25.5H46.5',
    length: 96.8,
    draw: [1.42, 0.5],
    fall: 1.16,
    foot: 46.5,
  },
  { d: 'M58.5 25.5L69.5 42', length: 19.8, draw: [1.66, 0.4], foot: 58.5 },
  { d: 'M85.5 42V4H105.5', length: 58, draw: [1.51, 0.45], fall: 1.25, foot: 85.5 },
  { d: 'M85.5 42H105.5', length: 20, draw: [1.6, 0.4], foot: 85.5 },
  { d: 'M85.5 23H102.5', length: 17, draw: [1.68, 0.4], foot: 85.5 },
  { d: 'M120 42L136 12.5', length: 33.6, draw: [1.6, 0.55], fall: 1.34, lean: 2.04, foot: 120 },
  { d: 'M146.5 42V4', length: 38, draw: [1.71, 0.55], fall: 1.45, shake: 2.2, foot: 146.5 },
];

/** The sparks of an impact: where, when, their size and where they fly. */
export const sparks = (
  [
    [
      4,
      0.26,
      [
        [1.3, -12.2, -2.8],
        [1.9, -4.5, -10.1],
        [1.9, 6.2, -13.6],
        [1.2, 12, -4.4],
      ],
    ],
    [
      30.5,
      0.37,
      [
        [1.2, -13.3, -3.3],
        [2, -6, -13.8],
        [1.1, 6.8, -15.6],
        [1.8, 12.6, -4.5],
      ],
    ],
    [
      46.5,
      1.42,
      [
        [1.2, -15.5, -6.6],
        [1.8, -0.8, -16.2],
        [1.7, 15.9, -5.8],
      ],
    ],
    [
      85.5,
      1.51,
      [
        [1.1, -10.3, -3.3],
        [1.8, -1, -13],
        [1.4, 11, -5],
      ],
    ],
    [
      120,
      1.6,
      [
        [1.3, -12, -3],
        [1.9, -4.5, -10],
        [1.9, 6, -13.5],
        [1.2, 12, -4.5],
      ],
    ],
    [
      146.5,
      1.71,
      [
        [1.2, -13, -3.3],
        [2, -6, -13.8],
        [1.1, 6.8, -15.6],
        [1.8, 12.6, -4.5],
      ],
    ],
  ] as const
).flatMap(([x, at, drops]) =>
  drops.map(([r, dx, dy]) => ({ id: `${x} ${dx} ${dy}`, x, at, r, dx, dy })),
);

const fallIn = Easing.bezier(0.5, 0, 0.9, 0.6);
const trace = Easing.bezier(0.15, 0.9, 0.25, 1);
const burst = Easing.bezier(0.1, 0.7, 0.4, 1);
const wave = Easing.bezier(0.5, 0, 0.1, 1);

const progress = (t: number, at: number, duration: number) =>
  Math.max(0, Math.min((t - at) / duration, 1));
const mix = (a: number, b: number, u: number) => a + (b - a) * u;

/** Interpolates between keyframes given as [time, ...values]. */
function keyframes(
  frames: readonly (readonly number[])[],
  p: number,
  ease = Easing.out(Easing.ease),
) {
  const next = frames.findIndex((frame) => (frame[0] ?? 0) >= p);
  const to = frames[Math.max(next, 1)] ?? frames[0] ?? [];
  const from = frames[Math.max(next, 1) - 1] ?? to;
  const span = (to[0] ?? 1) - (from[0] ?? 0);
  const u = ease(progress(p, from[0] ?? 0, span));
  return to.slice(1).map((value, i) => mix(from[i + 1] ?? value, value, u));
}

/** The transform and the dash of one stroke at time `t`. */
export function strokeAt(stroke: Stroke, t: number) {
  const moves: string[] = [];
  const { foot, fall, lean, shake } = stroke;
  if (fall !== undefined) {
    const p = progress(t, fall, 0.5);
    const [y = 0, sx = 1, sy = 1] = keyframes(
      [
        [0, -96, 0.75, 1.7],
        [0.52, 0, 0.75, 1.7],
        [0.64, 0, 1.7, 0.45],
        [0.84, 0, 0.9, 1.12],
        [1, 0, 1, 1],
      ],
      p,
      p < 0.52 ? fallIn : Easing.out(Easing.ease),
    );
    if (p < 1)
      moves.push(`translate(${foot} ${42 + y}) scale(${sx} ${sy}) translate(${-foot} -42)`);
  }
  if (lean !== undefined) {
    const angle = mix(-28.5, 0, spring(progress(t, lean, 0.78)));
    moves.push(`rotate(${angle} ${foot} 42)`);
  }
  if (shake !== undefined) {
    const [angle = 0] = keyframes(
      [
        [0, 0],
        [0.22, 9],
        [0.5, -4],
        [0.74, 1.6],
        [1, 0],
      ],
      progress(t, shake, 0.7),
    );
    moves.push(`rotate(${angle} ${foot} 42)`);
  }
  const [at, duration] = stroke.draw;
  // A dash of no length still shows as a dot, thanks to the round caps: that is the drop.
  const offset = stroke.length * 0.999 * (1 - trace(progress(t, at, duration)));
  return {
    transform: moves.join(' '),
    offset,
    isShown: stroke.fall !== undefined || t >= at,
  };
}

/** The view starts close on the first stroke and moves back. */
export function cameraAt(t: number): string {
  const p = softSpring(progress(t, 1.12, 0.8));
  return `translate(${mix(88, 40.7, p)} ${mix(282, 374.9, p)}) scale(${mix(6.2, 2.05, p)})`;
}

/** A spark at time `t`, or nothing before and after its flight. */
export function sparkAt({ x, at, r, dx, dy }: (typeof sparks)[number], t: number) {
  const p = progress(t, at, 0.5);
  if (p <= 0 || p >= 1) return;
  const u = burst(p);
  return { cx: x + dx * u, cy: 44 + dy * u, r: r * mix(1.4, 0, u) };
}

/** The two colours that open onto the app, as radii of circles. */
export const waveAt = (t: number, at: number): number => 490 * wave(progress(t, at, 0.62));
