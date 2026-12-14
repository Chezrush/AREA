/// <reference types="node" />

import { readFileSync } from 'node:fs';
import { join } from 'node:path';

import { describe, expect, it } from '@jest/globals';

import { tokens } from './tokens';

const webTokens = readFileSync(join(__dirname, '../../../web/src/styles/tokens.css'), 'utf8');

/** Reads `--name: value;` from the web tokens. */
function webToken(name: string): string {
  const match = new RegExp(`--${name}:\\s*([^;]+);`).exec(webTokens);
  if (!match?.[1]) {
    throw new Error(`--${name} is missing from web/src/styles/tokens.css`);
  }
  return match[1].trim();
}

/** `colorTextMuted` → `color-text-muted`, `space4` → `space-4`. */
function webName(name: string): string {
  return name
    .replace(/([A-Z])/g, '-$1')
    .replace(/(\d+)/, '-$1')
    .toLowerCase();
}

/** rem on the web are 16 px at the default font size, the same as dp on Android. */
function toDp(value: string): number {
  return value.endsWith('rem') ? Number.parseFloat(value) * 16 : Number.parseFloat(value);
}

describe('tokens', () => {
  it.each(Object.entries(tokens).filter(([name]) => name.startsWith('color')))(
    '%s has the value of the web client',
    (name, value) => {
      expect(String(value).toLowerCase()).toBe(webToken(webName(name)).toLowerCase());
    },
  );

  it.each(
    Object.entries(tokens).filter(([name]) => /^(fontSize|space|radius|lineHeight)/.test(name)),
  )('%s has the value of the web client', (name, value) => {
    expect(value).toBe(toDp(webToken(webName(name))));
  });
});
