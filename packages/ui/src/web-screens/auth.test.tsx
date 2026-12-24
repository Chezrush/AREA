import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AuthScreenProps } from './auth-kit';
import confirmEmail from './ConfirmEmail.stories';
import forgotPassword from './ForgotPassword.stories';
import signIn from './SignIn.stories';
import signUp from './SignUp.stories';
import tooMany from './TooManyAttempts.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(() => {
  cleanup();
  window.sessionStorage.clear();
});

const open = (meta: { component?: unknown }, props: AuthScreenProps & Record<string, unknown>) =>
  render(createElement(meta.component as FC<typeof props>, props));

describe('signed-out screens', () => {
  it('asks for a full address and a password, and says when they do not match', async () => {
    open(signIn, {});
    const email = screen.getByLabelText('E-mail');
    await userEvent.clear(email);
    await userEvent.type(email, 'lea{Enter}');
    expect(screen.getByText(/Entre une adresse complète/)).toBeDefined();
    expect(screen.getByText('Entre ton mot de passe.')).toBeDefined();
    await userEvent.type(email, '@example.com');
    await userEvent.type(screen.getByLabelText('Mot de passe'), 'wrong{Enter}');
    expect(screen.getByText(/ne correspond pas à cet e-mail/)).toBeDefined();
  });

  it('refuses a weak password, then accepts the account', async () => {
    open(signUp, {});
    await userEvent.click(screen.getByRole('button', { name: 'Créer mon compte' }));
    expect(screen.getByText('Entre ton prénom et ton nom.')).toBeDefined();
    expect(screen.getByText(/Il faut au moins 12 caractères/)).toBeDefined();
    await userEvent.type(screen.getByLabelText('Mot de passe'), 'sirop-de-grenadine');
    expect(screen.queryByText(/Il faut au moins 12 caractères/)).toBeNull();
  });

  it('confirms the address once the link is opened', () => {
    open(confirmEmail, {});
    expect(screen.getByRole('button', { name: 'Renvoyer le lien' })).toHaveProperty(
      'disabled',
      true,
    );
    fireEvent.click(screen.getByRole('button', { name: 'J’ai ouvert le lien' }));
    expect(screen.getByRole('heading', { name: 'Adresse confirmée' })).toBeDefined();
  });

  it('says the same thing whether the account exists or not', () => {
    open(forgotPassword, {});
    fireEvent.click(screen.getByRole('button', { name: 'Envoyer le lien' }));
    expect(screen.getByText(/Si un compte existe pour lea@example\.com/)).toBeDefined();
  });

  it('blocks the form while the wait lasts, in the language of the story', () => {
    open(tooMany, { forcedLang: 'en' });
    expect(screen.getByLabelText('Email')).toHaveProperty('disabled', true);
    expect(screen.getByRole('button', { name: /Try again in 4 min/ })).toHaveProperty(
      'disabled',
      true,
    );
  });
});
