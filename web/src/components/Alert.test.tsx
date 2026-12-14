import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Alert } from './Alert';

describe('Alert', () => {
  it('is announced, and its icon is hidden from screen readers', () => {
    render(<Alert>Wrong email or password.</Alert>);

    expect(screen.getByRole('alert')).toHaveTextContent('Wrong email or password.');
    expect(screen.getByText('⚠')).toHaveAttribute('aria-hidden', 'true');
  });
});
