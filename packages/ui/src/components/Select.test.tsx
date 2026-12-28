import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Select } from './Select';

afterEach(cleanup);

const options = [
  { id: 'fr', label: 'Français' },
  { id: 'en', label: 'English' },
];

describe('Select', () => {
  it('reports the chosen id', async () => {
    const onChange = vi.fn();
    render(<Select label="Language" placeholder="Choose" options={options} onChange={onChange} />);
    await userEvent.click(screen.getByRole('button', { name: /Language/ }));
    await userEvent.click(screen.getByRole('option', { name: 'English' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('en');
  });

  it('stays named when its label is not shown', () => {
    render(
      <Select label="Language" isLabelVisible={false} placeholder="Choose" options={options} />,
    );
    expect(screen.getByRole('button', { name: /Language/ })).toBeDefined();
  });

  it('names the group of the chosen option, and reads that a choice is required', async () => {
    const groups = [{ id: 'lamp', label: 'Lamp', options: [{ id: 'on', label: 'Turn on' }] }];
    render(<Select label="Do" placeholder="Choose" groups={groups} requiredLabel="Required" />);
    const button = screen.getByRole('button', { name: /Do/ });
    const description = document.getElementById(button.getAttribute('aria-describedby') ?? '');
    expect(description?.textContent).toBe('Required');

    await userEvent.click(button);
    expect(screen.getByRole('group', { name: 'Lamp' })).toBeDefined();
    await userEvent.click(screen.getByRole('option', { name: 'Turn on' }));
    expect(button.textContent).toBe('Lamp · Turn on');
  });

  it('gives an option the language of its label', async () => {
    const languages = [{ id: 'fr', label: 'Français', lang: 'fr' }];
    render(<Select label="Language" placeholder="Choose" options={languages} />);
    await userEvent.click(screen.getByRole('button', { name: /Language/ }));
    expect(screen.getByRole('option', { name: 'Français' }).getAttribute('lang')).toBe('fr');
  });
});
