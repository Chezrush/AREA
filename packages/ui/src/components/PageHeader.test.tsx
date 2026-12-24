import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { PageHeader } from './PageHeader';

afterEach(cleanup);

describe('PageHeader', () => {
  it('gives the page its first heading, with the way back', () => {
    render(<PageHeader title="Studio" back={{ href: '/spaces', label: 'Spaces' }} />);
    expect(screen.getByRole('heading', { level: 1 }).textContent).toContain('Studio');
    expect(screen.getByRole('link', { name: 'Spaces' }).getAttribute('href')).toBe('/spaces');
  });

  it('can level the actions with the middle of the title block', () => {
    render(<PageHeader title="Studio" actionsAlign="center" actions={<span>Invite</span>} />);
    expect(screen.getByText('Invite').parentElement?.parentElement?.className).toContain(
      'items-center',
    );
  });
});
