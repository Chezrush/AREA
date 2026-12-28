import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { i18n } from '@/i18n';
import { checkServer } from './checkServer';
import { ServerAddressProvider } from './ServerAddressProvider';
import { ServerScreen } from './ServerScreen';
import { saveServerAddress } from './serverAddressStore';

const mockRouter = { canGoBack: jest.fn(() => false), back: jest.fn(), replace: jest.fn() };
jest.mock('expo-router', () => ({
  useRouter: () => mockRouter,
  Stack: { Screen: () => null },
}));
jest.mock('./serverAddressStore', () => ({
  loadServerAddress: jest.fn(async () => null),
  saveServerAddress: jest.fn(async () => {}),
}));
jest.mock('./checkServer', () => ({ checkServer: jest.fn() }));
let mockSuggested = '';
jest.mock('./suggestedAddress', () => ({
  get suggestedAddress() {
    return mockSuggested;
  },
}));

const service = (id: string, name: string) => ({
  id,
  name: { en: name, fr: name },
  auth: { type: 'oauth2' as const },
  actions: [],
  reactions: [],
});
const found = {
  ok: true as const,
  address: 'http://10.0.2.2:8080',
  degraded: false,
  services: [service('github', 'GitHub'), service('weather', 'Weather')],
};

const mockedCheck = checkServer as jest.MockedFunction<typeof checkServer>;

/** A client without garbage-collection timers, which would keep Jest running after the tests. */
function queryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { gcTime: Number.POSITIVE_INFINITY },
      mutations: { gcTime: Number.POSITIVE_INFINITY },
    },
  });
}

async function renderScreen() {
  await render(
    <QueryClientProvider client={queryClient()}>
      <ServerAddressProvider>
        <ServerScreen />
      </ServerAddressProvider>
    </QueryClientProvider>,
  );
}

async function submit(address: string) {
  await fireEvent.changeText(screen.getByLabelText('Server address'), address);
  await fireEvent.press(screen.getByRole('button', { name: 'Check' }));
}

describe('ServerScreen', () => {
  beforeEach(async () => {
    mockSuggested = '';
    mockedCheck.mockReset();
    jest.mocked(saveServerAddress).mockClear();
    mockRouter.replace.mockClear();
    await i18n.changeLanguage('en');
  });

  it('checks the typed address and shows the services of the server', async () => {
    mockedCheck.mockResolvedValue(found);
    await renderScreen();

    await submit('10.0.2.2:8080');

    expect(await screen.findByText('AREA answers, with 2 services.')).toBeOnTheScreen();
    expect(screen.getByRole('header', { name: 'Server found' })).toBeOnTheScreen();
    expect(screen.getByText('GitHub, Weather')).toBeOnTheScreen();
    expect(mockedCheck).toHaveBeenCalledWith('10.0.2.2:8080');
    expect(saveServerAddress).toHaveBeenCalledWith('http://10.0.2.2:8080');

    await fireEvent.press(screen.getByRole('button', { name: 'Continue' }));
    expect(mockRouter.replace).toHaveBeenCalledWith('/');
  });

  it('warns when the server is only partly working', async () => {
    mockedCheck.mockResolvedValue({ ...found, degraded: true });
    await renderScreen();

    await submit('10.0.2.2:8080');

    expect(await screen.findByText(/some of its services are down/)).toBeTruthy();
  });

  it('says why the check failed, and tries again', async () => {
    mockedCheck.mockResolvedValue({ ok: false, reason: 'unreachable' });
    await renderScreen();

    await submit('10.0.2.2:9999');

    expect(await screen.findByText(/cannot be reached/)).toBeOnTheScreen();
    expect(saveServerAddress).not.toHaveBeenCalled();
    expect(screen.queryByRole('button', { name: 'Continue' })).toBeNull();

    mockedCheck.mockResolvedValue(found);
    await fireEvent.press(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByRole('button', { name: 'Continue' })).toBeOnTheScreen();
  });

  it('asks for a new check when the address changes', async () => {
    mockedCheck.mockResolvedValue(found);
    await renderScreen();
    await submit('10.0.2.2:8080');
    await screen.findByRole('button', { name: 'Continue' });

    await fireEvent.changeText(screen.getByLabelText('Server address'), '10.0.2.2:9999');
    expect(screen.getByRole('header', { name: 'Your server' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Continue' })).toBeNull();
  });

  it('checks the suggested address by itself, and can come back to it', async () => {
    mockSuggested = 'https://area.example.com';
    mockedCheck.mockResolvedValue({ ok: false, reason: 'unreachable' });
    await renderScreen();
    await screen.findByText(/cannot be reached/);
    expect(mockedCheck).toHaveBeenCalledWith('https://area.example.com');
    expect(screen.queryByRole('link')).toBeNull();

    await submit('10.0.2.2:9999');
    await fireEvent.press(
      await screen.findByRole('link', { name: 'Back to the suggested address' }),
    );
    await waitFor(() => expect(mockedCheck).toHaveBeenCalledTimes(3));
    expect(mockedCheck).toHaveBeenLastCalledWith('https://area.example.com');
  });

  it('speaks French when the device does', async () => {
    await i18n.changeLanguage('fr');
    mockedCheck.mockResolvedValue({ ok: false, reason: 'not_area' });
    await renderScreen();

    await fireEvent.changeText(screen.getByLabelText('Adresse du serveur'), 'example.com');
    await fireEvent.press(screen.getByRole('button', { name: 'Vérifier' }));

    expect(await screen.findByText(/ce n'est pas un serveur AREA/)).toBeTruthy();
  });
});
