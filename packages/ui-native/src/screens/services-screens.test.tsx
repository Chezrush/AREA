import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import { ThemeProvider } from '../theme';
import activate from './AnimActivate.stories';
import run from './AnimRun.stories';
import service from './AnimService.stories';
import { resetSession } from './area-sample';
import notifications from './Notifications.stories';
import services from './Services.stories';
import store from './Store.stories';
import { setTwitchConnected } from './services-sample';
import { browserDelay } from './twitch-card';

jest.setTimeout(120_000);

const later = (ms: number) => act(() => jest.advanceTimersByTime(ms));
const press = (name: string | RegExp, role: 'button' | 'tab' | 'switch' = 'button') =>
  fireEvent.press(screen.getByRole(role, { name }));

describe('screens of the services, the store, the notifications and the animations', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    resetSession();
    setTwitchConnected(false);
  });

  it('opens a service and reconnects Twitch', async () => {
    const Screen = services.component;
    await render(<Screen platform="ios" />);
    await press(/^Discord/);
    expect(screen.getByText('4 AREA en dépendent')).toBeOnTheScreen();
    await press('Fermer');
    await later(1000);
    await press('Reconnecter Twitch');
    await later(browserDelay);
    expect(screen.getByText(/C’est bon/)).toBeOnTheScreen();
    expect(screen.queryByText('À reconnecter')).toBeNull();
  });

  it('says why the access was refused, then lets the person try again', async () => {
    const Screen = store.component;
    await render(<Screen platform="ios" state="refused" lang="en" />);
    await press('Reconnect Twitch');
    await later(browserDelay);
    expect(screen.getByText(/did not give the access/)).toBeOnTheScreen();
    await press('Reconnect Twitch');
    await later(browserDelay);
    expect(screen.getByText(/All good/)).toBeOnTheScreen();
  });

  it('switches between the sections of the store', async () => {
    const Screen = store.component;
    await render(<Screen platform="android" />);
    expect(screen.getByText('Store officiel · 42 modèles')).toBeOnTheScreen();
    await press('Services', 'tab');
    expect(screen.getByText('Webhook')).toBeOnTheScreen();
  });

  it('asks the system for notifications and tells the answer', async () => {
    const Screen = notifications.component;
    await render(<Screen platform="ios" />);
    await press('Activer les notifications');
    await press('Autoriser');
    expect(screen.getByText('Notifications activées.')).toBeOnTheScreen();
  });

  it('turns an AREA on by itself and lets the person turn it off', async () => {
    const Screen = activate.component;
    await render(<Screen platform="ios" />);
    const name = 'Activer Mon artiste du moment';
    expect(screen.getByRole('switch', { name })).not.toBeChecked();
    await later(900);
    expect(screen.getByRole('switch', { name })).toBeChecked();
    await press(name, 'switch');
    await later(2000);
    expect(screen.getByRole('switch', { name })).not.toBeChecked();
  });

  it('follows a run to its end and replays it', async () => {
    const Screen = run.component;
    await render(<Screen platform="ios" />);
    for (let step = 0; step < 4; step += 1) await later(1400);
    expect(screen.getByText('Exécution réussie')).toBeOnTheScreen();
    await press('Rejouer');
    expect(screen.getByText('Étape 1 sur 4 en cours')).toBeOnTheScreen();
  });

  it('plays the connection again from the broken state, with motion reduced or not', async () => {
    const Screen = service.component;
    await render(
      <ThemeProvider scheme="light">
        <Screen platform="ios" />
      </ThemeProvider>,
    );
    await press('Mouvement réduit', 'switch');
    await press('Reconnecter Twitch');
    await later(browserDelay);
    expect(screen.queryByTestId('sparks', { includeHiddenElements: true })).toBeNull();
    await press('Rejouer');
    expect(screen.getByRole('button', { name: 'Reconnecter Twitch' })).toBeOnTheScreen();
  });
});
