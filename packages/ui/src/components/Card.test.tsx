import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Card } from './Card';

afterEach(cleanup);

describe('Card', () => {
  it('is a link only when it has an address', () => {
    render(
      <>
        <Card>Plain</Card>
        <Card href="/areas/1">Daily digest</Card>
      </>,
    );
    expect(screen.getAllByRole('link')).toHaveLength(1);
    expect(screen.getByRole('link', { name: 'Daily digest' })).toBeDefined();
  });

  it('keeps the default focus ring on a card without syrup', () => {
    render(
      <Card variant="outline" href="/store">
        Store
      </Card>,
    );
    expect(screen.getByRole('link').className).not.toContain('outline-cassis');
  });
});
