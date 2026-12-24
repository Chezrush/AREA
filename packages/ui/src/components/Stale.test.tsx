import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Stale } from './Stale';

afterEach(cleanup);

describe('Stale', () => {
  it('takes its content out of reach while it is stale', () => {
    render(
      <Stale isStale>
        <button type="button">Save</button>
      </Stale>,
    );
    expect(screen.getByRole('button').matches(':disabled')).toBe(true);
  });

  it('leaves its content alone otherwise', () => {
    render(
      <Stale isStale={false}>
        <button type="button">Save</button>
      </Stale>,
    );
    expect(screen.getByRole('button').matches(':disabled')).toBe(false);
  });
});
