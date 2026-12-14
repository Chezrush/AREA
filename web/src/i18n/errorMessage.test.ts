import { describe, expect, it } from 'vitest';
import { errorMessage } from './errorMessage';
import { i18n } from './i18n';

const GENERIC = 'Something went wrong. Try again in a moment.';

describe('errorMessage', () => {
  it('translates a code into the current language', async () => {
    expect(errorMessage(i18n.t, 'auth.invalid_credentials')).toBe(
      'The email or the password is wrong.',
    );

    await i18n.changeLanguage('fr');

    expect(errorMessage(i18n.t, 'auth.invalid_credentials')).toBe(
      "L'e-mail ou le mot de passe est incorrect.",
    );
  });

  it('prefers the text of the field, which says how to fix the value', () => {
    expect(errorMessage(i18n.t, 'validation.too_short')).toBe('This value is too short.');
    expect(errorMessage(i18n.t, 'validation.too_short', 'password')).toBe(
      'Use at least 12 characters.',
    );
  });

  it('uses the general text when the field has none for this code', () => {
    expect(errorMessage(i18n.t, 'validation.required', 'email')).toBe('Fill in this field.');
  });

  it.each(['server.internal', 'auth.not_a_code', 'auth', '', 'auth.email_taken.extra', 'a:b.c'])(
    'gives the generic message for "%s"',
    (code) => {
      expect(errorMessage(i18n.t, code, 'email')).toBe(GENERIC);
    },
  );
});
