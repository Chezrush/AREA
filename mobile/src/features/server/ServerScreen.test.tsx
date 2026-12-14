import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { i18n } from '@/i18n';
import { checkServer } from './checkServer';
import { ServerAddressProvider } from './ServerAddressProvider';
import { ServerScreen } from './ServerScreen';
import { saveServerAddress } from './serverAddressStore';

const mockRouter = { canGoBack: jest.fn(() => false), back: jest.fn(), replace: jest.fn() };
jest.mock('expo-router', () => ({ Stack: { Screen: () => null }, useRouter: () => mockRouter }));
jest.mock('./serverAddressStore', () => ({
  loadServerAddress: jest.fn(async () => null),
  saveServerAddress: jest.fn(async () => {}),
}));
jest.mock('./checkServer', () => ({ checkServer: jest.fn() }));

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
  await fireEvent.press(screen.getByRole('button', { name: 'Check the server' }));
}

describe('ServerScreen', () => {
  beforeEach(async () => {
    mockedCheck.mockReset();
    jest.mocked(saveServerAddress).mockClear();
    mockRouter.replace.mockClear();
    await i18n.changeLanguage('en');
  });

  it('checks the typed address and confirms the connection', async () => {
    mockedCheck.mockResolvedValue({ ok: true, address: 'http://10.0.2.2:8080', degraded: false });
    await renderScreen();

    await submit('10.0.2.2:8080');

    expect(await screen.findByText('Connected to http://10.0.2.2:8080.')).toBeTruthy();
    expect(mockedCheck).toHaveBeenCalledWith('10.0.2.2:8080');
    expect(saveServerAddress).toHaveBeenCalledWith('http://10.0.2.2:8080');

    await fireEvent.press(screen.getByRole('button', { name: 'Continue' }));
    expect(mockRouter.replace).toHaveBeenCalledWith('/');
  });

  it('warns when the server is only partly working', async () => {
    mockedCheck.mockResolvedValue({ ok: true, address: 'http://10.0.2.2:8080', degraded: true });
    await renderScreen();

    await submit('10.0.2.2:8080');

    expect(await screen.findByText(/some of its services are down/)).toBeTruthy();
  });

  it('shows a translated reason as an alert when the check fails', async () => {
    mockedCheck.mockResolvedValue({ ok: false, reason: 'unreachable' });
    await renderScreen();

    await submit('10.0.2.2:9999');

    expect(await screen.findByRole('alert')).toHaveTextContent(/cannot be reached/);
    expect(saveServerAddress).not.toHaveBeenCalled();
    expect(screen.queryByRole('button', { name: 'Continue' })).toBeNull();
  });

  it('speaks French when the device does', async () => {
    await i18n.changeLanguage('fr');
    mockedCheck.mockResolvedValue({ ok: false, reason: 'not_area' });
    await renderScreen();

    await fireEvent.changeText(screen.getByLabelText('Adresse du serveur'), 'example.com');
    await fireEvent.press(screen.getByRole('button', { name: 'Vérifier le serveur' }));

    expect(await screen.findByText(/ce n'est pas un serveur AREA/)).toBeTruthy();
  });
});
