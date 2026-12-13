import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { getLocales } from 'expo-localization';
import { AppState, type AppStateStatus } from 'react-native';

import en from './en.json';
import fr from './fr.json';
import { detectLanguage, followDeviceLanguage, i18n } from './index';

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

describe('followDeviceLanguage', () => {
  let onChange: (state: AppStateStatus) => void = () => {};
  const remove = jest.fn();

  beforeEach(async () => {
    jest.spyOn(AppState, 'addEventListener').mockImplementation((_type, listener) => {
      onChange = listener;
      return { remove };
    });
    deviceLanguages('en');
    await i18n.changeLanguage('en');
  });

  it('switches to the new device language when the app becomes active', async () => {
    const stop = followDeviceLanguage();
    deviceLanguages('fr');
    onChange('active');
    await new Promise<void>((resolve) => setImmediate(() => resolve()));
    expect(i18n.language).toBe('fr');
    stop();
    expect(remove).toHaveBeenCalled();
  });

  it('does nothing while the app is in the background', () => {
    followDeviceLanguage();
    deviceLanguages('fr');
    onChange('background');
    expect(i18n.language).toBe('en');
  });
});
