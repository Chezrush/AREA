import { describe, expect, it } from '@jest/globals';
import { ThemeProvider, useTheme } from './index';

describe('the package entry', () => {
  it('gives the theme to its clients', () => {
    expect(ThemeProvider).toBeDefined();
    expect(useTheme).toBeDefined();
  });
});
