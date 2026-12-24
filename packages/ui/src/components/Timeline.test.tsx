import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Timeline } from './Timeline';

afterEach(cleanup);

describe('Timeline', () => {
  const days = [
    { id: 'd', label: 'Today', events: [{ id: '1', time: '09:30', title: 'Watching' }] },
  ];

  it('keeps the day, the time and the event together', () => {
    const { rerender } = render(<Timeline days={days} />);
    expect(screen.getByText('Today')).toBeDefined();
    expect(screen.getAllByRole('listitem')[1]?.textContent).toBe('Watching09:30');
    rerender(<Timeline days={days} variant="log" />);
    expect(screen.getAllByRole('listitem')[1]?.textContent).toBe('09:30Watching');
  });
});
