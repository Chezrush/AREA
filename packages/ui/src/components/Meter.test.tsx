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

  it('says in words that the value is too high', () => {
    render(
      <Meter
        label="Memory"
        isLabelHidden
        layout="inline"
        value={88}
        dangerFrom={80}
        dangerLabel="high"
      />,
    );
    expect(screen.getByRole('meter', { name: 'Memory' }).getAttribute('aria-valuetext')).toBe(
      '88%, high',
    );
    expect(screen.getByText('88%')).toBeDefined();
  });

  it('can leave the value unwritten', () => {
    render(<Meter label="Installed" isValueHidden value={50} />);
    expect(screen.queryByText('50%')).toBeNull();
  });
});
