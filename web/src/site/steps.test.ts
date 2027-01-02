import { describe, expect, it } from 'vitest';
import { createGesture, stopFrom } from './steps';

/** How many moves of the hand a list of events holds, one every 16 ms. */
function movesIn(deltas: number[], every = 16): number {
  const isNew = createGesture();
  return deltas.filter((delta, index) => isNew(delta, index * every)).length;
}

describe('a move of the hand', () => {
  const inertia = Array.from({ length: 80 }, (_, index) => Math.ceil(90 * 0.94 ** index));

  it('ends with the inertia of the trackpad', () => {
    expect(movesIn(inertia)).toBe(1);
    // Two events of a slow page can come as one.
    expect(movesIn(inertia.map((delta, index) => (index === 40 ? delta * 2 : delta)))).toBe(1);
  });

  it('goes on after a short pause of a slow page', () => {
    const isNew = createGesture();
    const moves = inertia.filter((delta, index) =>
      isNew(delta, index * 16 + (index > 30 ? 180 : 0)),
    );
    expect(moves).toHaveLength(1);
  });

  it('speeds up before it weakens', () => {
    expect(movesIn([2, 6, 14, 30, 55, 80, 90, ...inertia])).toBe(1);
  });

  it('starts again when the fingers push during the inertia, or turn back', () => {
    const end = inertia.slice(0, 60);
    expect(movesIn([...end, 2, 6, 14, 30, 55, 80, 90])).toBe(2);
    expect(movesIn([...end, 2, 3, 5, 8, 12, 18, 26, 36, 48, 60, 70])).toBe(2);
    expect(movesIn([...end, -5, -12, -20])).toBe(2);
  });

  it('starts again after a pause, and while a wheel keeps turning', () => {
    expect(movesIn([4, 4, 4], 200)).toBe(3);
    expect(movesIn(Array(9).fill(120), 50)).toBeGreaterThan(2);
    expect(movesIn(Array(9).fill(66.67), 100)).toBeGreaterThan(2);
  });
});

describe('the next stop', () => {
  const stops = [0, 500, 1000];

  it('is the one after or before the page, wherever it is', () => {
    expect(stopFrom(stops, 0, 10, 40)).toBe(500);
    expect(stopFrom(stops, 720, 10, 40)).toBe(1000);
    expect(stopFrom(stops, 720, -10, 40)).toBe(500);
    expect(stopFrom(stops, 500, -10, 40)).toBe(0);
  });

  it('is not the one where the page already is, give or take a little', () => {
    expect(stopFrom(stops, 470, 10, 40)).toBe(1000);
    expect(stopFrom(stops, 530, -10, 40)).toBe(0);
  });

  it('is nothing past the last one, until the page comes back to it', () => {
    expect(stopFrom(stops, 1000, 10, 40)).toBeUndefined();
    expect(stopFrom(stops, 1400, -100, 40)).toBeUndefined();
    expect(stopFrom(stops, 1060, -100, 40)).toBe(1000);
    expect(stopFrom(stops, 0, -10, 40)).toBeUndefined();
  });
});
