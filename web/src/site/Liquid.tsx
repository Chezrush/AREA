import { disc, glint, neck } from '@area/ui';
import { Split } from 'lucide-react';
import type { ReactNode } from 'react';

/** A drop: where its centre is, and its radius. */
export type Drop = readonly [x: number, y: number, r: number];

/** Draws something on a drop. */
type Mark = (drop: Drop) => ReactNode;

interface LiquidProps {
  drops: readonly Drop[];
  width: number;
  height: number;
  /** Depth of the darker side, under the liquid. */
  depth: number;
  className?: string;
  /** What is drawn on each drop, such as the logo of a service. */
  marks: readonly Mark[];
  /** Shows, under the liquid, the place where each drop will land. */
  hasSockets?: boolean;
}

/**
 * Drops linked by necks, as `FlowChain` draws them, at any size. Each drop and each neck is an element
 * of its own, so that `site.css` can move them without a script: a neck stretches from its drop, and the
 * next drop leaves with its tip. It is decorative: the text beside it says the same.
 */
export function Liquid({ drops, width, height, depth, className, marks, hasSockets }: LiquidProps) {
  const body = (
    <>
      {drops.slice(1).map(([x, y, r], index) => {
        const [px, py, pr] = drops[index] ?? [x, y, r];
        return (
          <path
            key={x}
            className="site-neck"
            data-link={index + 1}
            d={neck([px, py], pr, [x, y], r, Math.min(r, pr) * 0.6)}
          />
        );
      })}
      {drops.map(([x, y, r], index) => (
        <path key={x} className="site-drop" data-link={index} d={disc(x, y, r)} />
      ))}
    </>
  );
  return (
    <svg
      aria-hidden="true"
      viewBox={`0 0 ${width} ${height}`}
      className={`overflow-visible ${className ?? ''}`}
    >
      {hasSockets &&
        drops.map(([x, y, r], index) => (
          <g key={x}>
            <circle cx={x} cy={y} r={r * 0.9} className="fill-(--socket)" />
            <g className="opacity-35">{marks[index]?.([x, y, r * 0.8])}</g>
          </g>
        ))}
      <g transform={`translate(0 ${depth})`} className="fill-(--liquid-side)">
        {body}
      </g>
      <g className="fill-(--liquid)">{body}</g>
      {drops.map(([x, y, r], index) => (
        <path
          key={x}
          className="site-glint fill-none stroke-[rgb(255_255_255/0.8)]"
          data-link={index}
          d={glint(x, y, r)}
          strokeWidth={r * 0.085}
          strokeLinecap="round"
        />
      ))}
      {marks.map((mark, index) => {
        const drop = drops[index];
        return (
          drop && (
            <g key={drop[0]} className="site-mark" data-link={index}>
              {mark(drop)}
            </g>
          )
        );
      })}
    </svg>
  );
}

/** The logo of a service on a drop. */
export const logoMark =
  (logo: string): Mark =>
  ([x, y, r]) => {
    const size = r * 0.84;
    return (
      <>
        <circle cx={x} cy={y} r={r * 0.68} className="fill-orgeat" />
        <image href={logo} x={x - size / 2} y={y - size / 2} width={size} height={size} />
      </>
    );
  };

/** The sign of a condition on a drop. */
export const conditionMark: Mark = ([x, y, r]) => {
  const size = r * 0.77;
  return (
    <>
      <circle cx={x} cy={y} r={r * 0.68} className="fill-pistache" />
      <Split x={x - size / 2} y={y - size / 2} size={size} className="text-cassis" />
    </>
  );
};
