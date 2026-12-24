import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { TemplateCard } from './TemplateCard';

afterEach(cleanup);

describe('TemplateCard', () => {
  it('links by its name, and only when it has an address', () => {
    render(
      <>
        <TemplateCard name="Live alert" href="/store/1" chain={null} />
        <TemplateCard name="Locked" chain={null} />
      </>,
    );
    expect(screen.getAllByRole('link')).toHaveLength(1);
    expect(screen.getByRole('link', { name: 'Live alert' })).toBeDefined();
    expect(screen.getByRole('heading', { name: 'Locked' })).toBeDefined();
  });

  it('has a large size with the same link', () => {
    render(<TemplateCard name="Live alert" href="/store/1" chain={null} size="lg" />);
    expect(screen.getByRole('link', { name: 'Live alert' })).toBeDefined();
  });
});
