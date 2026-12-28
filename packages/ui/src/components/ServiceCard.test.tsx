import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ServiceCard } from './ServiceCard';

afterEach(cleanup);

describe('ServiceCard', () => {
  it('is an article named by the service, with its account', () => {
    render(<ServiceCard name="GitHub" mark={null} account="lea" detail="Since May" />);
    const card = screen.getByRole('article', { name: 'GitHub' });
    expect(card.textContent).toContain('lea · Since May');
  });

  it('takes the punctuation between the account and the detail', () => {
    render(<ServiceCard name="GitHub" mark={null} account="lea" detail="May" separator="-" />);
    expect(screen.getByRole('article').textContent).toContain('lea - May');
  });

  it('takes the level of its title', () => {
    render(<ServiceCard name="GitHub" mark={null} level={2} />);
    expect(screen.getByRole('heading', { level: 2, name: 'GitHub' })).toBeDefined();
  });
});
