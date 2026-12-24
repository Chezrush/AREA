import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { SearchField } from './SearchField';

afterEach(cleanup);

describe('SearchField', () => {
  it('is emptied by its button', async () => {
    render(<SearchField label="Search" clearLabel="Clear" />);
    const input = screen.getByRole<HTMLInputElement>('searchbox', { name: 'Search' });
    await userEvent.type(input, 'mail');
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }));
    expect(input.value).toBe('');
  });

  it('can write its label above the box', () => {
    render(<SearchField label="Search" clearLabel="Clear" isLabelVisible />);
    expect(screen.getByRole('searchbox', { name: 'Search' })).toBeDefined();
    expect(screen.getByText('Search').className).not.toContain('sr-only');
  });

  it('announces and writes its shortcut', () => {
    render(<SearchField label="Search" clearLabel="Clear" shortcut="/" />);
    expect(screen.getByRole('searchbox').getAttribute('aria-keyshortcuts')).toBe('/');
    expect(screen.getByText('/')).toBeDefined();
  });
});
