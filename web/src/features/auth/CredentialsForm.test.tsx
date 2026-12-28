import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { i18n } from '@/i18n/i18n';
import type { CredentialsErrors, SubmitCredentials } from './CredentialsForm';
import { LoginForm } from './LoginForm';
import { RegisterForm } from './RegisterForm';

const email = () => screen.getByRole('textbox', { name: /mail/ });
const password = () => screen.getByLabelText(/Password|Mot de passe/);

function answering(errors?: CredentialsErrors) {
  return vi.fn<SubmitCredentials>().mockResolvedValue(errors);
}

async function sendWithKeyboard() {
  const user = userEvent.setup();
  await user.tab();
  await user.keyboard('ada@example.com');
  await user.tab();
  await user.keyboard('a long password{Enter}');
  return user;
}

describe('LoginForm', () => {
  it('gives what was typed, with the keyboard only', async () => {
    const onSubmit = answering();
    render(<LoginForm onSubmit={onSubmit} />);

    await sendWithKeyboard();

    expect(onSubmit).toHaveBeenCalledExactlyOnceWith({
      email: 'ada@example.com',
      password: 'a long password',
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('asks for the empty fields, focuses the first one and sends nothing', async () => {
    const user = userEvent.setup();
    const onSubmit = answering();
    render(<LoginForm onSubmit={onSubmit} />);

    await user.click(screen.getByRole('button', { name: 'Log in' }));

    expect(email()).toHaveAccessibleDescription(/Fill in this field/);
    expect(password()).toHaveAccessibleDescription(/Fill in this field/);
    expect(email()).toHaveFocus();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('announces an error of the whole form, then removes it on the next try', async () => {
    const onSubmit = answering();
    onSubmit.mockResolvedValueOnce({ form: 'auth.invalid_credentials' });
    render(<LoginForm onSubmit={onSubmit} />);

    const user = await sendWithKeyboard();
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The email or the password is wrong.',
    );
    await user.keyboard('{Enter}');

    expect(onSubmit).toHaveBeenCalledTimes(2);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('is not sent twice while the server answers', async () => {
    const onSubmit = vi.fn<SubmitCredentials>(() => new Promise(() => {}));
    render(<LoginForm onSubmit={onSubmit} />);

    const user = await sendWithKeyboard();
    expect(await screen.findByRole('progressbar', { name: 'Logging in…' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Log in' }));
    await user.type(password(), '{Enter}');

    expect(onSubmit).toHaveBeenCalledOnce();
  });

  it('lets password managers fill in the saved account', () => {
    render(<LoginForm onSubmit={answering()} />);

    expect(email()).toHaveAttribute('autocomplete', 'username');
    expect(password()).toHaveAttribute('autocomplete', 'current-password');
  });
});

describe('RegisterForm', () => {
  it('shows the rule of the password before it is typed', () => {
    render(<RegisterForm onSubmit={answering()} />);

    expect(password()).toHaveAccessibleDescription('At least 12 characters');
    expect(password()).toHaveAttribute('autocomplete', 'new-password');
  });

  it('puts each server error on its field and focuses the first one', async () => {
    render(
      <RegisterForm
        onSubmit={answering({ email: 'auth.email_taken', password: 'validation.too_short' })}
      />,
    );

    const user = await sendWithKeyboard();

    expect(email()).toHaveAccessibleDescription(/An account already uses this email/);
    expect(password()).toHaveAccessibleDescription(/Use at least 12 characters/);
    expect(email()).toHaveFocus();

    await user.type(email(), '2');
    expect(email()).not.toBeInvalid();
  });

  it('translates the form and the error already shown', async () => {
    render(<RegisterForm onSubmit={answering({ password: 'validation.too_short' })} />);
    await sendWithKeyboard();

    await act(() => i18n.changeLanguage('fr'));

    expect(screen.getByRole('button', { name: 'Créer mon compte' })).toBeInTheDocument();
    expect(password()).toHaveAccessibleDescription(/Utilisez au moins 12 caractères/);
  });
});
