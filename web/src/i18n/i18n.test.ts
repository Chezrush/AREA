import { describe, expect, it } from 'vitest';
import { pickLanguage } from './i18n';

describe('pickLanguage', () => {
  it('keeps the saved choice first', () => {
    expect(pickLanguage('fr', ['en-US'])).toBe('fr');
  });

  it('uses the first supported browser language when nothing valid is saved', () => {
    expect(pickLanguage(null, ['de-DE', 'fr-FR', 'en'])).toBe('fr');
    expect(pickLanguage('xx', ['fr-CA'])).toBe('fr');
  });

  it('falls back to English', () => {
    expect(pickLanguage(null, ['de-DE', 'es'])).toBe('en');
    expect(pickLanguage(null, [])).toBe('en');
  });
});
