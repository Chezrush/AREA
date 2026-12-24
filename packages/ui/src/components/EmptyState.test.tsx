import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { EmptyState } from './EmptyState';

afterEach(cleanup);

describe('EmptyState', () => {
  it('has a heading at the asked level', () => {
    render(<EmptyState title="No AREA yet" body="Create one" level={3} />);
    expect(screen.getByRole('heading', { level: 3, name: 'No AREA yet' })).toBeDefined();
  });

  it('draws drops by default, unless the illustration is null', () => {
    const { container, rerender } = render(<EmptyState title="Empty" body="Nothing" />);
    expect(container.querySelector('[aria-hidden="true"]')).not.toBeNull();
    rerender(<EmptyState title="Empty" body="Nothing" illustration={null} />);
    expect(container.querySelector('[aria-hidden="true"]')).toBeNull();
  });

  it('writes the reason above the body of a compact card', () => {
    render(
      <EmptyState
        size="compact"
        title="Not in your role"
        lead="Reserved to administrators."
        body="Ask one of them."
        action={<a href="#overview">Back</a>}
      />,
    );
    expect(screen.getByRole('heading', { level: 2, name: 'Not in your role' })).toBeDefined();
    expect(screen.getByText('Reserved to administrators.')).toBeDefined();
    expect(screen.getByRole('link', { name: 'Back' })).toBeDefined();
  });
});
