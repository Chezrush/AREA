import type { CSSProperties } from 'react';
import { type IconName, icons } from './icons.ts';

/**
 * A decorative icon, drawn inline so that nothing is loaded from the network. Clients that drop
 * SVG (Gmail, Outlook) show nothing: an icon never carries information on its own.
 */
export function Icon({
  name,
  style,
  className,
  x,
  y,
}: {
  name: IconName;
  style?: CSSProperties;
  className?: string;
  /** Position inside a larger drawing. */
  x?: number;
  y?: number;
}) {
  return (
    <svg
      className={className}
      x={x}
      y={y}
      width="18"
      height="18"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
      style={{ verticalAlign: '-4px', ...style }}
    >
      <path d={icons[name]} />
    </svg>
  );
}
