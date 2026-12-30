import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import * as SecureStore from 'expo-secure-store';
import { Appearance, Platform } from 'react-native';

import { useSession } from '@/features/auth/SessionProvider';
import { fakeServer, fakeSession, withQueryClient } from '@/features/workflows/testing';
import { i18n } from '@/i18n';
import { ThemePreferenceProvider } from '@/theme/ThemePreferenceProvider';

import { SettingsScreen } from './SettingsScreen';

const mockRouter = { canGoBack: () => true, back: jest.fn(), push: jest.fn() };
jest.mock('expo-router', () => ({ useRouter: () => mockRouter }));
jest.mock('expo-secure-store', () => ({
  getItemAsync: jest.fn(async () => null),
  setItemAsync: jest.fn(async () => {}),
}));
jest.mock('@/features/auth/SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: 'http://10.0.2.2:8080', ready: true, setAddress: jest.fn() }),
}));

const signOut = jest.fn(async () => {});

async function renderScreen(logout: () => Response = () => new Response(null, { status: 204 })) {
  const server = fakeServer({
    'GET /api/v1/auth/me': () => Response.json({ id: 'u', email: 'ada@example.com' }),
    'POST /api/v1/auth/logout': logout,
  });
  jest.mocked(useSession).mockReturnValue({ ...fakeSession(), signOut });
  await render(
    withQueryClient(
      <ThemePreferenceProvider>
        <SettingsScreen />
      </ThemePreferenceProvider>,
    ),
  );
  return server;
}

describe.each(['ios', 'android'] as const)(
  'SettingsScreen, with the rows and the question of %s',
  (os) => {
    beforeEach(async () => {
      jest.replaceProperty(Platform, 'OS', os);
      signOut.mockClear();
      jest.mocked(SecureStore.setItemAsync).mockClear();
      await i18n.changeLanguage('en');
    });

    it('says who is logged in and opens the server', async () => {
      await renderScreen();
      expect(await screen.findByText('ada@example.com')).toBeOnTheScreen();
      await fireEvent.press(screen.getByRole('button', { name: 'Server address, 10.0.2.2:8080' }));
      expect(mockRouter.push).toHaveBeenCalledWith('/server');
    });

    it('opens the security screen', async () => {
      await renderScreen();
      await fireEvent.press(await screen.findByRole('button', { name: 'Security' }));
      expect(mockRouter.push).toHaveBeenCalledWith('/security');
    });

    it('asks before logging out', async () => {
      const server = await renderScreen();
      await fireEvent.press(await screen.findByRole('button', { name: 'Log out' }));
      expect(signOut).not.toHaveBeenCalled();
      await fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));

      await fireEvent.press(screen.getByRole('button', { name: 'Log out' }));
      const answers = await screen.findAllByRole('button', { name: 'Log out' });
      await fireEvent.press(answers[answers.length - 1] as (typeof answers)[number]);
      await waitFor(() => expect(signOut).toHaveBeenCalledTimes(1));
      expect(server.mock.calls.some(([request]) => (request as Request).method === 'POST')).toBe(
        true,
      );
    });
  },
);

describe('the choices of the profile, on Android', () => {
  beforeEach(async () => {
    jest.replaceProperty(Platform, 'OS', 'android');
    await i18n.changeLanguage('en');
  });

  it('changes the language at once', async () => {
    await renderScreen();
    await fireEvent.press(await screen.findByRole('button', { name: 'Language, System' }));
    await fireEvent.press(screen.getByRole('radio', { name: 'Français' }));
    await fireEvent.press(screen.getByRole('button', { name: 'OK' }));

    expect(await screen.findByRole('header', { name: 'Profil' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Langue, Français' })).toBeOnTheScreen();
    expect(SecureStore.setItemAsync).toHaveBeenCalledWith('area.language', 'fr');
  });

  it('changes the theme at once', async () => {
    const applied = jest.spyOn(Appearance, 'setColorScheme').mockImplementation(() => {});
    await renderScreen();
    await fireEvent.press(await screen.findByRole('button', { name: 'Theme, System' }));
    await fireEvent.press(screen.getByRole('radio', { name: 'Dark' }));
    await fireEvent.press(screen.getByRole('button', { name: 'OK' }));

    expect(await screen.findByRole('button', { name: 'Theme, Dark' })).toBeOnTheScreen();
    expect(applied).toHaveBeenLastCalledWith('dark');
    expect(SecureStore.setItemAsync).toHaveBeenCalledWith('area.theme', 'dark');
  });
});
