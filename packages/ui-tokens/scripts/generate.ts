import { writeFileSync } from 'node:fs';
import { buildCss } from '../src/css.ts';
import { buildTs } from '../src/ts.ts';

writeFileSync(new URL('../tokens.css', import.meta.url), buildCss());
writeFileSync(new URL('../src/tokens.ts', import.meta.url), buildTs());
