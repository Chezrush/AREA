import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { PasswordStrength } from './PasswordStrength';

afterEach(cleanup);

describe('PasswordStrength', () => {
  it('is a named meter that says its score in words', () => {
    render(<PasswordStrength label="Strength" score={1} message="Too short" />);
    const meter = screen.getByRole('meter', { name: 'Strength' });
    expect(meter.getAttribute('aria-valuetext')).toBe('Too short');
    expect(screen.getByText('Too short')).toBeDefined();
  });
});
