/// <reference types="node" />

import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

import { describe, expect, it } from '@jest/globals';

describe('the code of the app', () => {
  const root = join(__dirname, '../..');
  const files = ['app', 'src'].flatMap((folder) =>
    readdirSync(join(root, folder), { recursive: true, encoding: 'utf8' })
      .filter((file) => /\.tsx?$/.test(file) && !/\.test\.tsx?$/.test(file))
      .map((file) => join(folder, file)),
  );

  it('is found by this test', () => {
    expect(files).toContain(join('app', '_layout.tsx'));
  });

  it.each(files)('%s takes its colours from the tokens', (file) => {
    expect(readFileSync(join(root, file), 'utf8')).not.toMatch(
      /['"`](#[0-9a-f]{3,8}['"`]|(rgb|hsl)a?\()/i,
    );
  });
});
