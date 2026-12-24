import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { List, ListRow } from './ListRow';

afterEach(cleanup);

describe('ListRow', () => {
  it('keeps the trailing control out of the link', () => {
    render(
      <List label="AREA">
        <ListRow title="Digest" href="/areas/1" trailing={<button type="button">Pause</button>} />
      </List>,
    );
    const link = screen.getByRole('link', { name: 'Digest' });
    expect(within(link).queryByRole('button')).toBeNull();
    expect(screen.getByRole('list', { name: 'AREA' })).toBeDefined();
  });

  it('can leave out its surface inside a card', () => {
    render(
      <List label="AREA" isBare>
        <ListRow title="Digest" />
      </List>,
    );
    expect(screen.getByRole('list', { name: 'AREA' }).className).not.toContain('bg-surface');
  });
});
