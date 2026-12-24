import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Identity } from './Identity';

afterEach(cleanup);

describe('Identity', () => {
  it('links the name when there is a page', () => {
    render(<Identity name="Léa" detail="lea@example.com" href="/users/lea" />);
    expect(screen.getByRole('link', { name: 'Léa' }).getAttribute('href')).toBe('/users/lea');
    expect(screen.getByText('lea@example.com')).toBeDefined();
  });

  it('is plain text otherwise', () => {
    render(<Identity name="New builder" />);
    expect(screen.queryByRole('link')).toBeNull();
  });
});
