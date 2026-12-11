import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { LanguageSelect } from './LanguageSelect';

function picker() {
  return screen.getByRole('button', { name: /Language|Langue/ });
}

describe('LanguageSelect', () => {
  it('is labelled and shows the current language', () => {
    render(<LanguageSelect />);

    expect(picker()).toHaveAccessibleName(/Language/);
    expect(picker()).toHaveTextContent('English');
  });

  it('switches the interface, the html lang and the saved choice', async () => {
    const user = userEvent.setup();
    render(<LanguageSelect />);

    await user.click(picker());
    await user.click(screen.getByRole('option', { name: 'Français' }));

    expect(picker()).toHaveAccessibleName(/Langue/);
    expect(picker()).toHaveTextContent('Français');
    expect(document.documentElement).toHaveAttribute('lang', 'fr');
    expect(localStorage.getItem('lang')).toBe('fr');
  });

  it('can be used with the keyboard only', async () => {
    const user = userEvent.setup();
    render(<LanguageSelect />);

    await user.tab();
    expect(picker()).toHaveFocus();
    await user.keyboard('{Enter}');
    await user.keyboard('{ArrowDown}');
    await user.keyboard('{Enter}');

    expect(picker()).toHaveTextContent('Français');
  });
});
