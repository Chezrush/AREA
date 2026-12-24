import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Heading } from './Heading';

afterEach(cleanup);

describe('Heading', () => {
  it('keeps its level whatever its look', () => {
    render(
      <Heading level={2} size="hero">
        My AREAs
      </Heading>,
    );
    expect(screen.getByRole('heading', { level: 2, name: 'My AREAs' })).toBeDefined();
  });
});
