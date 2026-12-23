import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { EmptyState } from './EmptyState';

afterEach(cleanup);

describe('EmptyState', () => {
  it('has a heading at the asked level', () => {
    render(<EmptyState title="No AREA yet" body="Create one" level={3} />);
    expect(screen.getByRole('heading', { level: 3, name: 'No AREA yet' })).toBeDefined();
  });
});
