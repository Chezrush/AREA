import { disc, type Frame, glint, neck, type Point } from '@area/ui-tokens/liquid';

/**
 * The frame of a finished chain `seconds` after it started: a wave runs through its drops, each a
 * little behind the one before. Not part of the public API.
 */
export function ripple(points: readonly Point[], radius: number, seconds: number): Frame {
  const size = (i: number) => radius * (1 + 0.07 * Math.sin(seconds * 4.2 - i * 0.95));
  let body = '';
  let light = '';
  points.forEach((at, i) => {
    body += disc(at[0], at[1], size(i));
    light += glint(at[0], at[1], size(i));
    const next = points[i + 1];
    if (next) body += neck(at, size(i), next, size(i + 1), radius * 0.6);
  });
  return { body, glint: light, core: '' };
}
