import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

const root = join(import.meta.dirname, '../../..');
const server = join(root, 'server/internal/gateway/shareimage');
const design = readFileSync(join(root, 'packages/ui-tokens/src/source.ts'), 'utf8').toUpperCase();

// The gateway draws the share images with copies of the design: its build cannot read packages/.
describe('copies of the design in the server', () => {
  it.each(readdirSync(join(server, 'assets/logos')))('logo %s', (name) => {
    expect(readFileSync(join(server, 'assets/logos', name))).toEqual(
      readFileSync(join(root, 'packages/ui-tokens/logos/png', name)),
    );
  });

  it('poster font', () => {
    expect(readFileSync(join(server, 'assets/fonts/AREAPoster-Black.ttf'))).toEqual(
      readFileSync(join(root, 'packages/ui-native/fonts/AREAPoster-Black.ttf')),
    );
  });

  const code = readFileSync(join(server, 'shareimage.go'), 'utf8');
  const colors = [
    ...code.matchAll(/(\w+)\s*= color\.NRGBA\{0x(\w\w), 0x(\w\w), 0x(\w\w), 0xFF\}/g),
  ].map(([, name, r, g, b]) => [name, `#${r}${g}${b}`] as const);

  it('finds the colors of the Go code', () => expect(colors).toHaveLength(7));

  it.each(colors)('color %s is %s', (name, hex) => {
    expect(design).toMatch(new RegExp(`\\b${name}\\b[^\\n]*${hex}`, 'i'));
  });
});
