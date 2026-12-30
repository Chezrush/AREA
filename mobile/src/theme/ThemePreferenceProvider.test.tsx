import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import * as SecureStore from 'expo-secure-store';
import { Appearance } from 'react-native';

import { ThemePreferenceProvider, useThemePreference } from './ThemePreferenceProvider';

jest.mock('expo-secure-store', () => ({ getItemAsync: jest.fn(), setItemAsync: jest.fn() }));

const saved = jest.mocked(SecureStore.getItemAsync);
const applied = jest.spyOn(Appearance, 'setColorScheme');

async function start() {
  const { result } = await renderHook(useThemePreference, { wrapper: ThemePreferenceProvider });
  await waitFor(() => expect(result.current.ready).toBe(true));
  return result;
}

describe('ThemePreferenceProvider', () => {
  beforeEach(() => {
    applied.mockReset();
    jest.mocked(SecureStore.setItemAsync).mockReset().mockResolvedValue(undefined);
  });

  it('follows the phone when nothing is saved', async () => {
    saved.mockResolvedValue(null);
    const theme = await start();

    expect(theme.current.preference).toBe('system');
    expect(applied).toHaveBeenLastCalledWith('unspecified');
  });

  it('applies the saved choice at start up', async () => {
    saved.mockResolvedValue('dark');
    const theme = await start();

    expect(theme.current.preference).toBe('dark');
    expect(applied).toHaveBeenLastCalledWith('dark');
  });

  it('follows the phone when the choice is unknown or cannot be read', async () => {
    saved.mockResolvedValue('sepia');
    expect((await start()).current.preference).toBe('system');

    saved.mockRejectedValue(new Error('locked'));
    expect((await start()).current.preference).toBe('system');
  });

  it('applies and saves a new choice', async () => {
    saved.mockResolvedValue(null);
    const theme = await start();

    await act(() => theme.current.setPreference('light'));

    expect(theme.current.preference).toBe('light');
    expect(applied).toHaveBeenLastCalledWith('light');
    expect(SecureStore.setItemAsync).toHaveBeenCalledWith('area.theme', 'light');
  });
});
