import { describe, expect, it } from 'vitest';
import { Chain, disc, glint, neck, oval, Pair, type Point } from './liquid';

const points: Point[] = [
  [20, 20],
  [70, 20],
  [120, 20],
];
const discs = (path: string) => path.match(/a/g)?.length ?? 0;
const settle = (liquid: Chain | Pair) => {
  for (let i = 0; i < 600; i++) if (!liquid.tick(1 / 60)) return true;
  return false;
};

describe('shapes', () => {
  it('draws a disc, an ellipse and a reflection', () => {
    expect(disc(10, 10, 5)).toBe('M5 10a5 5 0 1 1 10 0a5 5 0 1 1 -10 0Z');
    expect(disc(10, 10, 0.1)).toBe('');
    expect(oval(10, 10, 5, 2, 0)).toBe('M5 10A5 2 0 1 1 15 10A5 2 0 1 1 5 10Z');
    expect(glint(10, 10, 10)).toMatch(/^M2\.89 7\.96A7\.4 7\.4 0 0 1 /);
  });

  it('joins two drops by a neck, unless one swallows the other', () => {
    expect(neck([0, 0], 10, [40, 0], 10, 6)).toMatch(/^M.*C.*L.*C.*Z$/);
    expect(neck([0, 0], 20, [5, 0], 4, 6)).toBe('');
    expect(neck([0, 0], 10, [40, 0], 10, 0)).toBe('');
  });
});

describe('Chain', () => {
  it('fills the drops up to the step it reaches', () => {
    expect(discs(new Chain(points, 17, -1).draw().body)).toBe(0);
    expect(discs(new Chain(points, 17, 0).draw().body)).toBe(2);
    expect(discs(new Chain(points, 17, 2).draw().body)).toBe(6);
  });

  it('is still unless its step runs, which shows a core', () => {
    const still = new Chain(points, 17, 1);
    expect(still.draw().core).toBe('');
    expect(still.tick(1 / 60)).toBe(false);
    const running = new Chain(points, 17, 1, true);
    expect(running.draw().core).not.toBe('');
    expect(settle(running)).toBe(false);
  });

  it('pours to a new step, then stops in the final shape', () => {
    const chain = new Chain(points, 17, 0);
    chain.set(2, false);
    chain.tick(1 / 60);
    expect(chain.draw().body).not.toBe(new Chain(points, 17, 2).draw().body);
    expect(settle(chain)).toBe(true);
    expect(chain.draw()).toEqual(new Chain(points, 17, 2).draw());
  });

  it('stops moving on a running last step, which keeps its core', () => {
    const chain = new Chain(points, 17, 2, true);
    expect(chain.tick(0)).toBe(false);
    expect(chain.draw().core).not.toBe('');
  });

  it('holds with a single drop', () => {
    const chain = new Chain([[20, 20]], 17, 0, true);
    chain.tick(1 / 60);
    expect(chain.draw().body).not.toBe('');
  });
});

describe('Pair', () => {
  const two: [Point, Point] = [
    [20, 20],
    [120, 20],
  ];

  it('reaches from both sides while apart, and never joins', () => {
    const pair = new Pair(two, 17, false, true);
    expect(discs(pair.draw().body)).toBe(8);
    expect(settle(pair)).toBe(false);
    expect(discs(pair.draw().body)).toBe(8);
  });

  it('merges once joined, then stops', () => {
    const pair = new Pair(two, 17, false);
    pair.set(true, false);
    expect(settle(pair)).toBe(true);
    expect(pair.draw()).toEqual(new Pair(two, 17, true).draw());
    expect(discs(pair.draw().body)).toBe(4);
  });
});
