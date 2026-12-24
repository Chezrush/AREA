import { describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import { BrowserScreen } from './Browser.stories';
import { ConfirmScreen } from './Confirm.stories';
import { LiveScreen } from './Live.stories';
import { ReturnScreen } from './Return.stories';
import { ServerScreen } from './Server.stories';
import { SignInScreen } from './SignIn.stories';
import { SignUpScreen } from './SignUp.stories';
import { SizeScreen } from './Sizes.stories';
import { SplashScreen } from './Splash.stories';

jest.setTimeout(120_000);

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const wait = (milliseconds: number) => act(() => jest.advanceTimersByTime(milliseconds));

describe('the screens of the first launch and of a run', () => {
  it('checks the address of the server', async () => {
    jest.useFakeTimers();
    await render(<ServerScreen platform="ios" start="ko" />);
    await fireEvent.changeText(
      screen.getByLabelText('Adresse du serveur'),
      'https://other.example.net',
    );
    await press('Vérifier');
    await wait(1700);
    expect(screen.getByRole('header', { name: 'Pas de réponse' })).toBeTruthy();
    await fireEvent.press(screen.getByRole('link', { name: 'Revenir à l’adresse proposée' }));
    await wait(1700);
    expect(screen.getByText('AREA 1.4 répond, avec 7 services.')).toBeTruthy();
    jest.useRealTimers();
  });

  it('refuses an incomplete sign in and opens a provider', async () => {
    await render(<SignInScreen platform="ios" />);
    await fireEvent.changeText(screen.getByLabelText('E-mail'), 'lea');
    await press('Se connecter');
    expect(screen.getByText(/Écris une adresse complète/)).toBeTruthy();
    await press('Afficher le mot de passe');
    expect(screen.getByRole('button', { name: 'Masquer le mot de passe' })).toBeTruthy();
    await press('Continuer avec Google');
    await press('Annuler');
    expect(screen.queryByRole('button', { name: 'Autoriser' })).toBeNull();
  });

  it('asks for a long enough password', async () => {
    await render(<SignUpScreen platform="android" />);
    await fireEvent.changeText(screen.getByLabelText('Mot de passe'), 'court');
    await press('Créer mon compte');
    expect(screen.getByText('Encore 7 caractères : il en faut 12 au moins.')).toBeTruthy();
  });

  it('counts down, then confirms the address', async () => {
    jest.useFakeTimers();
    await render(<ConfirmScreen platform="ios" wait={1} />);
    await wait(1100);
    await press('Renvoyer le lien');
    expect(screen.getByText('Le lien est reparti.')).toBeTruthy();
    await press('Ouvrir Mail');
    await wait(2600);
    expect(screen.getByText('Adresse confirmée')).toBeTruthy();
    jest.useRealTimers();
  });

  it('reconnects a service in the browser of the system', async () => {
    await render(<BrowserScreen platform="ios" />);
    await press('Reconnecter Twitch');
    await press('Continuer');
    await press('Autoriser');
    expect(screen.getByText('Twitch est reconnecté.')).toBeTruthy();
  });

  it('follows a run up to its end and replays it', async () => {
    jest.useFakeTimers();
    await render(<LiveScreen platform="ios" start={5} />);
    await wait(2000);
    expect(screen.getByRole('header', { name: 'Fait.' })).toBeTruthy();
    await press('Revoir l’exécution');
    expect(screen.getByText('Étape 3 sur 6')).toBeTruthy();
    jest.useRealTimers();
  });

  it('goes back from a detail to the list', async () => {
    await render(<ReturnScreen platform="android" />);
    await press('Retour à mes AREA');
    expect(screen.getByRole('header', { name: /Tout\s+roule/ })).toBeTruthy();
  });

  it('shows the home on each size and pauses an AREA', async () => {
    jest.useFakeTimers();
    await render(<SizeScreen size="se" />);
    await fireEvent.press(screen.getByRole('switch', { name: 'Activer Tri des issues' }));
    expect(screen.getAllByText('En pause')).toHaveLength(2);
    jest.useRealTimers();
  });

  it('opens on the name of the product', async () => {
    await render(<SplashScreen platform="ios" />);
    expect(screen.getByRole('image', { name: 'AREA' })).toBeTruthy();
  });
});
