import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { AreaCard } from './AreaCard';

afterEach(cleanup);

describe('AreaCard', () => {
  it('links from its name, not from the whole card', () => {
    render(
      <AreaCard
        name="Digest"
        href="/areas/1"
        chain={null}
        actions={<button type="button">Pause</button>}
      />,
    );
    const link = screen.getByRole('link', { name: 'Digest' });
    expect(within(link).queryByRole('button')).toBeNull();
    expect(screen.getByRole('heading', { name: 'Digest' })).toBeDefined();
  });
});
