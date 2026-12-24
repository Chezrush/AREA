import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { StatTile } from './StatTile';

afterEach(cleanup);

describe('StatTile', () => {
  it('is one link to what it counts', () => {
    render(<StatTile badge="Failed" value="312" linkLabel="See in Runs" href="/runs" />);
    const link = screen.getByRole('link');
    expect(link.getAttribute('href')).toBe('/runs');
    expect(link.textContent).toBe('Failed312See in Runs');
  });
});
