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
});
