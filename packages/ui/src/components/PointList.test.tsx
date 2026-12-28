import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { PointList } from './PointList';

afterEach(cleanup);

describe('PointList', () => {
  it('names the list and says in words what is not included', () => {
    render(
      <PointList
        title="Your role"
        points={[{ id: 'a', text: 'Members', marker: 'cross', markerLabel: 'Not allowed:' }]}
      />,
    );
    expect(screen.getByRole('list', { name: 'Your role' })).toBeDefined();
    expect(screen.getByRole('listitem').textContent).toBe('Not allowed: Members');
  });

  it('can make its title a heading', () => {
    render(<PointList title="Actions" titleLevel={3} points={[{ id: 'a', text: 'Rain' }]} />);
    expect(screen.getByRole('heading', { level: 3, name: 'Actions' })).toBeDefined();
    expect(screen.getByRole('list', { name: 'Actions' })).toBeDefined();
  });
});
