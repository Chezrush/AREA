import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Meter } from './Meter';

afterEach(cleanup);

describe('Meter', () => {
  it('exposes its value and range', () => {
    render(<Meter label="Quota" value={3} max={5} valueLabel="3 of 5" />);
    const meter = screen.getByRole('meter', { name: 'Quota' });
    expect(meter.getAttribute('aria-valuenow')).toBe('3');
    expect(meter.getAttribute('aria-valuetext')).toBe('3 of 5');
  });
});
