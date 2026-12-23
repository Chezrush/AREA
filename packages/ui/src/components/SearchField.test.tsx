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
});
