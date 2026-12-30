import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { getLocales } from 'expo-localization';
import * as SecureStore from 'expo-secure-store';
import { AppState, type AppStateStatus } from 'react-native';

import { i18n } from './index';
import { chooseLanguage, restoreLanguage } from './languagePreference';

jest.mock('expo-localization', () => ({ getLocales: jest.fn(() => [{ languageCode: 'en' }]) }));
jest.mock('expo-secure-store', () => ({ getItemAsync: jest.fn(), setItemAsync: jest.fn() }));

const saved = jest.mocked(SecureStore.getItemAsync);
const save = jest.mocked(SecureStore.setItemAsync);
const listeners = new Set<(state: AppStateStatus) => void>();

/** The phone changes to this language, then comes back to the app. */
async function phoneSpeaks(languageCode: string) {
  jest
    .mocked(getLocales)
    .mockReturnValue([{ languageCode }] as unknown as ReturnType<typeof getLocales>);
  for (const listener of listeners) listener('active');
  await new Promise<void>((resolve) => setImmediate(() => resolve()));
}

describe('the language of the app', () => {
  beforeEach(async () => {
    jest.spyOn(AppState, 'addEventListener').mockImplementation((_type, listener) => {
      listeners.add(listener);
      return { remove: () => listeners.delete(listener) };
    });
    save.mockReset().mockResolvedValue(undefined);
    await i18n.changeLanguage('en');
  });

  it('follows the phone until one is chosen, even when the store cannot be read', async () => {
    saved.mockRejectedValue(new Error('locked'));
    await restoreLanguage();
    await phoneSpeaks('fr');
    expect(i18n.language).toBe('fr');

    await chooseLanguage('en');
    expect(save).toHaveBeenCalledWith('area.language', 'en');
    await phoneSpeaks('fr');
    expect(i18n.language).toBe('en');

    await chooseLanguage('system');
    expect(i18n.language).toBe('fr');
    await phoneSpeaks('en');
    expect(i18n.language).toBe('en');
  });

  it('starts in the saved language and keeps it', async () => {
    saved.mockResolvedValue('fr');
    await restoreLanguage();
    expect(i18n.language).toBe('fr');
    await phoneSpeaks('en');
    expect(i18n.language).toBe('fr');
  });
});
