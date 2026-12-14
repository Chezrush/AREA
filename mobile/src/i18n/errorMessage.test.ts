import { beforeEach, describe, expect, it } from '@jest/globals';

import { errorMessage } from './errorMessage';
import { i18n } from './index';

const GENERIC = 'Something went wrong. Try again in a moment.';

describe('errorMessage', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en');
  });

  it('translates a code of the API into the current language', async () => {
    expect(errorMessage(i18n.t, 'auth.invalid_credentials')).toBe(
      'The email or the password is wrong.',
    );
    await i18n.changeLanguage('fr');
    expect(errorMessage(i18n.t, 'auth.invalid_credentials')).toBe(
      "L'e-mail ou le mot de passe est incorrect.",
    );
  });

  it('prefers the text of the field, which says how to fix the value', () => {
    expect(errorMessage(i18n.t, 'validation.too_short', 'password')).toBe(
      'Use at least 12 characters.',
    );
    expect(errorMessage(i18n.t, 'validation.required', 'email')).toBe('Fill in this field.');
  });

  it('falls back to a generic text for an unknown or malformed code', () => {
    expect(errorMessage(i18n.t, 'auth.something_new')).toBe(GENERIC);
    expect(errorMessage(i18n.t, '<b>not a code</b>')).toBe(GENERIC);
  });
});
