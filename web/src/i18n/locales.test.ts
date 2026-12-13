import { describe, expect, it } from 'vitest';
import en from './en.json';
import fr from './fr.json';

// Lists every key as a dotted path, e.g. "home.title.default".
function keysOf(node: unknown, prefix = ''): string[] {
  if (typeof node !== 'object' || node === null) return [prefix];
  return Object.entries(node).flatMap(([key, value]) =>
    keysOf(value, prefix ? `${prefix}.${key}` : key),
  );
}

function valueAt(node: unknown, path: string): unknown {
  return path
    .split('.')
    .reduce<unknown>(
      (current, key) =>
        typeof current === 'object' && current !== null
          ? (current as Record<string, unknown>)[key]
          : undefined,
      node,
    );
}

describe('translation files', () => {
  it('declare the same keys in French and English', () => {
    expect(keysOf(en).sort()).toEqual(keysOf(fr).sort());
  });

  it.each([
    ['fr', fr],
    ['en', en],
  ])('have no empty text in %s', (_lang, messages) => {
    const empty = keysOf(messages).filter((key) => {
      const value = valueAt(messages, key);
      return typeof value !== 'string' || value.trim() === '';
    });
    expect(empty).toEqual([]);
  });
});
