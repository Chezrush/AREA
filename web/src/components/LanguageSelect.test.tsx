import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { LanguageSelect } from './LanguageSelect';

describe('LanguageSelect', () => {
  it('is a labelled select showing the current language', () => {
    render(<LanguageSelect />);

    expect(screen.getByLabelText('Langue')).toHaveValue('fr');
  });

  it('switches the interface, the html lang and the saved choice', async () => {
    const user = userEvent.setup();
    render(<LanguageSelect />);

    await user.selectOptions(screen.getByLabelText('Langue'), 'en');

    expect(screen.getByLabelText('Language')).toHaveValue('en');
    expect(document.documentElement).toHaveAttribute('lang', 'en');
    expect(localStorage.getItem('lang')).toBe('en');
  });
});
