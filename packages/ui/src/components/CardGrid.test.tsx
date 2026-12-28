import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { CardGrid } from './CardGrid';

afterEach(cleanup);

describe('CardGrid', () => {
  it('holds its cards', () => {
    render(
      <CardGrid>
        <p>One</p>
        <p>Two</p>
      </CardGrid>,
    );
    expect(screen.getByText('One').parentElement?.childElementCount).toBe(2);
  });

  it('is a named list when it has a label', () => {
    render(
      <CardGrid label="Services">
        <article key="a">GitHub</article>
        <article key="b">Discord</article>
      </CardGrid>,
    );
    const list = screen.getByRole('list', { name: 'Services' });
    expect(list.querySelectorAll('li > article')).toHaveLength(2);
  });
});
