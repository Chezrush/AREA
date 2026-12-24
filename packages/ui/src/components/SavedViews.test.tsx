import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { SavedViews } from './SavedViews';

afterEach(cleanup);

describe('SavedViews', () => {
  it('marks the view shown', () => {
    render(
      <SavedViews
        label="Views"
        current="all"
        views={[
          { id: 'all', label: 'All', count: '12', href: '/all' },
          { id: 'off', label: 'Off', href: '/off', isSaved: true },
        ]}
      />,
    );
    expect(screen.getByRole('navigation', { name: 'Views' })).toBeDefined();
    expect(screen.getByRole('link', { name: 'All12' }).getAttribute('aria-current')).toBe('true');
    expect(screen.getByRole('link', { name: 'Off' }).getAttribute('aria-current')).toBeNull();
  });
});
