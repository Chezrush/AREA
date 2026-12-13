import { describe, expect, it, jest } from '@jest/globals';
import { getLocales } from 'expo-localization';

import en from './en.json';
import fr from './fr.json';
import { detectLanguage } from './index';

// The i18n module detects the language when it is imported, so the mock needs a value from the start.
jest.mock('expo-localization', () => ({ getLocales: jest.fn(() => [{ languageCode: 'en' }]) }));

const mockedGetLocales = getLocales as jest.MockedFunction<typeof getLocales>;

/** Flattens nested translations into dotted keys, e.g. `home.title.default`. */
function keysOf(tree: object, prefix = ''): string[] {
  return Object.entries(tree).flatMap(([key, value]) =>
    typeof value === 'object' && value !== null
      ? keysOf(value, `${prefix}${key}.`)
      : [`${prefix}${key}`],
  );
}

type Locale = ReturnType<typeof getLocales>[number];

/** Makes the mocked device report these languages, in order of preference. */
function deviceLanguages(first: string | null, ...rest: (string | null)[]) {
  const locale = (languageCode: string | null) => ({ languageCode }) as Locale;
  mockedGetLocales.mockReturnValue([locale(first), ...rest.map(locale)]);
}

describe('translations', () => {
  it('have the same keys in English and French', () => {
    expect(keysOf(fr).sort()).toEqual(keysOf(en).sort());
  });

  it('have no empty value', () => {
    for (const tree of [en, fr]) {
      expect(JSON.stringify(tree)).not.toMatch(/:""/);
    }
  });
});

describe('detectLanguage', () => {
  it('uses the device language when it is supported', () => {
    deviceLanguages('fr');
    expect(detectLanguage()).toBe('fr');
  });

  it('takes the first supported language in the device order', () => {
    deviceLanguages('de', 'fr', 'en');
    expect(detectLanguage()).toBe('fr');
  });

  it('falls back to English otherwise', () => {
    deviceLanguages('de', null);
    expect(detectLanguage()).toBe('en');
  });
});
