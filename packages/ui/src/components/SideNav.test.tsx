import { cleanup, render, screen } from '@testing-library/react';
import { House } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { SideNav } from './SideNav';

afterEach(cleanup);

describe('SideNav', () => {
  it('marks the current page', () => {
    render(
      <SideNav
        label="Main"
        current="home"
        items={[
          { id: 'home', label: 'My AREA', icon: House, href: '/' },
          { id: 'runs', label: 'Runs', icon: House, href: '/runs' },
        ]}
      />,
    );
    expect(screen.getByRole('link', { name: 'My AREA' }).getAttribute('aria-current')).toBe('page');
    expect(screen.getByRole('link', { name: 'Runs' }).hasAttribute('aria-current')).toBe(false);
  });
});
